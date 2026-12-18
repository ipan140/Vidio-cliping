package tracks

import (
	"context"

	"clipper-backend/app/modules/core/ai"

	"github.com/google/uuid"
)

type Service struct {
	repo *Repository
	aiGW *ai.Gateway
}

func NewService(repo *Repository, aiGW *ai.Gateway) *Service {
	return &Service{repo: repo, aiGW: aiGW}
}

func (s *Service) FindAndSaveTracks(ctx context.Context, workspaceID, sourceID, transcript, stylePrompt string) ([]ClipTrack, error) {
	return s.FindAndSaveTracksWithGateway(ctx, s.aiGW, workspaceID, sourceID, transcript, stylePrompt)
}

func (s *Service) FindAndSaveTracksWithGateway(ctx context.Context, gw *ai.Gateway, workspaceID, sourceID, transcript, stylePrompt string) ([]ClipTrack, error) {
	if gw == nil {
		gw = s.aiGW
	}
	wsID, err := uuid.Parse(workspaceID)
	if err != nil {
		return nil, err
	}
	srcID, err := uuid.Parse(sourceID)
	if err != nil {
		return nil, err
	}

	candidates, err := gw.RankTracks(ctx, transcript, stylePrompt)
	if err != nil {
		return nil, err
	}

	var items []ClipTrack
	for _, c := range candidates {
		items = append(items, ClipTrack{
			ID:          uuid.New(),
			WorkspaceID: wsID,
			SourceID:    srcID,
			StartSec:    c.StartSec,
			EndSec:      c.EndSec,
			Score:       c.Score,
			Reason:      c.Reason,
			Method:      "ai",
			Status:      "candidate",
		})
	}
	if err := s.repo.CreateBatch(items); err != nil {
		return nil, err
	}
	return items, nil
}

func (s *Service) ListBySource(sourceID string) ([]ClipTrack, error) {
	return s.repo.ListBySource(sourceID)
}
