package tracks

import (
	"time"

	"github.com/google/uuid"
)

type ClipTrack struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	WorkspaceID uuid.UUID `gorm:"type:uuid;index;not null" json:"workspace_id"`
	SourceID    uuid.UUID `gorm:"type:uuid;index;not null" json:"source_id"`
	StartSec    float64   `json:"start_sec"`
	EndSec      float64   `json:"end_sec"`
	Score       float64   `json:"score"`
	Reason      string    `gorm:"type:text" json:"reason"`
	Method      string    `gorm:"default:ai" json:"method"` // transcript | audio | ai | deterministic
	Status      string    `gorm:"default:candidate" json:"status"` // candidate | selected | rendered
	CreatedAt   time.Time `json:"created_at"`
}

func (ClipTrack) TableName() string { return "tracks.clip_tracks" }
