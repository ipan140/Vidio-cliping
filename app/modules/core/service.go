package core

import (
	"github.com/google/uuid"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) CreateWorkspace(ownerID, name string) (*Workspace, error) {
	oid, err := uuid.Parse(ownerID)
	if err != nil {
		return nil, err
	}
	w := &Workspace{
		ID:      uuid.New(),
		OwnerID: oid,
		Name:    name,
	}
	if err := s.repo.CreateWorkspace(w); err != nil {
		return nil, err
	}
	return w, nil
}

func (s *Service) ListWorkspaces(ownerID string) ([]Workspace, error) {
	return s.repo.ListWorkspacesByOwner(ownerID)
}
