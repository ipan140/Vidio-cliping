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

func (r *Repository) ListActiveStyleRules(workspaceID string) ([]StyleRule, error) {
	var rules []StyleRule
	err := r.db.Where("workspace_id = ? AND is_active = ?", workspaceID, true).Find(&rules).Error
	return rules, err
}

func (r *Repository) CreateStyleRule(rule *StyleRule) error {
	return r.db.Create(rule).Error
}

func (r *Repository) CreatePreset(p *Preset) error {
	return r.db.Create(p).Error
}

func (r *Repository) ListPresets(workspaceID string) ([]Preset, error) {
	var list []Preset
	err := r.db.Where("workspace_id = ?", workspaceID).Find(&list).Error
	return list, err
}
