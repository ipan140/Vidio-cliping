package sources

import (
	"os"

	"gorm.io/gorm"
)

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

func (r *Repository) ListByGroup(groupID string) ([]VideoSource, error) {
	var list []VideoSource
	err := r.db.Where("group_id = ?", groupID).Order("created_at DESC").Find(&list).Error
	return list, err
}

func (r *Repository) CreateGroup(g *VideoGroup) error {
	return r.db.Create(g).Error
}

func (r *Repository) ListGroupsByWorkspace(workspaceID string) ([]VideoGroup, error) {
	var list []VideoGroup
	err := r.db.Where("workspace_id = ?", workspaceID).Order("created_at DESC").Find(&list).Error
	return list, err
}

func (r *Repository) UpdateGroup(groupID, name, status string) (*VideoGroup, error) {
	updates := map[string]interface{}{}
	if name != "" {
		updates["name"] = name
	}
	if status != "" {
		updates["status"] = status
	}
	if len(updates) > 0 {
		if err := r.db.Model(&VideoGroup{}).Where("id = ?", groupID).Updates(updates).Error; err != nil {
			return nil, err
		}
	}
	var g VideoGroup
	if err := r.db.Where("id = ?", groupID).First(&g).Error; err != nil {
		return nil, err
	}
	return &g, nil
}

func (r *Repository) DeleteSource(id string) error {
	var src VideoSource
	if err := r.db.Where("id = ?", id).First(&src).Error; err == nil && src.RawFilePath != "" {
		_ = os.Remove(src.RawFilePath)
	}
	var clipFiles []struct {
		VideoPath string
		SRTPath   string
	}
	if err := r.db.Table("clips.rendered_clips").Select("video_path, srt_path").Where("source_id = ?", id).Find(&clipFiles).Error; err == nil {
		for _, f := range clipFiles {
			if f.VideoPath != "" {
				_ = os.Remove(f.VideoPath)
			}
			if f.SRTPath != "" {
				_ = os.Remove(f.SRTPath)
			}
		}
	}
	_ = r.db.Exec("DELETE FROM clips.rendered_clips WHERE source_id = ?", id).Error
	_ = r.db.Exec("DELETE FROM tracks.clip_tracks WHERE source_id = ?", id).Error
	return r.db.Where("id = ?", id).Delete(&VideoSource{}).Error
}

func (r *Repository) UpdateSource(id, title, subLang string) (*VideoSource, error) {
	updates := map[string]interface{}{}
	if title != "" {
		updates["title"] = title
	}
	if subLang != "" {
		updates["sub_lang"] = subLang
	}
	if len(updates) > 0 {
		if err := r.db.Model(&VideoSource{}).Where("id = ?", id).Updates(updates).Error; err != nil {
			return nil, err
		}
	}
	return r.FindByID(id)
}

func (r *Repository) DeleteGroup(groupID string) error {
	_ = r.db.Where("group_id = ?", groupID).Delete(&VideoSource{}).Error
	return r.db.Where("id = ?", groupID).Delete(&VideoGroup{}).Error
}

func (r *Repository) UpdateStatus(id, status, rawPath string) error {
	updates := map[string]interface{}{"status": status}
	if rawPath != "" {
		updates["raw_file_path"] = rawPath
	}
	return r.db.Model(&VideoSource{}).Where("id = ?", id).Updates(updates).Error
}

func (r *Repository) UpdateDuration(id string, durationSec float64) error {
	if durationSec <= 0 {
		return nil
	}
	return r.db.Model(&VideoSource{}).Where("id = ?", id).Update("duration_sec", durationSec).Error
}
