// Package ports declares the interfaces the subscription services depend on.
//
// The cross-context types here (PlanSnapshot, PaymentRequest) are deliberately
// local: the subscription domain must not import the billing or payment
// domains, so the wiring in cmd/ adapts those contexts onto these interfaces.
package ports

import (
	"context"
	"time"

	"github.com/paycore/paycore/apps/backend-go/internal/events"
	"github.com/paycore/paycore/apps/backend-go/internal/subscriptions/domain"
)

// Repository persists subscriptions and their audit trail.
type Repository interface {
	Create(ctx context.Context, subscription *domain.Subscription) error
	GetByID(ctx context.Context, id string) (*domain.Subscription, error)
	// GetForUpdate reads a subscription and locks the row for the rest of the
	// transaction, so two workers cannot act on the same state.
	GetForUpdate(ctx context.Context, id string) (*domain.Subscription, error)
	ListByCustomer(ctx context.Context, customerID string, limit, offset int) ([]*domain.Subscription, error)
	Update(ctx context.Context, subscription *domain.Subscription) error
	// DueForRenewal returns subscriptions whose next_billing_at has passed.
	DueForRenewal(ctx context.Context, before time.Time, limit int) ([]*domain.Subscription, error)
	// GraceExpired returns PAST_DUE subscriptions whose grace period ended.
	GraceExpired(ctx context.Context, before time.Time, limit int) ([]*domain.Subscription, error)
	// AppendEvent records a state change for auditing.
	AppendEvent(ctx context.Context, subscriptionID string, transition domain.Transition) error
}

// PlanSnapshot is what the subscription context needs to know about a plan.
type PlanSnapshot struct {
	ID            string
	AmountMinor   int64
	Currency      string
	Interval      string
	IntervalCount int
	TrialDays     int
	Active        bool
	// Recurring is false for a one-time package, which is charged once and
	// never renews.
	Recurring bool
}

// PeriodEnd returns the end of a period starting at from.
type PeriodEndFunc func(from time.Time) time.Time

// PlanReader reads plans from the billing context.
type PlanReader interface {
	GetPlan(ctx context.Context, planID string) (PlanSnapshot, error)
	// PeriodEnd applies the plan's interval arithmetic.
	PeriodEnd(ctx context.Context, planID string, from time.Time) (time.Time, error)
}

// PaymentRequest asks the payment context to collect money.
type PaymentRequest struct {
	CustomerID     string
	SubscriptionID string
	AmountMinor    int64
	Currency       string
	// PaymentType is INITIAL_SUBSCRIPTION or RENEWAL.
	PaymentType string
	// IdempotencyKey makes a retried renewal safe: the same key must never
	// produce a second charge.
	IdempotencyKey string
	Description    string
}

// PaymentResult is what the payment context reports back.
type PaymentResult struct {
	PaymentID string
	Status    string
}

// PaymentInitiator creates payments on behalf of a subscription.
type PaymentInitiator interface {
	CreatePayment(ctx context.Context, req PaymentRequest) (PaymentResult, error)
}

// CustomerReader reads customers from the customer context.
type CustomerReader interface {
	// CanTransact reports whether the customer may be charged.
	CanTransact(ctx context.Context, customerID string) (bool, error)
}

// TxManager runs a unit of work atomically.
type TxManager interface {
	InTx(ctx context.Context, fn func(ctx context.Context) error) error
}

// EventRecorder appends a domain event to the transactional outbox.
type EventRecorder interface {
	Record(ctx context.Context, envelope events.Envelope) error
}
