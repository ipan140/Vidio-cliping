package sources

import "gorm.io/gorm"

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(s *VideoSource) error {
	return r.db.Create(s).Error
}

func (r *Repository) FindByID(id string) (*VideoSource, error) {
	var s VideoSource
	if err := r.db.Where("id = ?", id).First(&s).Error; err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *Repository) ListByWorkspace(workspaceID string) ([]VideoSource, error) {
	var list []VideoSource
	err := r.db.Where("workspace_id = ?", workspaceID).Order("created_at DESC").Find(&list).Error
	return list, err
}

func (r *Repository) UpdateStatus(id, status, rawPath string) error {
	updates := map[string]interface{}{"status": status}
	if rawPath != "" {
		updates["raw_file_path"] = rawPath
	}
	return r.db.Model(&VideoSource{}).Where("id = ?", id).Updates(updates).Error
}
