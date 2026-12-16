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

func (s *Service) IngestURL(ctx context.Context, workspaceID, rawURL, subLang string) (*VideoSource, error) {
	u, err := url.ParseRequestURI(rawURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return nil, err
	}
	wsID, err := uuid.Parse(workspaceID)
	if err != nil {
		return nil, err
	}

	if subLang == "" {
		subLang = "en,id"
	}
	src := &VideoSource{
		ID:          uuid.New(),
		WorkspaceID: wsID,
		SourceURL:   rawURL,
		SubLang:     subLang,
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
			"sub_lang":     subLang,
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

func (s *Service) BatchIngestURLs(ctx context.Context, workspaceID, groupName string, urls []string) (uuid.UUID, []VideoSource, error) {
	wsID, err := uuid.Parse(workspaceID)
	if err != nil {
		return uuid.Nil, nil, err
	}
	groupID := uuid.New()
	if groupName == "" {
		groupName = "Untitled Group"
	}
	_ = s.repo.CreateGroup(&VideoGroup{
		ID:          groupID,
		WorkspaceID: wsID,
		Name:        groupName,
		TotalVideos: len(urls),
		Status:      "queued",
	})
	var created []VideoSource

	for _, rawURL := range urls {
		u, err := url.ParseRequestURI(rawURL)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
			continue
		}
		src := &VideoSource{
			ID:          uuid.New(),
			WorkspaceID: wsID,
			GroupID:     &groupID,
			GroupName:   groupName,
			SourceURL:   rawURL,
			Status:      "queued",
		}
		if err := s.repo.Create(src); err != nil {
			return groupID, created, err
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
		created = append(created, *src)
	}
	return groupID, created, nil
}

func (s *Service) ListByGroup(groupID string) ([]VideoSource, error) {
	return s.repo.ListByGroup(groupID)
}

func (s *Service) ListGroups(workspaceID string) ([]VideoGroup, error) {
	return s.repo.ListGroupsByWorkspace(workspaceID)
}

func (s *Service) UpdateGroup(groupID, name, status string) (*VideoGroup, error) {
	return s.repo.UpdateGroup(groupID, name, status)
}

func (s *Service) DeleteSource(id string) error {
	return s.repo.DeleteSource(id)
}

func (s *Service) UpdateSource(id, title, subLang string) (*VideoSource, error) {
	return s.repo.UpdateSource(id, title, subLang)
}

func (s *Service) DeleteGroup(groupID string) error {
	return s.repo.DeleteGroup(groupID)
}

func (s *Service) RetrySource(ctx context.Context, workspaceID, id string) (*VideoSource, error) {
	src, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	_ = s.repo.UpdateStatus(id, "queued", "")
	_ = s.cache.SetStatus(ctx, id, "queued")
	if s.rmq != nil && s.rmq.Channel != nil {
		body, _ := json.Marshal(map[string]string{
			"source_id":    src.ID.String(),
			"workspace_id": workspaceID,
			"source_url":   src.SourceURL,
		})
		_ = s.rmq.Channel.PublishWithContext(ctx, config.ExchangeMedia, config.RoutingIngest, false, false, amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		})
	}
	src.Status = "queued"
	return src, nil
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
