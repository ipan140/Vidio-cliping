package core

import (
	"time"

	"github.com/google/uuid"
)

type Workspace struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	OwnerID   uuid.UUID `gorm:"type:uuid;index;not null" json:"owner_id"`
	Name      string    `gorm:"not null" json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (Workspace) TableName() string { return "core.workspaces" }

type Preset struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	WorkspaceID uuid.UUID `gorm:"type:uuid;index;not null" json:"workspace_id"`
	Name        string    `gorm:"not null" json:"name"`
	AspectRatio string    `gorm:"default:9:16" json:"aspect_ratio"`
	BurnSub     bool      `gorm:"default:true" json:"burn_sub"`
	MinSec      int       `gorm:"default:15" json:"min_sec"`
	MaxSec      int       `gorm:"default:60" json:"max_sec"`
	IsActive    bool      `gorm:"default:false" json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
}

func (Preset) TableName() string { return "core.presets" }

type StyleRule struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	WorkspaceID uuid.UUID `gorm:"type:uuid;index;not null" json:"workspace_id"`
	RuleName    string    `gorm:"not null" json:"rule_name"`
	Prompt      string    `gorm:"type:text;not null" json:"prompt"`
	IsActive    bool      `gorm:"default:true" json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
}

func (StyleRule) TableName() string { return "core.style_rules" }

type AuditLog struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	WorkspaceID uuid.UUID `gorm:"type:uuid;index" json:"workspace_id"`
	UserID      uuid.UUID `gorm:"type:uuid;index" json:"user_id"`
	Action      string    `gorm:"not null" json:"action"`
	Resource    string    `gorm:"not null" json:"resource"`
	Details     string    `gorm:"type:text" json:"details"`
	CreatedAt   time.Time `json:"created_at"`
}

func (AuditLog) TableName() string { return "core.audit_logs" }

type Notification struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	WorkspaceID uuid.UUID `gorm:"type:uuid;index" json:"workspace_id"`
	UserID      uuid.UUID `gorm:"type:uuid;index;not null" json:"user_id"`
	Title       string    `gorm:"not null" json:"title"`
	Message     string    `gorm:"type:text;not null" json:"message"`
	Type        string    `gorm:"default:info" json:"type"` // info | success | warning | error
	IsRead      bool      `gorm:"default:false" json:"is_read"`
	CreatedAt   time.Time `json:"created_at"`
}

func (Notification) TableName() string { return "core.notifications" }

type Language struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	Code      string    `gorm:"uniqueIndex;not null" json:"code"`
	Label     string    `gorm:"not null" json:"label"`
	CreatedAt time.Time `json:"created_at"`
}

func (Language) TableName() string { return "core.languages" }

type AIConfig struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	WorkspaceID uuid.UUID `gorm:"type:uuid;index;not null" json:"workspace_id"`
	Provider    string    `gorm:"default:none" json:"provider"` // gemini | openai | ollama | none
	Model       string    `json:"model"`
	APIKey      string    `json:"api_key"`
	BaseURL     string    `json:"base_url"`
	IsActive    bool      `gorm:"default:false" json:"is_active"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (AIConfig) TableName() string { return "core.ai_configs" }

type BrandingConfig struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	WorkspaceID   uuid.UUID `gorm:"type:uuid;index;not null" json:"workspace_id"`
	Enabled       bool      `gorm:"default:false" json:"enabled"`
	LogoPath      string    `json:"logo_path"`
	WatermarkText string    `json:"watermark_text"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func (BrandingConfig) TableName() string { return "core.branding_configs" }
