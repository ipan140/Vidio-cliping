package sources

import (
	"context"
	"encoding/json"
	"net/url"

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

func (s *Service) IngestURL(ctx context.Context, workspaceID, rawURL string) (*VideoSource, error) {
	u, err := url.ParseRequestURI(rawURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return nil, err
	}
	wsID, err := uuid.Parse(workspaceID)
	if err != nil {
		return nil, err
	}

	src := &VideoSource{
		ID:          uuid.New(),
		WorkspaceID: wsID,
		SourceURL:   rawURL,
		Status:      "queued",
	}
	if err := s.repo.Create(src); err != nil {
		return nil, err
	}
	_ = s.cache.SetStatus(ctx, src.ID.String(), "queued")

	if s.rmq != nil && s.rmq.Channel != nil {
		body, _ := json.Marshal(map[string]string{
			"source_id":    src.ID.String(),
			"workspace_id": workspaceID,
			"source_url":   rawURL,
		})
		_ = s.rmq.Channel.PublishWithContext(ctx, config.ExchangeMedia, config.RoutingIngest, false, false, amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		})
	}
	return src, nil
}

func (s *Service) GetSource(id string) (*VideoSource, error) {
	return s.repo.FindByID(id)
}

func (s *Service) ListSources(workspaceID string) ([]VideoSource, error) {
	return s.repo.ListByWorkspace(workspaceID)
}

func (s *Service) IngestLocalFile(ctx context.Context, workspaceID, filePath, title string) (*VideoSource, error) {
	wsID, err := uuid.Parse(workspaceID)
	if err != nil {
		return nil, err
	}
	src := &VideoSource{
		ID:          uuid.New(),
		WorkspaceID: wsID,
		SourceURL:   "local://" + title,
		Title:       title,
		RawFilePath: filePath,
		Status:      "transcribed",
	}
	if err := s.repo.Create(src); err != nil {
		return nil, err
	}
	_ = s.cache.SetStatus(ctx, src.ID.String(), "transcribed")

	if s.rmq != nil && s.rmq.Channel != nil {
		body, _ := json.Marshal(map[string]string{
			"source_id":    src.ID.String(),
			"workspace_id": workspaceID,
		})
		_ = s.rmq.Channel.PublishWithContext(ctx, config.ExchangeMedia, config.RoutingTrackFinder, false, false, amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		})
	}
	return src, nil
}
