package tracks

import "gorm.io/gorm"

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreateBatch(items []ClipTrack) error {
	if len(items) == 0 {
		return nil
	}
	return r.db.Create(&items).Error
}

func (r *Repository) ListBySource(sourceID string) ([]ClipTrack, error) {
	var list []ClipTrack
	err := r.db.Where("source_id = ?", sourceID).Order("score DESC").Find(&list).Error
	return list, err
}

func (r *Repository) FindByID(id string) (*ClipTrack, error) {
	var t ClipTrack
	if err := r.db.Where("id = ?", id).First(&t).Error; err != nil {
		return nil, err
	}
	return &t, nil
}
