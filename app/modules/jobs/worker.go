package jobs

import (
	"context"
	"encoding/json"
	"log"
	"time"
)

// Handler executes one job type. Returning an error retries the job with
// backoff (up to maxAttempts) so transient failures — a busy ffmpeg, a network
// hiccup on yt-dlp — recover on their own.
type Handler func(ctx context.Context, payload json.RawMessage) error

// Worker drains the database queue inside the API process. It is the fallback
// for deployments without RabbitMQ (local development, single-node installs).
type Worker struct {
	repo       *Repository
	handlers   map[string]Handler
	pollEvery  time.Duration
	maxAttempt int
	jobTimeout time.Duration
}

func NewWorker(repo *Repository) *Worker {
	return &Worker{
		repo:       repo,
		handlers:   make(map[string]Handler),
		pollEvery:  2 * time.Second,
		maxAttempt: 3,
		jobTimeout: 30 * time.Minute,
	}
}

func (w *Worker) Register(jobType string, handler Handler) {
	w.handlers[jobType] = handler
}

// Start blocks until ctx is cancelled, polling for runnable jobs.
func (w *Worker) Start(ctx context.Context) {
	log.Printf("database queue worker started (poll every %s)", w.pollEvery)

	_ = w.repo.RequeueStale(ctx, 15*time.Minute)

	ticker := time.NewTicker(w.pollEvery)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		job, err := w.repo.ClaimNext(ctx)
		if err != nil {
			log.Printf("queue: claim failed: %v", err)
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				continue
			}
		}
		if job == nil {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				continue
			}
		}

		w.run(ctx, job)

		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (w *Worker) run(parent context.Context, job *Job) {
	handler, ok := w.handlers[job.Type]
	if !ok {
		log.Printf("queue: no handler for job type %q (id %s)", job.Type, job.ID)
		_ = w.repo.Fail(parent, job, ErrEmptyPayload, 0)
		return
	}

	ctx, cancel := context.WithTimeout(parent, w.jobTimeout)
	defer cancel()

	log.Printf("queue: running %s job %s (attempt %d)", job.Type, job.ID, job.Attempts)
	start := time.Now()

	if err := handler(ctx, json.RawMessage(job.Payload)); err != nil {
		log.Printf("queue: %s job %s failed after %s: %v", job.Type, job.ID, time.Since(start).Round(time.Millisecond), err)
		_ = w.repo.Fail(parent, job, err, w.maxAttempt)
		return
	}

	log.Printf("queue: %s job %s done in %s", job.Type, job.ID, time.Since(start).Round(time.Millisecond))
	_ = w.repo.Complete(parent, job.ID)
}