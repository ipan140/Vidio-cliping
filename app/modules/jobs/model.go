package jobs

import (
	"time"

	"github.com/google/uuid"
)

// Job is a durable unit of asynchronous work. It backs the "database queue"
// fallback used when RabbitMQ is unreachable: the same payloads that would be
// published to the broker are stored here and executed in-process.
type Job struct {
	ID         uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	Type       string     `gorm:"not null;index" json:"type"`
	Payload    string     `gorm:"type:text;not null" json:"payload"`
	Status     string     `gorm:"not null;default:queued;index" json:"status"` // queued | running | done | failed
	Attempts   int        `gorm:"default:0" json:"attempts"`
	LastError  string     `gorm:"type:text" json:"last_error"`
	RunAt      time.Time  `gorm:"index" json:"run_at"`
	StartedAt  *time.Time `json:"started_at"`
	FinishedAt *time.Time `json:"finished_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

func (Job) TableName() string { return "jobs.jobs" }

const (
	StatusQueued  = "queued"
	StatusRunning = "running"
	StatusDone    = "done"
	StatusFailed  = "failed"
)

const (
	TypeIngest      = "ingest"
	TypeTrackFinder = "track_finder"
	TypeClipRender  = "clip_render"
	TypeAudit       = "audit"
)

// Job types mirrored from the RabbitMQ routing keys, so a handler can be shared
// between the broker path and the database path.
type IngestPayload struct {
	SourceID    string `json:"source_id"`
	WorkspaceID string `json:"workspace_id"`
	SourceURL   string `json:"source_url"`
	SubLang     string `json:"sub_lang"`
}

type TrackFinderPayload struct {
	SourceID    string `json:"source_id"`
	WorkspaceID string `json:"workspace_id"`
}

type ClipRenderPayload struct {
	ClipID      string `json:"clip_id"`
	WorkspaceID string `json:"workspace_id"`
	SourceID    string `json:"source_id"`
	TrackID     string `json:"track_id"`
	AspectRatio string `json:"aspect_ratio"`
}