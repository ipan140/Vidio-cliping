package reviews

import "gorm.io/gorm"

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(rev *ClipReview) error {
	return r.db.Create(rev).Error
}

func (r *Repository) ListByClip(clipID string) ([]ClipReview, error) {
	var list []ClipReview
	err := r.db.Where("clip_id = ?", clipID).Order("created_at DESC").Find(&list).Error
	return list, err
}

func (r *Repository) ListRecentByWorkspace(workspaceID string, limit int) ([]ClipReview, error) {
	var list []ClipReview
	err := r.db.Where("workspace_id = ?", workspaceID).Order("created_at DESC").Limit(limit).Find(&list).Error
	return list, err
}
