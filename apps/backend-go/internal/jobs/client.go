package jobs

import (
	"context"
	"errors"
	"fmt"

	"github.com/hibiken/asynq"
)

// Client enqueues background work.
type Client struct {
	client *asynq.Client
}

// NewClient builds an enqueuing client from a Redis URL.
func NewClient(redisURL string) (*Client, error) {
	opt, err := asynq.ParseRedisURI(redisURL)
	if err != nil {
		return nil, fmt.Errorf("jobs: parse REDIS_URL: %w", err)
	}
	return &Client{client: asynq.NewClient(opt)}, nil
}

// EnqueueRenewal queues a subscription renewal.
//
// A duplicate task id is not an error: it means the renewal is already
// queued, which is exactly the outcome we want.
func (c *Client) EnqueueRenewal(ctx context.Context, subscriptionID string) error {
	task, opts, err := NewRenewSubscriptionTask(subscriptionID)
	if err != nil {
		return err
	}
	return c.enqueue(ctx, task, opts)
}

// EnqueuePaymentRetry queues a payment retry.
func (c *Client) EnqueuePaymentRetry(ctx context.Context, paymentID string) error {
	task, opts, err := NewRetryPaymentTask(paymentID)
	if err != nil {
		return err
	}
	return c.enqueue(ctx, task, opts)
}

// EnqueueGraceExpiry queues a grace-period expiry.
func (c *Client) EnqueueGraceExpiry(ctx context.Context, subscriptionID string) error {
	task, opts, err := NewExpireGraceTask(subscriptionID)
	if err != nil {
		return err
	}
	return c.enqueue(ctx, task, opts)
}

func (c *Client) enqueue(ctx context.Context, task *asynq.Task, opts []asynq.Option) error {
	if _, err := c.client.EnqueueContext(ctx, task, opts...); err != nil {
		if isDuplicate(err) {
			return nil
		}
		return fmt.Errorf("jobs: enqueue %s: %w", task.Type(), err)
	}
	return nil
}

// Close releases the client.
func (c *Client) Close() error { return c.client.Close() }

// isDuplicate reports whether the task was already queued, which is a
// successful outcome for idempotent work.
func isDuplicate(err error) bool {
	return errors.Is(err, asynq.ErrTaskIDConflict) || errors.Is(err, asynq.ErrDuplicateTask)
}
