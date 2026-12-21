package core

import (
	"clipper-backend/pkg/crypto"
	"gorm.io/gorm"
)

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

func (r *Repository) UpdateWorkspace(id, ownerID, name string) (*Workspace, error) {
	if err := r.db.Model(&Workspace{}).Where("id = ? AND owner_id = ?", id, ownerID).Update("name", name).Error; err != nil {
		return nil, err
	}
	var w Workspace
	if err := r.db.Where("id = ?", id).First(&w).Error; err != nil {
		return nil, err
	}
	return &w, nil
}

func (r *Repository) DeleteWorkspace(id, ownerID string) error {
	return r.db.Where("id = ? AND owner_id = ?", id, ownerID).Delete(&Workspace{}).Error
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

func (r *Repository) UpdatePreset(id, name, aspectRatio string, burnSub bool, minSec, maxSec int) (*Preset, error) {
	updates := map[string]interface{}{"burn_sub": burnSub}
	if name != "" {
		updates["name"] = name
	}
	if aspectRatio != "" {
		updates["aspect_ratio"] = aspectRatio
	}
	if minSec > 0 {
		updates["min_sec"] = minSec
	}
	if maxSec > 0 {
		updates["max_sec"] = maxSec
	}
	if err := r.db.Model(&Preset{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		return nil, err
	}
	var p Preset
	if err := r.db.Where("id = ?", id).First(&p).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *Repository) DeletePreset(id string) error {
	return r.db.Where("id = ?", id).Delete(&Preset{}).Error
}

func (r *Repository) ActivatePreset(id string) error {
	var p Preset
	if err := r.db.Where("id = ?", id).First(&p).Error; err != nil {
		return err
	}
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&Preset{}).Where("workspace_id = ?", p.WorkspaceID).Update("is_active", false).Error; err != nil {
			return err
		}
		return tx.Model(&Preset{}).Where("id = ?", p.ID).Update("is_active", true).Error
	})
}

func (r *Repository) UpdateStyleRule(id, ruleName, prompt string) (*StyleRule, error) {
	updates := map[string]interface{}{}
	if ruleName != "" {
		updates["rule_name"] = ruleName
	}
	if prompt != "" {
		updates["prompt"] = prompt
	}
	if len(updates) > 0 {
		if err := r.db.Model(&StyleRule{}).Where("id = ?", id).Updates(updates).Error; err != nil {
			return nil, err
		}
	}
	var rule StyleRule
	if err := r.db.Where("id = ?", id).First(&rule).Error; err != nil {
		return nil, err
	}
	return &rule, nil
}

func (r *Repository) DeleteStyleRule(id string) error {
	return r.db.Where("id = ?", id).Delete(&StyleRule{}).Error
}

func (r *Repository) ListLanguages() ([]Language, error) {
	var list []Language
	err := r.db.Order("created_at ASC").Find(&list).Error
	return list, err
}

func (r *Repository) CreateLanguage(l *Language) error {
	return r.db.Create(l).Error
}

func (r *Repository) UpdateLanguage(id, code, label string) (*Language, error) {
	updates := map[string]interface{}{}
	if code != "" {
		updates["code"] = code
	}
	if label != "" {
		updates["label"] = label
	}
	if len(updates) > 0 {
		if err := r.db.Model(&Language{}).Where("id = ?", id).Updates(updates).Error; err != nil {
			return nil, err
		}
	}
	var l Language
	if err := r.db.Where("id = ?", id).First(&l).Error; err != nil {
		return nil, err
	}
	return &l, nil
}

func (r *Repository) DeleteLanguage(id string) error {
	return r.db.Where("id = ?", id).Delete(&Language{}).Error
}

func (r *Repository) GetAIConfig(workspaceID string) (*AIConfig, error) {
	var cfg AIConfig
	if err := r.db.Where("workspace_id = ? AND is_active = ?", workspaceID, true).First(&cfg).Error; err != nil {
		if err2 := r.db.Where("workspace_id = ?", workspaceID).Order("updated_at DESC").First(&cfg).Error; err2 != nil {
			return nil, err2
		}
	}
	if plain, err := crypto.DecryptSecret(cfg.APIKey); err == nil {
		cfg.APIKey = plain
	}
	return &cfg, nil
}

func (r *Repository) ListAIConfigs(workspaceID string) ([]AIConfig, error) {
	var list []AIConfig
	if err := r.db.Where("workspace_id = ?", workspaceID).Order("updated_at DESC").Find(&list).Error; err != nil {
		return nil, err
	}
	for i := range list {
		if plain, err := crypto.DecryptSecret(list[i].APIKey); err == nil {
			list[i].APIKey = plain
		}
	}
	return list, nil
}

func (r *Repository) CreateAIConfig(cfg *AIConfig) error {
	encKey, err := crypto.EncryptSecret(cfg.APIKey)
	if err != nil {
		return err
	}
	cfg.APIKey = encKey
	var count int64
	r.db.Model(&AIConfig{}).Where("workspace_id = ? AND is_active = ?", cfg.WorkspaceID, true).Count(&count)
	if count == 0 {
		cfg.IsActive = true
	}
	return r.db.Create(cfg).Error
}

func (r *Repository) ActivateAIConfig(id string) error {
	var cfg AIConfig
	if err := r.db.Where("id = ?", id).First(&cfg).Error; err != nil {
		return err
	}
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&AIConfig{}).Where("workspace_id = ?", cfg.WorkspaceID).Update("is_active", false).Error; err != nil {
			return err
		}
		return tx.Model(&AIConfig{}).Where("id = ?", cfg.ID).Update("is_active", true).Error
	})
}

func (r *Repository) DeleteAIConfig(id string) error {
	return r.db.Where("id = ?", id).Delete(&AIConfig{}).Error
}

func (r *Repository) GetBranding(workspaceID string) (*BrandingConfig, error) {
	var b BrandingConfig
	if err := r.db.Where("workspace_id = ? AND enabled = ?", workspaceID, true).First(&b).Error; err != nil {
		if err2 := r.db.Where("workspace_id = ?", workspaceID).Order("updated_at DESC").First(&b).Error; err2 != nil {
			return nil, err2
		}
	}
	return &b, nil
}

func (r *Repository) ListBrandings(workspaceID string) ([]BrandingConfig, error) {
	var list []BrandingConfig
	if err := r.db.Where("workspace_id = ?", workspaceID).Order("updated_at DESC").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *Repository) CreateBranding(b *BrandingConfig) error {
	var count int64
	r.db.Model(&BrandingConfig{}).Where("workspace_id = ? AND enabled = ?", b.WorkspaceID, true).Count(&count)
	if count == 0 {
		b.Enabled = true
	} else if b.Enabled {
		_ = r.db.Model(&BrandingConfig{}).Where("workspace_id = ?", b.WorkspaceID).Update("enabled", false).Error
	}
	return r.db.Create(b).Error
}

func (r *Repository) ActivateBranding(id string) error {
	var b BrandingConfig
	if err := r.db.Where("id = ?", id).First(&b).Error; err != nil {
		return err
	}
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&BrandingConfig{}).Where("workspace_id = ?", b.WorkspaceID).Update("enabled", false).Error; err != nil {
			return err
		}
		return tx.Model(&BrandingConfig{}).Where("id = ?", b.ID).Update("enabled", true).Error
	})
}

func (r *Repository) DeleteBranding(id string) error {
	return r.db.Where("id = ?", id).Delete(&BrandingConfig{}).Error
}

func (r *Repository) UpdateBrandingLogo(id, logoPath string) error {
	return r.db.Model(&BrandingConfig{}).Where("id = ?", id).Update("logo_path", logoPath).Error
}

func (r *Repository) UpsertBranding(b *BrandingConfig) error {
	var existing BrandingConfig
	if err := r.db.Where("workspace_id = ?", b.WorkspaceID).First(&existing).Error; err == nil {
		updates := map[string]interface{}{
			"enabled":        b.Enabled,
			"watermark_text": b.WatermarkText,
		}
		if b.LogoPath != "" {
			updates["logo_path"] = b.LogoPath
		}
		return r.db.Model(&existing).Updates(updates).Error
	}
	return r.db.Create(b).Error
}

func (r *Repository) UpsertAIConfig(cfg *AIConfig) error {
	encKey, err := crypto.EncryptSecret(cfg.APIKey)
	if err != nil {
		return err
	}
	cfg.APIKey = encKey
	var existing AIConfig
	if err := r.db.Where("workspace_id = ?", cfg.WorkspaceID).First(&existing).Error; err == nil {
		return r.db.Model(&existing).Updates(map[string]interface{}{
			"provider": cfg.Provider,
			"model":    cfg.Model,
			"api_key":  cfg.APIKey,
			"base_url": cfg.BaseURL,
		}).Error
	}
	return r.db.Create(cfg).Error
}

func (r *Repository) GetDashboardSummary(workspaceID string) (map[string]int64, error) {
	var totalSources, totalClips, approvedReviews, rejectedReviews int64
	r.db.Table("sources.video_sources").Where("workspace_id = ?", workspaceID).Count(&totalSources)
	r.db.Table("clips.rendered_clips").Where("workspace_id = ?", workspaceID).Count(&totalClips)
	r.db.Table("reviews.clip_reviews").Where("workspace_id = ? AND decision = ?", workspaceID, "approve").Count(&approvedReviews)
	r.db.Table("reviews.clip_reviews").Where("workspace_id = ? AND decision = ?", workspaceID, "reject").Count(&rejectedReviews)
	return map[string]int64{
		"total_sources":    totalSources,
		"total_clips":      totalClips,
		"approved_reviews": approvedReviews,
		"rejected_reviews": rejectedReviews,
	}, nil
}

func (r *Repository) CreateNotification(n *Notification) error {
	return r.db.Create(n).Error
}

func (r *Repository) ListNotifications(userID string) ([]Notification, error) {
	var list []Notification
	err := r.db.Where("user_id = ? OR workspace_id IN (SELECT id FROM core.workspaces WHERE owner_id = ?)", userID, userID).
		Order("created_at DESC").Limit(50).Find(&list).Error
	return list, err
}

func (r *Repository) MarkNotificationRead(id, userID string) error {
	return r.db.Model(&Notification{}).Where("id = ? AND user_id = ?", id, userID).Update("is_read", true).Error
}
