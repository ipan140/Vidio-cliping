package clips

import (
	"time"

	"github.com/google/uuid"
)

type RenderedClip struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	WorkspaceID   uuid.UUID `gorm:"type:uuid;index;not null" json:"workspace_id"`
	SourceID      uuid.UUID `gorm:"type:uuid;index;not null" json:"source_id"`
	TrackID       uuid.UUID `gorm:"type:uuid;index;not null" json:"track_id"`
	AspectRatio   string    `gorm:"default:9:16" json:"aspect_ratio"`
	VideoPath     string    `json:"video_path"`
	SRTPath       string    `json:"srt_path"`
	ThumbnailURL  string    `json:"thumbnail_url"`
	Hook          string    `json:"hook"`
	DraftCopyJSON string    `gorm:"type:text" json:"draft_copy_json"`
	Status        string    `gorm:"default:queued" json:"status"` // queued | rendering | ready | failed
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func (RenderedClip) TableName() string { return "clips.rendered_clips" }
