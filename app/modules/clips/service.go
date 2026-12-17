package clips

import (
	"context"

	"clipper-backend/app/modules/jobs"

	"github.com/google/uuid"
)

type Service struct {
	repo  *Repository
	cache *Cache
	queue jobs.Dispatcher
}

func NewService(repo *Repository, cache *Cache, queue jobs.Dispatcher) *Service {
	return &Service{repo: repo, cache: cache, queue: queue}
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

	if s.queue != nil {
		_ = s.queue.ClipRender(ctx, jobs.ClipRenderPayload{
			ClipID:      clip.ID.String(),
			WorkspaceID: workspaceID,
			SourceID:    sourceID,
			TrackID:     trackID,
			AspectRatio: aspectRatio,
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

func (s *Service) UpdateThumbnail(id, thumbnailURL string) (*RenderedClip, error) {
	return s.repo.UpdateThumbnail(id, thumbnailURL)
}