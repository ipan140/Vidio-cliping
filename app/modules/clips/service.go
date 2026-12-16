package clips

import (
	"context"
	"encoding/json"

	"clipper-backend/config"

	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"
)

type Service struct {
	repo  *Repository
	cache *Cache
	rmq   *config.RabbitMQ
}

func NewService(repo *Repository, cache *Cache, rmq *config.RabbitMQ) *Service {
	return &Service{repo: repo, cache: cache, rmq: rmq}
}

func (s *Service) QueueRender(ctx context.Context, workspaceID, sourceID, trackID, hook, aspectRatio string) (*RenderedClip, error) {
	if aspectRatio == "" {
		aspectRatio = "9:16"
	}
	wsID, err := uuid.Parse(workspaceID)
	if err != nil {
		return nil, err
	}
	srcID, err := uuid.Parse(sourceID)
	if err != nil {
		return nil, err
	}
	trkID, err := uuid.Parse(trackID)
	if err != nil {
		return nil, err
	}

	clip := &RenderedClip{
		ID:          uuid.New(),
		WorkspaceID: wsID,
		SourceID:    srcID,
		TrackID:     trkID,
		AspectRatio: aspectRatio,
		Hook:        hook,
		Status:      "queued",
	}
	if err := s.repo.Create(clip); err != nil {
		return nil, err
	}
	_ = s.cache.SetRenderStatus(ctx, clip.ID.String(), "queued")

	if s.rmq != nil && s.rmq.Channel != nil {
		body, _ := json.Marshal(map[string]string{
			"clip_id":      clip.ID.String(),
			"workspace_id": workspaceID,
			"source_id":    sourceID,
			"track_id":     trackID,
			"aspect_ratio": aspectRatio,
		})
		_ = s.rmq.Channel.PublishWithContext(ctx, config.ExchangeMedia, config.RoutingClipRender, false, false, amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		})
	}
	return clip, nil
}

func (s *Service) ListBySource(sourceID string) ([]RenderedClip, error) {
	return s.repo.ListBySource(sourceID)
}

func (s *Service) GetClip(id string) (*RenderedClip, error) {
	return s.repo.FindByID(id)
}

func (s *Service) UpdateClipCopy(id, hook, draftCopyJSON string) (*RenderedClip, error) {
	return s.repo.UpdateCopy(id, hook, draftCopyJSON)
}
