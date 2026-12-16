package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"clipper-backend/app/middleware"
	"clipper-backend/app/modules/auth"
	"clipper-backend/app/modules/clips"
	"clipper-backend/app/modules/core"
	"clipper-backend/app/modules/core/ai"
	"clipper-backend/app/modules/reviews"
	"clipper-backend/app/modules/sources"
	"clipper-backend/app/modules/tracks"
	"clipper-backend/config"
	_ "clipper-backend/docs"
	"clipper-backend/pkg/media"
	"clipper-backend/pkg/websocket"

	"github.com/labstack/echo/v4"
	amqp "github.com/rabbitmq/amqp091-go"
	echoSwagger "github.com/swaggo/echo-swagger"
)

func main() {
	cfg := config.Load()

	// Ensure storage directories exist
	for _, sub := range []string{"raw", "subtitles", "clips"} {
		_ = os.MkdirAll(filepath.Join(cfg.StorageRoot, sub), 0o755)
	}

	db, err := config.ConnectDatabase(cfg)
	if err != nil {
		log.Fatalf("database connection failed: %v", err)
	}

	if err := db.AutoMigrate(
		&auth.User{}, &auth.Session{}, &auth.APIKey{},
		&core.Workspace{}, &core.Preset{}, &core.StyleRule{}, &core.AuditLog{}, &core.Notification{},
		&sources.VideoGroup{}, &sources.VideoSource{}, &sources.Transcript{}, &sources.TranscriptSegment{},
		&tracks.ClipTrack{},
		&clips.RenderedClip{},
		&reviews.ClipReview{},
	); err != nil {
		log.Fatalf("auto-migrate failed: %v", err)
	}

	rdb, err := config.ConnectRedis(cfg)
	if err != nil {
		log.Printf("warning: redis unavailable (%v), continuing without cache", err)
	}

	rmq, err := config.ConnectRabbitMQ(cfg)
	if err != nil {
		log.Printf("warning: rabbitmq unavailable (%v), async workers disabled", err)
	}
	defer rmq.Close()

	wsHub := websocket.NewHub()
	aiGW := ai.NewGatewayWithConfig(ai.ProviderConfig{
		Provider:      cfg.AIProvider,
		Model:         cfg.AIModel,
		GeminiAPIKey:  cfg.GeminiAPIKey,
		OpenAIAPIKey:  cfg.OpenAIAPIKey,
		OllamaBaseURL: cfg.OllamaBaseURL,
	})
	mediaRunner := media.NewRunner(cfg.YTDLPBin, cfg.FFMPEGBin)

	// Repositories & Services
	authRepo := auth.NewRepository(db)
	authSvc := auth.NewService(authRepo, cfg.JWTSecret, cfg.JWTExpiresHours)

	coreRepo := core.NewRepository(db)
	coreSvc := core.NewService(coreRepo)

	sourceRepo := sources.NewRepository(db)
	sourceCache := sources.NewCache(rdb)
	sourceSvc := sources.NewService(sourceRepo, sourceCache, rmq)

	trackRepo := tracks.NewRepository(db)
	trackSvc := tracks.NewService(trackRepo, aiGW)

	clipRepo := clips.NewRepository(db)
	clipCache := clips.NewCache(rdb)
	clipSvc := clips.NewService(clipRepo, clipCache, rmq)

	reviewRepo := reviews.NewRepository(db)
	reviewSvc := reviews.NewService(reviewRepo)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Start Workers if mode is "all" or "worker"
	if (cfg.AppMode == "all" || cfg.AppMode == "worker") && rmq != nil {
		go startIngestWorker(ctx, rmq, cfg, mediaRunner, sourceRepo, wsHub)
		go startTrackFinderWorker(ctx, rmq, trackSvc, coreRepo, reviewRepo, wsHub)
		go startClipRenderWorker(ctx, rmq, cfg, mediaRunner, sourceRepo, trackRepo, clipRepo, aiGW, wsHub)
		go startAuditWorker(ctx, rmq, coreRepo)
	}

	if cfg.AppMode == "worker" {
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
		<-sig
		return
	}

	// Echo HTTP Server
	e := echo.New()
	e.HideBanner = true
	middleware.RegisterGlobal(e)

	e.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "ok", "service": cfg.AppName})
	})
	e.GET("/swagger/*", echoSwagger.WrapHandler)
	e.Static("/avatars", filepath.Join(cfg.StorageRoot, "avatars"))
	e.GET("/ws", wsHub.HandleWS)

	api := e.Group("/api/v1")
	authHandler := auth.NewHandler(authSvc)
	auth.RegisterRoutes(api, authHandler)

	protected := api.Group("", middleware.JWTAuth(cfg.JWTSecret))
	protected.GET("/auth/me", authHandler.Me)
	protected.PATCH("/auth/me", authHandler.UpdateProfile)
	protected.POST("/auth/me/avatar", authHandler.UploadAvatar)
	core.RegisterRoutes(protected, core.NewHandler(coreSvc))

	wsScoped := protected.Group("", middleware.WorkspaceGuard())
	sources.RegisterRoutes(wsScoped, sources.NewHandler(sourceSvc))
	tracks.RegisterRoutes(wsScoped, tracks.NewHandler(trackSvc))
	clips.RegisterRoutes(wsScoped, clips.NewHandler(clipSvc))
	reviews.RegisterRoutes(wsScoped, reviews.NewHandler(reviewSvc))

	go func() {
		if err := e.Start(":" + cfg.AppPort); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	_ = e.Shutdown(shutdownCtx)
}

func startIngestWorker(ctx context.Context, rmq *config.RabbitMQ, cfg *config.Config, runner *media.Runner, repo *sources.Repository, hub *websocket.Hub) {
	msgs, err := rmq.Channel.Consume(config.QueueIngest, "", true, false, false, false, nil)
	if err != nil {
		log.Printf("ingest worker consume error: %v", err)
		return
	}
	for {
		select {
		case <-ctx.Done():
			return
		case d, ok := <-msgs:
			if !ok {
				return
			}
			var payload struct {
				SourceID    string `json:"source_id"`
				WorkspaceID string `json:"workspace_id"`
				SourceURL   string `json:"source_url"`
				SubLang     string `json:"sub_lang"`
			}
			if err := json.Unmarshal(d.Body, &payload); err != nil {
				continue
			}
			hub.Broadcast(websocket.Event{WorkspaceID: payload.WorkspaceID, Type: "ingesting", ResourceID: payload.SourceID, Progress: 10, Message: "Downloading source video"})
			_ = repo.UpdateStatus(payload.SourceID, "downloading", "")

			rawPath, err := runner.DownloadSource(ctx, payload.SourceURL, filepath.Join(cfg.StorageRoot, "raw"), payload.SourceID, payload.SubLang)
			if err != nil {
				_ = repo.UpdateStatus(payload.SourceID, "failed", "")
				hub.Broadcast(websocket.Event{WorkspaceID: payload.WorkspaceID, Type: "failed", ResourceID: payload.SourceID, Message: err.Error()})
				continue
			}
			_ = repo.UpdateStatus(payload.SourceID, "transcribed", rawPath)
			hub.Broadcast(websocket.Event{WorkspaceID: payload.WorkspaceID, Type: "finding_tracks", ResourceID: payload.SourceID, Progress: 40, Message: "Source downloaded, finding tracks"})

			nextBody, _ := json.Marshal(map[string]string{"source_id": payload.SourceID, "workspace_id": payload.WorkspaceID})
			_ = rmq.Channel.PublishWithContext(ctx, config.ExchangeMedia, config.RoutingTrackFinder, false, false, amqp.Publishing{ContentType: "application/json", Body: nextBody})
		}
	}
}

func startTrackFinderWorker(ctx context.Context, rmq *config.RabbitMQ, trackSvc *tracks.Service, coreRepo *core.Repository, reviewRepo *reviews.Repository, hub *websocket.Hub) {
	msgs, err := rmq.Channel.Consume(config.QueueTrackFinder, "", true, false, false, false, nil)
	if err != nil {
		log.Printf("track finder worker consume error: %v", err)
		return
	}
	for {
		select {
		case <-ctx.Done():
			return
		case d, ok := <-msgs:
			if !ok {
				return
			}
			var payload struct {
				SourceID    string `json:"source_id"`
				WorkspaceID string `json:"workspace_id"`
			}
			if err := json.Unmarshal(d.Body, &payload); err != nil {
				continue
			}

			var stylePrompt string
			if rules, err := coreRepo.ListActiveStyleRules(payload.WorkspaceID); err == nil {
				for _, r := range rules {
					stylePrompt += r.RuleName + ": " + r.Prompt + "; "
				}
			}
			if revs, err := reviewRepo.ListRecentByWorkspace(payload.WorkspaceID, 5); err == nil {
				for _, rv := range revs {
					stylePrompt += "past_review(" + rv.Decision + "): " + rv.Feedback + "; "
				}
			}

			found, err := trackSvc.FindAndSaveTracks(ctx, payload.WorkspaceID, payload.SourceID, "", stylePrompt)
			if err != nil {
				hub.Broadcast(websocket.Event{WorkspaceID: payload.WorkspaceID, Type: "failed", ResourceID: payload.SourceID, Message: err.Error()})
				continue
			}
			hub.Broadcast(websocket.Event{WorkspaceID: payload.WorkspaceID, Type: "tracks_ready", ResourceID: payload.SourceID, Progress: 60, Message: "Candidate tracks ready", Payload: found})
		}
	}
}

func startClipRenderWorker(ctx context.Context, rmq *config.RabbitMQ, cfg *config.Config, runner *media.Runner, srcRepo *sources.Repository, trkRepo *tracks.Repository, clipRepo *clips.Repository, aiGW *ai.Gateway, hub *websocket.Hub) {
	msgs, err := rmq.Channel.Consume(config.QueueClipRender, "", true, false, false, false, nil)
	if err != nil {
		log.Printf("clip render worker consume error: %v", err)
		return
	}
	sem := make(chan struct{}, cfg.FFMPEGMaxConcurrency)

	for {
		select {
		case <-ctx.Done():
			return
		case d, ok := <-msgs:
			if !ok {
				return
			}
			var payload struct {
				ClipID      string `json:"clip_id"`
				WorkspaceID string `json:"workspace_id"`
				SourceID    string `json:"source_id"`
				TrackID     string `json:"track_id"`
				AspectRatio string `json:"aspect_ratio"`
			}
			if err := json.Unmarshal(d.Body, &payload); err != nil {
				continue
			}

			sem <- struct{}{}
			go func() {
				defer func() { <-sem }()
				hub.Broadcast(websocket.Event{WorkspaceID: payload.WorkspaceID, Type: "cutting_clip", ResourceID: payload.ClipID, Progress: 75, Message: "Rendering 9:16 clip"})

				src, err := srcRepo.FindByID(payload.SourceID)
				if err != nil {
					_ = clipRepo.UpdateRenderResult(payload.ClipID, "failed", "", "", "")
					return
				}
				trk, err := trkRepo.FindByID(payload.TrackID)
				if err != nil {
					_ = clipRepo.UpdateRenderResult(payload.ClipID, "failed", "", "", "")
					return
				}

				var clipSRTPath string
				if srcSRT := media.FindSourceSRT(filepath.Join(cfg.StorageRoot, "raw"), payload.SourceID); srcSRT != "" {
					targetSRT := filepath.Join(cfg.StorageRoot, "subtitles", payload.ClipID+".srt")
					if err := media.SliceSRT(srcSRT, targetSRT, trk.StartSec, trk.EndSec); err == nil {
						clipSRTPath = targetSRT
					}
				}

				outPath := filepath.Join(cfg.StorageRoot, "clips", payload.ClipID+".mp4")
				if err := runner.CutClip(ctx, src.RawFilePath, outPath, clipSRTPath, payload.AspectRatio, trk.StartSec, trk.EndSec); err != nil {
					_ = clipRepo.UpdateRenderResult(payload.ClipID, "failed", "", "", "")
					hub.Broadcast(websocket.Event{WorkspaceID: payload.WorkspaceID, Type: "failed", ResourceID: payload.ClipID, Message: err.Error()})
					return
				}

				drafts, _ := aiGW.DraftCopy(ctx, "Clip highlight", trk.Reason)
				draftBytes, _ := json.Marshal(drafts)
				_ = clipRepo.UpdateRenderResult(payload.ClipID, "ready", outPath, clipSRTPath, string(draftBytes))
				hub.Broadcast(websocket.Event{WorkspaceID: payload.WorkspaceID, Type: "ready_for_review", ResourceID: payload.ClipID, Progress: 100, Message: "Clip ready for review"})
			}()
		}
	}
}

func startAuditWorker(ctx context.Context, rmq *config.RabbitMQ, repo *core.Repository) {
	msgs, err := rmq.Channel.Consume(config.QueueAudit, "", true, false, false, false, nil)
	if err != nil {
		log.Printf("audit worker consume error: %v", err)
		return
	}
	for {
		select {
		case <-ctx.Done():
			return
		case d, ok := <-msgs:
			if !ok {
				return
			}
			var entry core.AuditLog
			if err := json.Unmarshal(d.Body, &entry); err == nil {
				_ = repo.CreateAuditLog(&entry)
			}
		}
	}
}
