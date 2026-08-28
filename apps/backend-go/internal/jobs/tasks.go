// Package jobs defines the background work the platform runs and the worker
// that executes it.
//
// Jobs are Redis-backed (asynq) rather than in-process timers, so they survive
// deployments, crashes and restarts, and can run on several replicas
// (DOCUMENTATION section 17).
package jobs

import (
	"encoding/json"
	"fmt"

	"github.com/hibiken/asynq"
)

// Task type names. These strings appear in Redis and in dashboards, so they
// are part of the operational contract.
const (
	TypeScanRenewals       = "subscription:scan_renewals"
	TypeRenewSubscription  = "subscription:renew"
	TypeExpireGracePeriods = "subscription:expire_grace"
	TypeRetryPayments      = "payment:scan_retries"
	TypeRetryPayment       = "payment:retry"
	TypeReconcilePayments  = "payment:reconcile"
	TypeCleanIdempotency   = "maintenance:clean_idempotency"
)

// Queue names, in the order the worker drains them.
const (
	QueueCritical = "critical"
	QueueDefault  = "default"
	QueueLow      = "low"
)

// RenewSubscriptionPayload identifies the subscription to renew.
type RenewSubscriptionPayload struct {
	SubscriptionID string `json:"subscription_id"`
}

// RetryPaymentPayload identifies the payment to retry.
type RetryPaymentPayload struct {
	PaymentID string `json:"payment_id"`
}

// ExpireGracePayload identifies the subscription whose grace period ended.
type ExpireGracePayload struct {
	SubscriptionID string `json:"subscription_id"`
}

// NewRenewSubscriptionTask builds a renewal task.
//
// The task id is derived from the subscription, so asynq itself refuses to
// enqueue a second renewal for one already queued. This is a convenience on
// top of the real guarantee, which is the derived idempotency key on the
// payment.
func NewRenewSubscriptionTask(subscriptionID string) (*asynq.Task, []asynq.Option, error) {
	payload, err := json.Marshal(RenewSubscriptionPayload{SubscriptionID: subscriptionID})
	if err != nil {
		return nil, nil, fmt.Errorf("jobs: marshal renewal payload: %w", err)
	}
	return asynq.NewTask(TypeRenewSubscription, payload), []asynq.Option{
		asynq.Queue(QueueCritical),
		asynq.TaskID("renew:" + subscriptionID),
		asynq.MaxRetry(5),
	}, nil
}

// NewRetryPaymentTask builds a payment retry task.
func NewRetryPaymentTask(paymentID string) (*asynq.Task, []asynq.Option, error) {
	payload, err := json.Marshal(RetryPaymentPayload{PaymentID: paymentID})
	if err != nil {
		return nil, nil, fmt.Errorf("jobs: marshal retry payload: %w", err)
	}
	return asynq.NewTask(TypeRetryPayment, payload), []asynq.Option{
		asynq.Queue(QueueDefault),
		asynq.TaskID("retry:" + paymentID),
		asynq.MaxRetry(3),
	}, nil
}

// NewExpireGraceTask builds a grace-period expiry task.
func NewExpireGraceTask(subscriptionID string) (*asynq.Task, []asynq.Option, error) {
	payload, err := json.Marshal(ExpireGracePayload{SubscriptionID: subscriptionID})
	if err != nil {
		return nil, nil, fmt.Errorf("jobs: marshal expiry payload: %w", err)
	}
	return asynq.NewTask(TypeExpireGracePeriods, payload), []asynq.Option{
		asynq.Queue(QueueDefault),
		asynq.TaskID("expire:" + subscriptionID),
		asynq.MaxRetry(3),
	}, nil
}
