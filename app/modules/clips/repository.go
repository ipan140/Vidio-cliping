package clips

import "gorm.io/gorm"

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(c *RenderedClip) error {
	return r.db.Create(c).Error
}

func (r *Repository) FindByID(id string) (*RenderedClip, error) {
	var c RenderedClip
	if err := r.db.Where("id = ?", id).First(&c).Error; err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *Repository) ListBySource(sourceID string) ([]RenderedClip, error) {
	var list []RenderedClip
	err := r.db.Where("source_id = ?", sourceID).Find(&list).Error
	return list, err
}

func (r *Repository) UpdateRenderResult(id, status, videoPath, srtPath, draftCopyJSON string) error {
	updates := map[string]interface{}{"status": status}
	if videoPath != "" {
		updates["video_path"] = videoPath
	}
	if srtPath != "" {
		updates["srt_path"] = srtPath
	}
	if draftCopyJSON != "" {
		updates["draft_copy_json"] = draftCopyJSON
	}
	return r.db.Model(&RenderedClip{}).Where("id = ?", id).Updates(updates).Error
}

func (r *Repository) UpdateCopy(id, hook, draftCopyJSON string) (*RenderedClip, error) {
	updates := map[string]interface{}{}
	if hook != "" {
		updates["hook"] = hook
	}
	if draftCopyJSON != "" {
		updates["draft_copy_json"] = draftCopyJSON
	}
	if len(updates) > 0 {
		if err := r.db.Model(&RenderedClip{}).Where("id = ?", id).Updates(updates).Error; err != nil {
			return nil, err
		}
	}
	return r.FindByID(id)
}

func (r *Repository) UpdateThumbnail(id, thumbnailURL string) (*RenderedClip, error) {
	if err := r.db.Model(&RenderedClip{}).Where("id = ?", id).Update("thumbnail_url", thumbnailURL).Error; err != nil {
		return nil, err
	}
	return r.FindByID(id)
}
