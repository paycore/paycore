// Package ports declares the interfaces the payment services depend on.
package ports

import (
	"context"
	"time"

	"github.com/paycore/paycore/apps/backend-go/internal/events"
	"github.com/paycore/paycore/apps/backend-go/internal/payments/domain"
)

// Repository persists payments and their attempts.
type Repository interface {
	Create(ctx context.Context, payment *domain.Payment) error
	GetByID(ctx context.Context, id string) (*domain.Payment, error)
	// GetForUpdate locks the payment row for the rest of the transaction, so a
	// webhook and the reconciliation job cannot apply outcomes concurrently.
	GetForUpdate(ctx context.Context, id string) (*domain.Payment, error)
	// GetByProviderReference finds a payment from what the provider told us.
	GetByProviderReference(ctx context.Context, provider, reference string) (*domain.Payment, error)
	Update(ctx context.Context, payment *domain.Payment) error
	ListByCustomer(ctx context.Context, customerID string, limit, offset int) ([]*domain.Payment, error)
	ListBySubscription(ctx context.Context, subscriptionID string, limit, offset int) ([]*domain.Payment, error)

	// AppendAttempt records a new attempt; attempts are never updated in place
	// except to close them out.
	AppendAttempt(ctx context.Context, attempt *domain.Attempt) error
	UpdateAttempt(ctx context.Context, attempt *domain.Attempt) error
	ListAttempts(ctx context.Context, paymentID string) ([]*domain.Attempt, error)
	LatestAttempt(ctx context.Context, paymentID string) (*domain.Attempt, error)

	// StuckInFlight returns payments the provider has not resolved, for
	// reconciliation.
	StuckInFlight(ctx context.Context, olderThan time.Time, limit int) ([]*domain.Payment, error)
	// DueForRetry returns failed payments whose retry time has arrived.
	DueForRetry(ctx context.Context, before time.Time, limit int) ([]*domain.Payment, error)
}

// CustomerSnapshot is what the payment context needs to know about a customer.
type CustomerSnapshot struct {
	ID    string
	Phone string
	Email string
	Name  string
	// CanTransact is false for blocked or inactive customers.
	CanTransact bool
}

// CustomerReader reads customers from the customer context.
type CustomerReader interface {
	GetCustomer(ctx context.Context, customerID string) (CustomerSnapshot, error)
}

// SubscriptionNotifier tells the subscription context what a payment did.
//
// The payment context never changes a subscription itself: it reports the
// outcome and the subscription decides what it means (DOCUMENTATION section 7).
type SubscriptionNotifier interface {
	PaymentSucceeded(ctx context.Context, subscriptionID, paymentID, paymentType string) error
	PaymentFailed(ctx context.Context, subscriptionID, paymentID, failureCode string) error
}

// TxManager runs a unit of work atomically.
type TxManager interface {
	InTx(ctx context.Context, fn func(ctx context.Context) error) error
}

// EventRecorder appends a domain event to the transactional outbox.
type EventRecorder interface {
	Record(ctx context.Context, envelope events.Envelope) error
}
