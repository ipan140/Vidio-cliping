package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/google/uuid"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"clipper-backend/app/middleware"
	"clipper-backend/app/modules/auth"
	"clipper-backend/app/modules/clips"
	"clipper-backend/app/modules/core"
	"clipper-backend/app/modules/core/ai"
	"clipper-backend/app/modules/jobs"
	"clipper-backend/app/modules/reviews"
	"clipper-backend/app/modules/sources"
	"clipper-backend/app/modules/tracks"
	"clipper-backend/config"
	_ "clipper-backend/docs"
	"clipper-backend/pkg/media"
	"clipper-backend/pkg/websocket"

	"github.com/labstack/echo/v4"
	echoSwagger "github.com/swaggo/echo-swagger"
)

// pipeline holds everything the asynchronous steps need. The same code serves
// both queue backends: the RabbitMQ consumers and the database worker call
// these methods with identical payloads.
type pipeline struct {
	cfg        *config.Config
	queue      jobs.Dispatcher
	runner     *media.Runner
	hub        *websocket.Hub
	aiGW       *ai.Gateway
	sourceRepo *sources.Repository
	trackRepo  *tracks.Repository
	trackSvc   *tracks.Service
	clipRepo   *clips.Repository
	coreRepo   *core.Repository
	reviewRepo *reviews.Repository
}

func main() {
	cfg := config.Load()

	// Ensure storage directories exist
	for _, sub := range []string{"raw", "subtitles", "clips", "avatars"} {
		if err := os.MkdirAll(filepath.Join(cfg.StorageRoot, sub), 0o755); err != nil {
			log.Printf("warning: cannot create storage/%s: %v", sub, err)
		}
	}

	db, err := config.ConnectDatabase(cfg)
	if err != nil {
		log.Fatalf("database connection failed: %v", err)
	}

	if err := db.AutoMigrate(
		&auth.User{}, &auth.Session{}, &auth.APIKey{},
		&core.Workspace{}, &core.Preset{}, &core.StyleRule{}, &core.AuditLog{}, &core.Notification{}, &core.Language{}, &core.AIConfig{}, &core.BrandingConfig{},
		&sources.VideoGroup{}, &sources.VideoSource{}, &sources.Transcript{}, &sources.TranscriptSegment{},
		&tracks.ClipTrack{},
		&clips.RenderedClip{},
		&reviews.ClipReview{},
		&jobs.Job{},
	); err != nil {
		log.Fatalf("auto-migrate failed: %v", err)
	}
	_ = db.Exec(`DROP INDEX IF EXISTS core.idx_core_branding_configs_workspace_id`).Error
	_ = db.Exec(`DROP INDEX IF EXISTS core.idx_branding_configs_workspace_id`).Error
	_ = db.Exec(`CREATE INDEX IF NOT EXISTS idx_core_branding_configs_workspace_id ON core.branding_configs (workspace_id)`).Error

	rdb, err := config.ConnectRedis(cfg)
	if err != nil {
		log.Printf("warning: redis unavailable (%v), continuing without cache", err)
	}

	rmq, err := config.ConnectRabbitMQ(cfg)
	if err != nil {
		log.Printf("warning: rabbitmq unavailable (%v), falling back to the database queue", err)
	}
	defer rmq.Close()

	// Queue selection: RabbitMQ when reachable, otherwise Postgres-backed jobs
	// drained by the in-process worker below.
	jobsRepo := jobs.NewRepository(db)
	var queue jobs.Dispatcher
	queueMode := "database"
	if rmq != nil {
		queue = jobs.NewRMQDispatcher(rmq)
		queueMode = "rabbitmq"
	} else {
		queue = jobs.NewDBDispatcher(jobsRepo)
	}
	log.Printf("queue mode: %s", queueMode)

	wsHub := websocket.NewHub()
	aiGW := ai.NewGatewayWithConfig(ai.ProviderConfig{
		Provider:      cfg.AIProvider,
		Model:         cfg.AIModel,
		GeminiAPIKey:  cfg.GeminiAPIKey,
		OpenAIAPIKey:  cfg.OpenAIAPIKey,
		OllamaBaseURL: cfg.OllamaBaseURL,
	})
	mediaRunner := media.NewRunner(cfg.YTDLPBin, cfg.FFMPEGBin)

	// Surface missing external binaries at boot: without them the workers can
	// consume jobs but every download/cut fails, which looks like a stuck UI.
	if _, err := exec.LookPath(cfg.FFMPEGBin); err != nil {
		log.Printf("warning: ffmpeg %q not found on PATH; clip rendering will fail until it is installed", cfg.FFMPEGBin)
	}
	if _, err := exec.LookPath(cfg.YTDLPBin); err != nil {
		log.Printf("warning: yt-dlp %q not found on PATH; URL ingest will fail until it is installed", cfg.YTDLPBin)
	}

	// Repositories & services
	authRepo := auth.NewRepository(db)
	authSvc := auth.NewService(authRepo, cfg.JWTSecret, cfg.JWTExpiresHours)

	coreRepo := core.NewRepository(db)
	coreSvc := core.NewService(coreRepo)

	sourceRepo := sources.NewRepository(db)
	sourceCache := sources.NewCache(rdb)
	sourceSvc := sources.NewService(sourceRepo, sourceCache, queue)

	trackRepo := tracks.NewRepository(db)
	trackSvc := tracks.NewService(trackRepo, aiGW)

	clipRepo := clips.NewRepository(db)
	clipCache := clips.NewCache(rdb)
	clipSvc := clips.NewService(clipRepo, clipCache, queue)

	reviewRepo := reviews.NewRepository(db)
	reviewSvc := reviews.NewService(reviewRepo)

	pipe := &pipeline{
		cfg:        cfg,
		queue:      queue,
		runner:     mediaRunner,
		hub:        wsHub,
		aiGW:       aiGW,
		sourceRepo: sourceRepo,
		trackRepo:  trackRepo,
		trackSvc:   trackSvc,
		clipRepo:   clipRepo,
		coreRepo:   coreRepo,
		reviewRepo: reviewRepo,
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// The database worker always runs: it drains the fallback queue and also
	// picks up jobs left behind when the broker was down.
	worker := jobs.NewWorker(jobsRepo)
	worker.Register(jobs.TypeIngest, func(ctx context.Context, raw json.RawMessage) error {
		var payload jobs.IngestPayload
		if err := json.Unmarshal(raw, &payload); err != nil {
			return err
		}
		return pipe.Ingest(ctx, payload)
	})
	worker.Register(jobs.TypeTrackFinder, func(ctx context.Context, raw json.RawMessage) error {
		var payload jobs.TrackFinderPayload
		if err := json.Unmarshal(raw, &payload); err != nil {
			return err
		}
		return pipe.TrackFinder(ctx, payload)
	})
	worker.Register(jobs.TypeClipRender, func(ctx context.Context, raw json.RawMessage) error {
		var payload jobs.ClipRenderPayload
		if err := json.Unmarshal(raw, &payload); err != nil {
			return err
		}
		return pipe.ClipRender(ctx, payload)
	})
	worker.Register(jobs.TypeAudit, func(ctx context.Context, raw json.RawMessage) error {
		return pipe.Audit(ctx, raw)
	})
	go worker.Start(ctx)

	// Start RabbitMQ consumers when the broker is available.
	if rmq != nil && (cfg.AppMode == "all" || cfg.AppMode == "worker") {
		go startIngestConsumer(ctx, rmq, pipe)
		go startTrackFinderConsumer(ctx, rmq, pipe)
		go startClipRenderConsumer(ctx, rmq, pipe)
		go startAuditConsumer(ctx, rmq, pipe)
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
		_, ffmpegErr := exec.LookPath(cfg.FFMPEGBin)
		_, ytdlpErr := exec.LookPath(cfg.YTDLPBin)
		pending, _ := jobsRepo.CountPending(c.Request().Context())
		return c.JSON(http.StatusOK, map[string]interface{}{
			"status":  "ok",
			"service": cfg.AppName,
			// The dashboard adapts its banner to these capabilities.
			"workers_enabled":  rmq != nil,
			"queue_mode":       queueMode,
			"pending_jobs":     pending,
			"cache_enabled":    rdb != nil,
			"storage_root":     cfg.StorageRoot,
			"ffmpeg_available": ffmpegErr == nil,
			"ytdlp_available":  ytdlpErr == nil,
			"ffmpeg_bin":       cfg.FFMPEGBin,
			"ytdlp_bin":        cfg.YTDLPBin,
		})
	})
	e.GET("/swagger/*", echoSwagger.WrapHandler)
	e.Static("/avatars", filepath.Join(cfg.StorageRoot, "avatars"))
	e.Static("/thumbnails", filepath.Join(cfg.StorageRoot, "thumbnails"))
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

/* -------------------------------------------------------------------------- */
/* pipeline steps (shared by both queue backends)                             */
/* -------------------------------------------------------------------------- */

func (p *pipeline) Ingest(ctx context.Context, in jobs.IngestPayload) error {
	// Uploaded files never need a download step; go straight to track finding.
	if strings.HasPrefix(in.SourceURL, "local://") {
		return p.queue.TrackFinder(ctx, jobs.TrackFinderPayload{SourceID: in.SourceID, WorkspaceID: in.WorkspaceID})
	}

	p.hub.Broadcast(websocket.Event{WorkspaceID: in.WorkspaceID, Type: "ingesting", ResourceID: in.SourceID, Progress: 10, Message: "Downloading source video"})
	_ = p.sourceRepo.UpdateStatus(in.SourceID, "downloading", "")

	rawPath, err := p.runner.DownloadSource(ctx, in.SourceURL, filepath.Join(p.cfg.StorageRoot, "raw"), in.SourceID, in.SubLang)
	if err != nil {
		_ = p.sourceRepo.UpdateStatus(in.SourceID, "failed", "")
		p.hub.Broadcast(websocket.Event{WorkspaceID: in.WorkspaceID, Type: "failed", ResourceID: in.SourceID, Message: err.Error()})
		return err
	}

	_ = p.sourceRepo.UpdateStatus(in.SourceID, "transcribed", rawPath)
	if dur := p.runner.ProbeDuration(ctx, rawPath); dur > 0 {
		_ = p.sourceRepo.UpdateDuration(in.SourceID, dur)
	}
	notifyWorkspace(p, in.WorkspaceID, "Unduhan Selesai (40%)", "Video berhasil diunduh, sedang mencari momen AI.", "info")
	p.hub.Broadcast(websocket.Event{WorkspaceID: in.WorkspaceID, Type: "finding_tracks", ResourceID: in.SourceID, Progress: 40, Message: "Source downloaded, finding tracks"})

	return p.queue.TrackFinder(ctx, jobs.TrackFinderPayload{SourceID: in.SourceID, WorkspaceID: in.WorkspaceID})
}

func (p *pipeline) TrackFinder(ctx context.Context, in jobs.TrackFinderPayload) error {
	var stylePrompt string
	if rules, err := p.coreRepo.ListActiveStyleRules(in.WorkspaceID); err == nil {
		for _, r := range rules {
			stylePrompt += r.RuleName + ": " + r.Prompt + "; "
		}
	}
	if revs, err := p.reviewRepo.ListRecentByWorkspace(in.WorkspaceID, 5); err == nil {
		for _, rv := range revs {
			stylePrompt += "past_review(" + rv.Decision + "): " + rv.Feedback + "; "
		}
	}

	gw := p.aiGW
	if aiCfg, err := p.coreRepo.GetAIConfig(in.WorkspaceID); err == nil && aiCfg.Provider != "" && aiCfg.Provider != "none" {
		gw = ai.NewGatewayWithConfig(ai.ProviderConfig{
			Provider:      aiCfg.Provider,
			Model:         aiCfg.Model,
			BaseURL:       aiCfg.BaseURL,
			GeminiAPIKey:  aiCfg.APIKey,
			OpenAIAPIKey:  aiCfg.APIKey,
			OllamaBaseURL: aiCfg.BaseURL,
		})
	}
	clipCount := 3
	if src, err := p.sourceRepo.FindByID(in.SourceID); err == nil && src.ClipCount > 0 {
		clipCount = src.ClipCount
	}
	minSec, maxSec := 20, 55
	if presets, err := p.coreRepo.ListPresets(in.WorkspaceID); err == nil && len(presets) > 0 {
		if presets[0].MinSec > 0 {
			minSec = presets[0].MinSec
		}
		if presets[0].MaxSec > 0 {
			maxSec = presets[0].MaxSec
		}
	}
	stylePrompt = fmt.Sprintf("Pilih tepat %d klip terbaik (durasi masing-masing %d-%d detik). WAJIB setiap klip memiliki start_sec dan end_sec yang berbeda, tersebar merata di seluruh durasi video, dan tidak boleh tumpang tindih. ", clipCount, minSec, maxSec) + stylePrompt

	rawTranscript := ""
	if srtFile := media.FindSourceSRT(filepath.Join(p.cfg.StorageRoot, "raw"), in.SourceID); srtFile != "" {
		if b, err := os.ReadFile(srtFile); err == nil {
			rawTranscript = string(b)
		}
	}
	if rawTranscript == "" {
		dur := 180.0
		if src, err := p.sourceRepo.FindByID(in.SourceID); err == nil && src.RawFilePath != "" {
			if d := p.runner.ProbeDuration(ctx, src.RawFilePath); d > 0 {
				dur = d
			}
		}
		rawTranscript = fmt.Sprintf("Durasi total video: %.0f detik. Pilih sendiri %d momen terbaik (start_sec dan end_sec, durasi %d-%d detik) secara bebas di rentang 0 sampai %.0f detik sesuai aturan gaya.", dur, clipCount, minSec, maxSec, dur)
	}

	var found []tracks.ClipTrack
	if len(rawTranscript) > 6000 && clipCount > 5 {
		numChunks := (clipCount + 4) / 5
		maxChunks := len(rawTranscript) / 4000
		if maxChunks < 1 {
			maxChunks = 1
		}
		if numChunks > maxChunks {
			numChunks = maxChunks
		}
		chunkLen := len(rawTranscript) / numChunks
		remaining := clipCount
		for i := 0; i < numChunks && remaining > 0; i++ {
			perChunk := remaining / (numChunks - i)
			if perChunk < 1 {
				perChunk = 1
			}
			remaining -= perChunk
			start := i * chunkLen
			end := start + chunkLen
			if i == numChunks-1 || end > len(rawTranscript) {
				end = len(rawTranscript)
			}
			seg := rawTranscript[start:end]
			if len(seg) > 12000 {
				seg = seg[:12000]
			}
			segPrompt := fmt.Sprintf("Segmen %d/%d: Pilih tepat %d klip terbaik (durasi %d-%d detik) dari transkrip segmen ini. WAJIB start_sec dan end_sec berbeda dan tidak tumpang tindih. ", i+1, numChunks, perChunk, minSec, maxSec) + stylePrompt
			batch, err := p.trackSvc.FindAndSaveTracksWithGateway(ctx, gw, in.WorkspaceID, in.SourceID, seg, segPrompt)
			if err != nil {
				continue
			}
			found = append(found, batch...)
		}
		if len(found) == 0 {
			err := fmt.Errorf("tidak ada kandidat klip yang berhasil dihasilkan dari %d segmen", numChunks)
			p.hub.Broadcast(websocket.Event{WorkspaceID: in.WorkspaceID, Type: "failed", ResourceID: in.SourceID, Message: err.Error()})
			return err
		}
	} else {
		transcript := rawTranscript
		if len(transcript) > 15000 {
			const chunks = 5
			const chunkSize = 3000
			step := (len(transcript) - chunkSize) / (chunks - 1)
			parts := make([]string, 0, chunks)
			for i := 0; i < chunks; i++ {
				start := i * step
				end := start + chunkSize
				if end > len(transcript) {
					end = len(transcript)
				}
				parts = append(parts, transcript[start:end])
			}
			transcript = strings.Join(parts, "\n\n...\n\n")
		}
		var err error
		found, err = p.trackSvc.FindAndSaveTracksWithGateway(ctx, gw, in.WorkspaceID, in.SourceID, transcript, stylePrompt)
		if err != nil {
			p.hub.Broadcast(websocket.Event{WorkspaceID: in.WorkspaceID, Type: "failed", ResourceID: in.SourceID, Message: err.Error()})
			return err
		}
	}
	p.hub.Broadcast(websocket.Event{WorkspaceID: in.WorkspaceID, Type: "tracks_ready", ResourceID: in.SourceID, Progress: 60, Message: "Candidate tracks ready", Payload: found})
	notifyWorkspace(p, in.WorkspaceID, "Kandidat Klip Siap (60%)", fmt.Sprintf("%d momen terbaik siap dirender.", len(found)), "success")
	return nil
}

func (p *pipeline) ClipRender(ctx context.Context, in jobs.ClipRenderPayload) error {
	p.hub.Broadcast(websocket.Event{WorkspaceID: in.WorkspaceID, Type: "cutting_clip", ResourceID: in.ClipID, Progress: 75, Message: "Rendering vertical clip"})

	src, err := p.sourceRepo.FindByID(in.SourceID)
	if err != nil {
		_ = p.clipRepo.UpdateRenderResult(in.ClipID, "failed", "", "", "")
		return err
	}
	trk, err := p.trackRepo.FindByID(in.TrackID)
	if err != nil {
		_ = p.clipRepo.UpdateRenderResult(in.ClipID, "failed", "", "", "")
		return err
	}

	var clipSRTPath string
	if srcSRT := media.FindSourceSRT(filepath.Join(p.cfg.StorageRoot, "raw"), in.SourceID); srcSRT != "" {
		targetSRT := filepath.Join(p.cfg.StorageRoot, "subtitles", in.ClipID+".srt")
		if err := media.SliceSRT(srcSRT, targetSRT, trk.StartSec, trk.EndSec); err == nil {
			clipSRTPath = targetSRT
		}
	}

	outPath := filepath.Join(p.cfg.StorageRoot, "clips", in.ClipID+".mp4")
	logoPath, watermarkText := "", ""
	if b, err := p.coreRepo.GetBranding(in.WorkspaceID); err == nil && b.Enabled {
		logoPath = b.LogoPath
		parts := make([]string, 0, 3)
		if b.WatermarkText != "" {
			parts = append(parts, b.WatermarkText)
		}
		parts = append(parts, "TONTON SELENGKAPNYA DI")
		if ch := p.runner.ProbeChannel(ctx, src.SourceURL); ch != "" {
			parts = append(parts, "YT "+ch)
		}
		watermarkText = strings.Join(parts, "\n")
	}
	if err := p.runner.CutClipWithBranding(ctx, src.RawFilePath, outPath, clipSRTPath, in.AspectRatio, logoPath, watermarkText, trk.StartSec, trk.EndSec); err != nil {
		_ = p.clipRepo.UpdateRenderResult(in.ClipID, "failed", "", "", "")
		p.hub.Broadcast(websocket.Event{WorkspaceID: in.WorkspaceID, Type: "failed", ResourceID: in.ClipID, Message: err.Error()})
		return err
	}

	drafts, _ := p.aiGW.DraftCopy(ctx, "Clip highlight", trk.Reason)
	draftBytes, _ := json.Marshal(drafts)
	_ = p.clipRepo.UpdateRenderResult(in.ClipID, "ready", outPath, clipSRTPath, string(draftBytes))
	p.hub.Broadcast(websocket.Event{WorkspaceID: in.WorkspaceID, Type: "ready_for_review", ResourceID: in.ClipID, Progress: 100, Message: "Clip ready for review"})
	notifyWorkspace(p, in.WorkspaceID, "Klip Siap (100%)", "Render klip selesai dan siap direview.", "success")
	return nil
}

func notifyWorkspace(p *pipeline, workspaceID, title, message, typ string) {
	wsID, err := uuid.Parse(workspaceID)
	if err != nil {
		return
	}
	_ = p.coreRepo.CreateNotification(&core.Notification{
		ID:          uuid.New(),
		WorkspaceID: wsID,
		UserID:      wsID,
		Title:       title,
		Message:     message,
		Type:        typ,
	})
}

func (p *pipeline) Audit(_ context.Context, raw json.RawMessage) error {
	var entry core.AuditLog
	if err := json.Unmarshal(raw, &entry); err != nil {
		return err
	}
	return p.coreRepo.CreateAuditLog(&entry)
}

/* -------------------------------------------------------------------------- */
/* RabbitMQ consumers                                                         */
/* -------------------------------------------------------------------------- */

func startIngestConsumer(ctx context.Context, rmq *config.RabbitMQ, pipe *pipeline) {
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
			var payload jobs.IngestPayload
			if err := json.Unmarshal(d.Body, &payload); err != nil {
				continue
			}
			if err := pipe.Ingest(ctx, payload); err != nil {
				log.Printf("ingest worker: %v", err)
			}
		}
	}
}

func startTrackFinderConsumer(ctx context.Context, rmq *config.RabbitMQ, pipe *pipeline) {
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
			var payload jobs.TrackFinderPayload
			if err := json.Unmarshal(d.Body, &payload); err != nil {
				continue
			}
			if err := pipe.TrackFinder(ctx, payload); err != nil {
				log.Printf("track finder worker: %v", err)
			}
		}
	}
}

func startClipRenderConsumer(ctx context.Context, rmq *config.RabbitMQ, pipe *pipeline) {
	msgs, err := rmq.Channel.Consume(config.QueueClipRender, "", true, false, false, false, nil)
	if err != nil {
		log.Printf("clip render worker consume error: %v", err)
		return
	}
	sem := make(chan struct{}, pipe.cfg.FFMPEGMaxConcurrency)

	for {
		select {
		case <-ctx.Done():
			return
		case d, ok := <-msgs:
			if !ok {
				return
			}
			var payload jobs.ClipRenderPayload
			if err := json.Unmarshal(d.Body, &payload); err != nil {
				continue
			}
			sem <- struct{}{}
			go func() {
				defer func() { <-sem }()
				if err := pipe.ClipRender(ctx, payload); err != nil {
					log.Printf("clip render worker: %v", err)
				}
			}()
		}
	}
}

func startAuditConsumer(ctx context.Context, rmq *config.RabbitMQ, pipe *pipeline) {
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
			if err := pipe.Audit(ctx, d.Body); err != nil {
				log.Printf("audit worker: %v", err)
			}
		}
	}
}