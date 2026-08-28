// Package ports declares the interfaces the billing services depend on.
package ports

import (
	"context"

	"github.com/paycore/paycore/apps/backend-go/internal/billing/domain"
)

// PlanRepository persists plans.
type PlanRepository interface {
	Create(ctx context.Context, plan *domain.Plan) error
	GetByID(ctx context.Context, id string) (*domain.Plan, error)
	List(ctx context.Context, activeOnly bool, limit, offset int) ([]*domain.Plan, error)
	Update(ctx context.Context, plan *domain.Plan) error
}

// TxManager runs a unit of work atomically.
type TxManager interface {
	InTx(ctx context.Context, fn func(ctx context.Context) error) error
}
