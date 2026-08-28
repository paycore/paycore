// Package postgres is the PostgreSQL adapter for the billing repositories.
package postgres

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/paycore/paycore/apps/backend-go/internal/billing/domain"
	"github.com/paycore/paycore/apps/backend-go/internal/billing/ports"
	"github.com/paycore/paycore/apps/backend-go/internal/infrastructure/postgres"
	"github.com/paycore/paycore/apps/backend-go/internal/shared/apperr"
	"github.com/paycore/paycore/apps/backend-go/internal/shared/money"
)

// PlanRepository stores plans in PostgreSQL.
type PlanRepository struct {
	tx *postgres.TxManager
}

// NewPlanRepository returns the PostgreSQL plan repository.
func NewPlanRepository(tx *postgres.TxManager) *PlanRepository { return &PlanRepository{tx: tx} }

var _ ports.PlanRepository = (*PlanRepository)(nil)

const planColumns = `
	id, name, COALESCE(description, ''), amount_minor, currency,
	billing_interval, billing_interval_count, trial_days, active,
	COALESCE(metadata, '{}'::jsonb), created_at, updated_at`

// Create inserts a plan.
func (r *PlanRepository) Create(ctx context.Context, p *domain.Plan) error {
	const query = `
		INSERT INTO plans (
			id, name, description, amount_minor, currency, billing_interval,
			billing_interval_count, trial_days, active, metadata, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`

	metadata, err := json.Marshal(p.Metadata)
	if err != nil {
		return fmt.Errorf("plans: marshal metadata: %w", err)
	}

	_, err = r.tx.Querier(ctx).Exec(ctx, query,
		p.ID, p.Name, nullable(p.Description), p.Price.Amount, p.Price.Currency,
		string(p.Interval), p.IntervalCount, p.TrialDays, p.Active,
		metadata, p.CreatedAt, p.UpdatedAt,
	)
	if err != nil {
		if postgres.IsUniqueViolation(err) {
			return apperr.Conflict("plan_already_exists", "A plan with that name already exists.")
		}
		return fmt.Errorf("plans: create: %w", err)
	}
	return nil
}

// GetByID returns a plan by its identifier.
func (r *PlanRepository) GetByID(ctx context.Context, id string) (*domain.Plan, error) {
	query := `SELECT ` + planColumns + ` FROM plans WHERE id = $1`

	rows, err := r.tx.Querier(ctx).Query(ctx, query, id)
	if err != nil {
		return nil, fmt.Errorf("plans: query: %w", err)
	}
	defer rows.Close()

	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return nil, fmt.Errorf("plans: query: %w", err)
		}
		return nil, apperr.NotFound("plan_not_found", "Plan not found.")
	}
	return scanPlan(rows)
}

// List returns a page of plans, newest first.
func (r *PlanRepository) List(ctx context.Context, activeOnly bool, limit, offset int) ([]*domain.Plan, error) {
	query := `SELECT ` + planColumns + ` FROM plans WHERE ($1::bool IS NOT TRUE OR active)
		ORDER BY created_at DESC LIMIT $2 OFFSET $3`

	rows, err := r.tx.Querier(ctx).Query(ctx, query, activeOnly, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("plans: list: %w", err)
	}
	defer rows.Close()

	var out []*domain.Plan
	for rows.Next() {
		p, err := scanPlan(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("plans: iterate: %w", err)
	}
	return out, nil
}

// Update writes the mutable fields of a plan.
func (r *PlanRepository) Update(ctx context.Context, p *domain.Plan) error {
	const query = `
		UPDATE plans
		SET name = $2, description = $3, trial_days = $4, active = $5,
		    metadata = $6, updated_at = $7
		WHERE id = $1`

	metadata, err := json.Marshal(p.Metadata)
	if err != nil {
		return fmt.Errorf("plans: marshal metadata: %w", err)
	}

	tag, err := r.tx.Querier(ctx).Exec(ctx, query,
		p.ID, p.Name, nullable(p.Description), p.TrialDays, p.Active, metadata, p.UpdatedAt)
	if err != nil {
		return fmt.Errorf("plans: update: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return apperr.NotFound("plan_not_found", "Plan not found.")
	}
	return nil
}

type scanner interface {
	Scan(dest ...any) error
}

func scanPlan(row scanner) (*domain.Plan, error) {
	var p domain.Plan
	var interval string
	var amountMinor int64
	var currency string
	var metadata []byte

	if err := row.Scan(
		&p.ID, &p.Name, &p.Description, &amountMinor, &currency,
		&interval, &p.IntervalCount, &p.TrialDays, &p.Active,
		&metadata, &p.CreatedAt, &p.UpdatedAt,
	); err != nil {
		return nil, fmt.Errorf("plans: scan: %w", err)
	}

	p.Price = money.Money{Amount: amountMinor, Currency: currency}
	p.Interval = domain.Interval(interval)
	if len(metadata) > 0 {
		if err := json.Unmarshal(metadata, &p.Metadata); err != nil {
			return nil, fmt.Errorf("plans: unmarshal metadata: %w", err)
		}
	}
	return &p, nil
}

func nullable(s string) any {
	if s == "" {
		return nil
	}
	return s
}
