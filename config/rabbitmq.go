package config

import (
	"log"

	amqp "github.com/rabbitmq/amqp091-go"
)

const (
	ExchangeMedia       = "clipper.media"
	QueueIngest         = "clipper.ingest"
	QueueTrackFinder    = "clipper.track_finder"
	QueueClipRender     = "clipper.clip_render"
	QueueAudit          = "clipper.audit"
	RoutingIngest       = "media.ingest"
	RoutingTrackFinder  = "media.track_finder"
	RoutingClipRender   = "media.clip_render"
	RoutingAudit        = "media.audit"
)

type RabbitMQ struct {
	Conn    *amqp.Connection
	Channel *amqp.Channel
}

func ConnectRabbitMQ(cfg *Config) (*RabbitMQ, error) {
	conn, err := amqp.Dial(cfg.RabbitMQURL)
	if err != nil {
		return nil, err
	}

	ch, err := conn.Channel()
	if err != nil {
		_ = conn.Close()
		return nil, err
	}

	if err := ch.ExchangeDeclare(ExchangeMedia, "topic", true, false, false, false, nil); err != nil {
		_ = ch.Close()
		_ = conn.Close()
		return nil, err
	}

	bindings := []struct {
		queue      string
		routingKey string
	}{
		{QueueIngest, RoutingIngest},
		{QueueTrackFinder, RoutingTrackFinder},
		{QueueClipRender, RoutingClipRender},
		{QueueAudit, RoutingAudit},
	}

	for _, b := range bindings {
		if _, err := ch.QueueDeclare(b.queue, true, false, false, false, nil); err != nil {
			return nil, err
		}
		if err := ch.QueueBind(b.queue, b.routingKey, ExchangeMedia, false, nil); err != nil {
			return nil, err
		}
	}

	log.Println("RabbitMQ connected and queues declared")
	return &RabbitMQ{Conn: conn, Channel: ch}, nil
}

func (r *RabbitMQ) Close() {
	if r == nil {
		return
	}
	if r.Channel != nil {
		_ = r.Channel.Close()
	}
	if r.Conn != nil {
		_ = r.Conn.Close()
	}
}
