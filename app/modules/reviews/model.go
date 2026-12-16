package reviews

import (
	"time"

	"github.com/google/uuid"
)

type ClipReview struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	WorkspaceID uuid.UUID `gorm:"type:uuid;index;not null" json:"workspace_id"`
	ClipID      uuid.UUID `gorm:"type:uuid;index;not null" json:"clip_id"`
	ReviewerID  uuid.UUID `gorm:"type:uuid;index;not null" json:"reviewer_id"`
	Decision    string    `gorm:"not null" json:"decision"` // approve | edit | reject
	Feedback    string    `gorm:"type:text" json:"feedback"`
	CreatedAt   time.Time `json:"created_at"`
}

func (ClipReview) TableName() string { return "reviews.clip_reviews" }
