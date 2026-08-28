// Package ports declares the interfaces the customer services depend on.
// Adapters implement them; the domain never imports an adapter.
package ports

import (
	"context"

	"github.com/paycore/paycore/apps/backend-go/internal/customers/domain"
	"github.com/paycore/paycore/apps/backend-go/internal/events"
)

// Repository persists customers.
type Repository interface {
	Create(ctx context.Context, customer *domain.Customer) error
	GetByID(ctx context.Context, id string) (*domain.Customer, error)
	GetByExternalUserID(ctx context.Context, externalUserID string) (*domain.Customer, error)
	Update(ctx context.Context, customer *domain.Customer) error
	List(ctx context.Context, limit, offset int) ([]*domain.Customer, error)
}

// TxManager runs a unit of work atomically. Repositories called inside fn join
// the same transaction.
type TxManager interface {
	InTx(ctx context.Context, fn func(ctx context.Context) error) error
}

// EventRecorder appends a domain event to the transactional outbox.
type EventRecorder interface {
	Record(ctx context.Context, envelope events.Envelope) error
}
