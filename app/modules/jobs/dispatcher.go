package jobs

import (
	"context"
	"encoding/json"
	"time"

	"clipper-backend/config"

	amqp "github.com/rabbitmq/amqp091-go"
)

// Dispatcher is the queue boundary used by the domain services. Two
// implementations exist:
//
//   - RMQDispatcher publishes to RabbitMQ (production / multi-node).
//   - DBDispatcher stores jobs in Postgres and lets the in-process Worker drain
//     them, so the app keeps working when the broker is unreachable.
//
// Picking one is a startup decision in cmd/server; callers stay unchanged.
type Dispatcher interface {
	Ingest(ctx context.Context, payload IngestPayload) error
	TrackFinder(ctx context.Context, payload TrackFinderPayload) error
	ClipRender(ctx context.Context, payload ClipRenderPayload) error
}

/* -------------------------------------------------------------------------- */
/* database-backed dispatcher                                                 */
/* -------------------------------------------------------------------------- */

type DBDispatcher struct {
	repo *Repository
}

func NewDBDispatcher(repo *Repository) *DBDispatcher {
	return &DBDispatcher{repo: repo}
}

func (d *DBDispatcher) Ingest(ctx context.Context, payload IngestPayload) error {
	_, err := d.repo.Enqueue(ctx, TypeIngest, payload, time.Now())
	return err
}

func (d *DBDispatcher) TrackFinder(ctx context.Context, payload TrackFinderPayload) error {
	_, err := d.repo.Enqueue(ctx, TypeTrackFinder, payload, time.Now())
	return err
}

func (d *DBDispatcher) ClipRender(ctx context.Context, payload ClipRenderPayload) error {
	_, err := d.repo.Enqueue(ctx, TypeClipRender, payload, time.Now())
	return err
}

/* -------------------------------------------------------------------------- */
/* RabbitMQ dispatcher                                                        */
/* -------------------------------------------------------------------------- */

type RMQDispatcher struct {
	rmq *config.RabbitMQ
}

func NewRMQDispatcher(rmq *config.RabbitMQ) *RMQDispatcher {
	return &RMQDispatcher{rmq: rmq}
}

func (d *RMQDispatcher) publish(ctx context.Context, routingKey string, payload any) error {
	if d.rmq == nil || d.rmq.Channel == nil {
		return nil
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	return d.rmq.Channel.PublishWithContext(ctx, config.ExchangeMedia, routingKey, false, false, amqp.Publishing{
		ContentType: "application/json",
		Body:        body,
	})
}

func (d *RMQDispatcher) Ingest(ctx context.Context, payload IngestPayload) error {
	return d.publish(ctx, config.RoutingIngest, payload)
}

func (d *RMQDispatcher) TrackFinder(ctx context.Context, payload TrackFinderPayload) error {
	return d.publish(ctx, config.RoutingTrackFinder, payload)
}

func (d *RMQDispatcher) ClipRender(ctx context.Context, payload ClipRenderPayload) error {
	return d.publish(ctx, config.RoutingClipRender, payload)
}