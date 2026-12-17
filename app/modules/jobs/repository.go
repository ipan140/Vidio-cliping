package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Repository persists queued work and hands it out to one worker at a time.
type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

// Enqueue stores a job to be picked up by the in-process worker.
func (r *Repository) Enqueue(ctx context.Context, jobType string, payload any, runAt time.Time) (*Job, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	job := &Job{
		ID:      uuid.New(),
		Type:    jobType,
		Payload: string(body),
		Status:  StatusQueued,
		RunAt:   runAt,
	}
	if err := r.db.WithContext(ctx).Create(job).Error; err != nil {
		return nil, err
	}
	return job, nil
}

// ClaimNext atomically marks the oldest runnable job as running.
// FOR UPDATE SKIP LOCKED lets several API processes share the queue safely.
func (r *Repository) ClaimNext(ctx context.Context) (*Job, error) {
	var job Job
	err := r.db.WithContext(ctx).Raw(`
		UPDATE jobs.jobs
		SET status = 'running', started_at = now(), attempts = attempts + 1, updated_at = now()
		WHERE id = (
			SELECT id FROM jobs.jobs
			WHERE status = 'queued' AND run_at <= now()
			ORDER BY run_at
			LIMIT 1
			FOR UPDATE SKIP LOCKED
		)
		RETURNING id, type, payload, status, attempts, last_error, run_at,
		          started_at, finished_at, created_at, updated_at
	`).Scan(&job).Error
	if err != nil {
		return nil, err
	}
	if job.ID == uuid.Nil {
		return nil, nil
	}
	return &job, nil
}

func (r *Repository) Complete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Model(&Job{}).Where("id = ?", id).Updates(map[string]any{
		"status":      StatusDone,
		"last_error":  "",
		"finished_at": time.Now(),
	}).Error
}

// Fail retries with exponential backoff until maxAttempts, then gives up so the
// UI can surface a permanent failure instead of an endless loop.
func (r *Repository) Fail(ctx context.Context, job *Job, cause error, maxAttempts int) error {
	message := ""
	if cause != nil {
		message = cause.Error()
	}
	if job.Attempts >= maxAttempts {
		return r.db.WithContext(ctx).Model(&Job{}).Where("id = ?", job.ID).Updates(map[string]any{
			"status":      StatusFailed,
			"last_error":  message,
			"finished_at": time.Now(),
		}).Error
	}
	backoff := time.Duration(job.Attempts*job.Attempts+1) * 20 * time.Second
	return r.db.WithContext(ctx).Model(&Job{}).Where("id = ?", job.ID).Updates(map[string]any{
		"status":     StatusQueued,
		"last_error": message,
		"run_at":     time.Now().Add(backoff),
	}).Error
}

// RequeueStale recovers jobs abandoned by a crash mid-execution.
func (r *Repository) RequeueStale(ctx context.Context, olderThan time.Duration) error {
	return r.db.WithContext(ctx).Exec(`
		UPDATE jobs.jobs
		SET status = 'queued', run_at = now(), updated_at = now()
		WHERE status = 'running' AND started_at < now() - make_interval(secs => ?)
	`, olderThan.Seconds()).Error
}

func (r *Repository) CountByStatus(ctx context.Context, status string) (int64, error) {
	var total int64
	err := r.db.WithContext(ctx).Model(&Job{}).Where("status = ?", status).Count(&total).Error
	return total, err
}

func (r *Repository) CountPending(ctx context.Context) (int64, error) {
	var total int64
	err := r.db.WithContext(ctx).Model(&Job{}).Where("status IN ?", []string{StatusQueued, StatusRunning}).Count(&total).Error
	return total, err
}

// ErrEmptyPayload signals a malformed job row that can never succeed.
var ErrEmptyPayload = errors.New("job payload is empty")