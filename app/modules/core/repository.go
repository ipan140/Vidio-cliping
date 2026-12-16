package core

import "gorm.io/gorm"

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreateWorkspace(w *Workspace) error {
	return r.db.Create(w).Error
}

func (r *Repository) ListWorkspacesByOwner(ownerID string) ([]Workspace, error) {
	var list []Workspace
	err := r.db.Where("owner_id = ?", ownerID).Find(&list).Error
	return list, err
}

func (r *Repository) CreateAuditLog(log *AuditLog) error {
	return r.db.Create(log).Error
}
