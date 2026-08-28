// Package rabbitmq publishes domain events to the broker.
//
// Nothing in the domain publishes directly: events are written to the
// transactional outbox and this publisher is driven by the outbox worker
// (DOCUMENTATION section 16).
package rabbitmq

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

// ErrClosed means the publisher has been shut down.
var ErrClosed = errors.New("rabbitmq: publisher is closed")

// Config describes the connection and the exchange events land on.
type Config struct {
	URL            string
	Exchange       string
	PublishTimeout time.Duration
	// ConnectionName appears in the RabbitMQ management UI.
	ConnectionName string
}

// Publisher owns one connection and one confirming channel.
//
// Publishes wait for a broker acknowledgement: an event is only marked
// published in the outbox once RabbitMQ has taken responsibility for it.
type Publisher struct {
	cfg    Config
	logger *slog.Logger

	mu      sync.Mutex
	conn    *amqp.Connection
	channel *amqp.Channel
	closed  bool
}

// Message is one event to publish.
type Message struct {
	// RoutingKey is the event type, e.g. "payment.succeeded".
	RoutingKey string
	Body       []byte
	// MessageID is the event id; consumers deduplicate on it.
	MessageID string
	// CorrelationID ties the event back to the operation that produced it.
	CorrelationID string
	ContentType   string
	Headers       map[string]any
	Timestamp     time.Time
}

// NewPublisher connects and declares the exchange.
func NewPublisher(ctx context.Context, cfg Config, logger *slog.Logger) (*Publisher, error) {
	p := &Publisher{cfg: cfg, logger: logger}
	if err := p.connect(ctx); err != nil {
		return nil, err
	}
	return p, nil
}

func (p *Publisher) connect(ctx context.Context) error {
	props := amqp.NewConnectionProperties()
	if p.cfg.ConnectionName != "" {
		props.SetClientConnectionName(p.cfg.ConnectionName)
	}

	conn, err := amqp.DialConfig(p.cfg.URL, amqp.Config{
		Heartbeat:  10 * time.Second,
		Properties: props,
	})
	if err != nil {
		return fmt.Errorf("rabbitmq: dial: %w", err)
	}

	channel, err := conn.Channel()
	if err != nil {
		_ = conn.Close()
		return fmt.Errorf("rabbitmq: open channel: %w", err)
	}

	// Durable topic exchange: events must survive a broker restart.
	if err := channel.ExchangeDeclare(
		p.cfg.Exchange, amqp.ExchangeTopic,
		true,  // durable
		false, // auto-delete
		false, // internal
		false, // no-wait
		nil,
	); err != nil {
		_ = channel.Close()
		_ = conn.Close()
		return fmt.Errorf("rabbitmq: declare exchange %q: %w", p.cfg.Exchange, err)
	}

	if err := channel.Confirm(false); err != nil {
		_ = channel.Close()
		_ = conn.Close()
		return fmt.Errorf("rabbitmq: enable publisher confirms: %w", err)
	}

	p.conn = conn
	p.channel = channel
	return nil
}

// Publish sends msg and waits for the broker to confirm it.
func (p *Publisher) Publish(ctx context.Context, msg Message) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.closed {
		return ErrClosed
	}
	if p.conn == nil || p.conn.IsClosed() {
		// The connection dropped since the last publish; the outbox will
		// retry this event, but reconnecting now avoids a stalled drain.
		if err := p.reconnect(ctx); err != nil {
			return err
		}
	}

	timeout := p.cfg.PublishTimeout
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	publishCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	contentType := msg.ContentType
	if contentType == "" {
		contentType = "application/json"
	}
	timestamp := msg.Timestamp
	if timestamp.IsZero() {
		timestamp = time.Now().UTC()
	}

	confirmation, err := p.channel.PublishWithDeferredConfirmWithContext(
		publishCtx,
		p.cfg.Exchange,
		msg.RoutingKey,
		true,  // mandatory: an unroutable event must not vanish silently
		false, // immediate
		amqp.Publishing{
			DeliveryMode:  amqp.Persistent,
			ContentType:   contentType,
			MessageId:     msg.MessageID,
			CorrelationId: msg.CorrelationID,
			Timestamp:     timestamp,
			Type:          msg.RoutingKey,
			Headers:       msg.Headers,
			Body:          msg.Body,
		},
	)
	if err != nil {
		return fmt.Errorf("rabbitmq: publish %s: %w", msg.RoutingKey, err)
	}

	acked, err := confirmation.WaitContext(publishCtx)
	if err != nil {
		return fmt.Errorf("rabbitmq: await confirm for %s: %w", msg.RoutingKey, err)
	}
	if !acked {
		return fmt.Errorf("rabbitmq: broker nacked %s (event %s)", msg.RoutingKey, msg.MessageID)
	}
	return nil
}

func (p *Publisher) reconnect(ctx context.Context) error {
	if p.channel != nil {
		_ = p.channel.Close()
	}
	if p.conn != nil {
		_ = p.conn.Close()
	}
	p.logger.WarnContext(ctx, "rabbitmq connection lost, reconnecting")
	return p.connect(ctx)
}

// Ping reports whether the broker connection is usable, for readiness checks.
func (p *Publisher) Ping(context.Context) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.closed {
		return ErrClosed
	}
	if p.conn == nil || p.conn.IsClosed() {
		return errors.New("rabbitmq: connection is closed")
	}
	return nil
}

// Close shuts the publisher down.
func (p *Publisher) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.closed {
		return nil
	}
	p.closed = true

	var errs []error
	if p.channel != nil {
		if err := p.channel.Close(); err != nil {
			errs = append(errs, err)
		}
	}
	if p.conn != nil {
		if err := p.conn.Close(); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}
