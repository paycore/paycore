// Package idempotency makes externally retried operations safe to repeat.
//
// Idempotency is mandatory for payment creation, subscription creation,
// webhook processing, renewals, refunds, provider callbacks and message
// consumers (DOCUMENTATION section 12). A repeated request with the same key
// returns the original result instead of creating a second payment.
package idempotency

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"time"
)

// Scope namespaces keys per operation, so the same client-generated key used
// for two different operations cannot collide.
type Scope string

const (
	// ScopePaymentCreate is used by the HTTP middleware to replay the original
	// response for a repeated request.
	ScopePaymentCreate Scope = "payment.create"
	// ScopePaymentCollect is used by the payment service itself to collapse a
	// retried collection onto one payment. It is a separate scope because the
	// two layers key on different things: the middleware fingerprints the HTTP
	// request body, while the service keys on the business operation, and an
	// internal caller such as a renewal job never passes through the middleware
	// at all.
	ScopePaymentCollect Scope = "payment.collect"
	// ScopeSubscriptionCreate is used by the HTTP middleware to replay the
	// original response for a repeated request.
	ScopeSubscriptionCreate Scope = "subscription.create"
	// ScopeSubscriptionProvision is used by the subscription service to
	// collapse a retried creation onto one subscription, for the same
	// reason as ScopePaymentCollect.
	ScopeSubscriptionProvision Scope = "subscription.provision"
	ScopeCustomerCreate        Scope = "customer.create"
	ScopeRefundCreate          Scope = "refund.create"
	ScopeWebhook               Scope = "webhook.process"
	ScopeRenewal               Scope = "subscription.renewal"
)

var (
	// ErrKeyReused means the key was seen before with a different request
	// body. Returning the original response would be wrong, so the caller is
	// told to use a fresh key.
	ErrKeyReused = errors.New("idempotency: key reused with a different request")

	// ErrInProgress means an identical request is still running. The client
	// should retry shortly rather than starting a second attempt.
	ErrInProgress = errors.New("idempotency: an identical request is in progress")
)

// State is the lifecycle of a stored key.
type State string

const (
	StateInProgress State = "IN_PROGRESS"
	StateCompleted  State = "COMPLETED"
)

// Record is a stored idempotent request and its response.
type Record struct {
	Key   string
	Scope Scope
	// RequestHash detects a key reused for a different request body.
	RequestHash    string
	State          State
	ResponseStatus int
	ResponseBody   []byte
	CreatedAt      time.Time
	CompletedAt    *time.Time
	ExpiresAt      time.Time
}

// Store persists idempotency records. The (scope, key) pair is unique.
type Store interface {
	// Begin reserves (scope, key) for a new request. It returns the existing
	// record when the key has been seen before.
	Begin(ctx context.Context, scope Scope, key, requestHash string, ttl time.Duration) (existing *Record, err error)

	// Complete stores the response for a reserved key.
	Complete(ctx context.Context, scope Scope, key string, status int, body []byte) error

	// Release removes a reservation whose operation failed, so the client may
	// retry with the same key.
	Release(ctx context.Context, scope Scope, key string) error

	// Get returns a stored record, or nil when the key is unknown.
	Get(ctx context.Context, scope Scope, key string) (*Record, error)

	// DeleteExpired removes records past their expiry. Called by a job.
	DeleteExpired(ctx context.Context, before time.Time) (int64, error)
}

// HashRequest returns the fingerprint stored alongside a key.
func HashRequest(body []byte) string {
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:])
}

// DefaultTTL is how long a key is honoured. Long enough to cover a client's
// entire retry schedule, short enough to bound the table.
const DefaultTTL = 24 * time.Hour
