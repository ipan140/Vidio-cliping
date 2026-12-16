package reviews

import "github.com/google/uuid"

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) SubmitReview(workspaceID, clipID, reviewerID, decision, feedback string) (*ClipReview, error) {
	wsID, err := uuid.Parse(workspaceID)
	if err != nil {
		return nil, err
	}
	cID, err := uuid.Parse(clipID)
	if err != nil {
		return nil, err
	}
	rID, err := uuid.Parse(reviewerID)
	if err != nil {
		return nil, err
	}

	rev := &ClipReview{
		ID:          uuid.New(),
		WorkspaceID: wsID,
		ClipID:      cID,
		ReviewerID:  rID,
		Decision:    decision,
		Feedback:    feedback,
	}
	if err := s.repo.Create(rev); err != nil {
		return nil, err
	}
	return rev, nil
}

func (s *Service) ListByClip(clipID string) ([]ClipReview, error) {
	return s.repo.ListByClip(clipID)
}
