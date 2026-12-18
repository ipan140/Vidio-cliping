package sources

import (
	"time"

	"github.com/google/uuid"
)

type VideoGroup struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	WorkspaceID uuid.UUID `gorm:"type:uuid;index;not null" json:"workspace_id"`
	Name        string    `gorm:"not null" json:"name"`
	TotalVideos int       `gorm:"default:0" json:"total_videos"`
	Status      string    `gorm:"default:queued" json:"status"` // queued | processing | completed
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (VideoGroup) TableName() string { return "sources.video_groups" }

type VideoSource struct {
	ID          uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	WorkspaceID uuid.UUID  `gorm:"type:uuid;index;not null" json:"workspace_id"`
	GroupID     *uuid.UUID `gorm:"type:uuid;index" json:"group_id,omitempty"`
	GroupName   string     `json:"group_name,omitempty"`
	SourceURL   string     `gorm:"not null" json:"source_url"`
	Title       string    `json:"title"`
	SubLang     string    `gorm:"default:en,id" json:"sub_lang"`
	ClipCount   int       `gorm:"default:3" json:"clip_count"`
	DurationSec float64   `json:"duration_sec"`
	RawFilePath string    `json:"raw_file_path"`
	Status      string    `gorm:"default:queued" json:"status"` // queued | downloading | transcribed | failed
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (VideoSource) TableName() string { return "sources.video_sources" }

type Transcript struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	SourceID  uuid.UUID `gorm:"type:uuid;index;not null" json:"source_id"`
	Language  string    `gorm:"default:id" json:"language"`
	FullText  string    `gorm:"type:text" json:"full_text"`
	SRTPath   string    `json:"srt_path"`
	CreatedAt time.Time `json:"created_at"`
}

func (Transcript) TableName() string { return "sources.transcripts" }

type TranscriptSegment struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	TranscriptID uuid.UUID `gorm:"type:uuid;index;not null" json:"transcript_id"`
	StartSec     float64   `json:"start_sec"`
	EndSec       float64   `json:"end_sec"`
	Text         string    `gorm:"type:text" json:"text"`
}

func (TranscriptSegment) TableName() string { return "sources.transcript_segments" }
