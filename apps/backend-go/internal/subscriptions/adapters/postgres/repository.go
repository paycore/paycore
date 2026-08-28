// Package postgres is the PostgreSQL adapter for the subscription repository.
package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/paycore/paycore/apps/backend-go/internal/infrastructure/postgres"
	"github.com/paycore/paycore/apps/backend-go/internal/shared/apperr"
	"github.com/paycore/paycore/apps/backend-go/internal/subscriptions/domain"
	"github.com/paycore/paycore/apps/backend-go/internal/subscriptions/ports"
)

// Repository stores subscriptions in PostgreSQL.
type Repository struct {
	tx *postgres.TxManager
}

// NewRepository returns the PostgreSQL subscription repository.
func NewRepository(tx *postgres.TxManager) *Repository { return &Repository{tx: tx} }

var _ ports.Repository = (*Repository)(nil)

const columns = `
	id, customer_id, plan_id, status, started_at, current_period_start,
	current_period_end, next_billing_at, trial_end_at, cancel_at_period_end,
	canceled_at, grace_ends_at, COALESCE(metadata, '{}'::jsonb), created_at, updated_at`

// Create inserts a subscription.
func (r *Repository) Create(ctx context.Context, s *domain.Subscription) error {
	const query = `
		INSERT INTO subscriptions (
			id, customer_id, plan_id, status, started_at, current_period_start,
			current_period_end, next_billing_at, trial_end_at, cancel_at_period_end,
			canceled_at, grace_ends_at, metadata, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)`

	metadata, err := json.Marshal(s.Metadata)
	if err != nil {
		return fmt.Errorf("subscriptions: marshal metadata: %w", err)
	}

	_, err = r.tx.Querier(ctx).Exec(ctx, query,
		s.ID, s.CustomerID, s.PlanID, string(s.Status), s.StartedAt,
		s.CurrentPeriodStart, s.CurrentPeriodEnd, s.NextBillingAt, s.TrialEndAt,
		s.CancelAtPeriodEnd, s.CanceledAt, s.GraceEndsAt, metadata,
		s.CreatedAt, s.UpdatedAt,
	)
	if err != nil {
		if postgres.IsForeignKeyViolation(err) {
			return apperr.Invalid("subscription_reference_invalid",
				"The customer or plan referenced by this subscription does not exist.")
		}
		return fmt.Errorf("subscriptions: create: %w", err)
	}
	return nil
}

// GetByID returns a subscription by its identifier.
func (r *Repository) GetByID(ctx context.Context, id string) (*domain.Subscription, error) {
	query := `SELECT ` + columns + ` FROM subscriptions WHERE id = $1`
	return r.queryOne(ctx, query, id)
}

// GetForUpdate reads a subscription and locks the row for the rest of the
// transaction, so a webhook and a renewal worker cannot both act on the same
// state (DOCUMENTATION section 14).
func (r *Repository) GetForUpdate(ctx context.Context, id string) (*domain.Subscription, error) {
	if !postgres.InTransaction(ctx) {
		return nil, fmt.Errorf("subscriptions: GetForUpdate must be called inside a transaction")
	}
	query := `SELECT ` + columns + ` FROM subscriptions WHERE id = $1 FOR UPDATE`
	return r.queryOne(ctx, query, id)
}

// ListByCustomer returns a customer's subscriptions, newest first.
func (r *Repository) ListByCustomer(ctx context.Context, customerID string, limit, offset int) ([]*domain.Subscription, error) {
	query := `SELECT ` + columns + ` FROM subscriptions WHERE customer_id = $1
		ORDER BY created_at DESC LIMIT $2 OFFSET $3`
	return r.queryMany(ctx, query, customerID, limit, offset)
}

// Update writes the mutable fields of a subscription.
func (r *Repository) Update(ctx context.Context, s *domain.Subscription) error {
	const query = `
		UPDATE subscriptions
		SET plan_id = $2, status = $3, started_at = $4, current_period_start = $5,
		    current_period_end = $6, next_billing_at = $7, trial_end_at = $8,
		    cancel_at_period_end = $9, canceled_at = $10, grace_ends_at = $11,
		    metadata = $12, updated_at = $13
		WHERE id = $1`

	metadata, err := json.Marshal(s.Metadata)
	if err != nil {
		return fmt.Errorf("subscriptions: marshal metadata: %w", err)
	}

	tag, err := r.tx.Querier(ctx).Exec(ctx, query,
		s.ID, s.PlanID, string(s.Status), s.StartedAt, s.CurrentPeriodStart,
		s.CurrentPeriodEnd, s.NextBillingAt, s.TrialEndAt, s.CancelAtPeriodEnd,
		s.CanceledAt, s.GraceEndsAt, metadata, s.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("subscriptions: update: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return apperr.NotFound("subscription_not_found", "Subscription not found.")
	}
	return nil
}

// DueForRenewal returns subscriptions whose next_billing_at has passed.
//
// Terminal states and subscriptions scheduled to cancel are excluded here as
// well as in the domain, so a bug in one does not produce a charge.
func (r *Repository) DueForRenewal(ctx context.Context, before time.Time, limit int) ([]*domain.Subscription, error) {
	query := `SELECT ` + columns + ` FROM subscriptions
		WHERE next_billing_at IS NOT NULL
		  AND next_billing_at <= $1
		  AND cancel_at_period_end IS NOT TRUE
		  AND status IN ('ACTIVE', 'TRIALING', 'PAST_DUE')
		ORDER BY next_billing_at
		LIMIT $2`
	return r.queryMany(ctx, query, before, limit)
}

// GraceExpired returns PAST_DUE subscriptions whose grace period ended.
func (r *Repository) GraceExpired(ctx context.Context, before time.Time, limit int) ([]*domain.Subscription, error) {
	query := `SELECT ` + columns + ` FROM subscriptions
		WHERE status = 'PAST_DUE' AND grace_ends_at IS NOT NULL AND grace_ends_at <= $1
		ORDER BY grace_ends_at
		LIMIT $2`
	return r.queryMany(ctx, query, before, limit)
}

// AppendEvent records a state change.
//
// The audit trail is append-only: rows are never updated or deleted
// (DOCUMENTATION section 25).
func (r *Repository) AppendEvent(ctx context.Context, subscriptionID string, t domain.Transition) error {
	const query = `
		INSERT INTO subscription_events (
			subscription_id, event_type, previous_status, new_status, metadata, created_at
		) VALUES ($1, $2, $3, $4, $5, $6)`

	metadata, err := json.Marshal(t.Metadata)
	if err != nil {
		return fmt.Errorf("subscriptions: marshal event metadata: %w", err)
	}

	_, err = r.tx.Querier(ctx).Exec(ctx, query,
		subscriptionID, t.Reason, nullable(string(t.From)), string(t.To), metadata, t.At)
	if err != nil {
		return fmt.Errorf("subscriptions: append event: %w", err)
	}
	return nil
}

func (r *Repository) queryOne(ctx context.Context, query string, args ...any) (*domain.Subscription, error) {
	rows, err := r.tx.Querier(ctx).Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("subscriptions: query: %w", err)
	}
	defer rows.Close()

	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return nil, fmt.Errorf("subscriptions: query: %w", err)
		}
		return nil, apperr.NotFound("subscription_not_found", "Subscription not found.")
	}
	return scan(rows)
}

func (r *Repository) queryMany(ctx context.Context, query string, args ...any) ([]*domain.Subscription, error) {
	rows, err := r.tx.Querier(ctx).Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("subscriptions: query: %w", err)
	}
	defer rows.Close()

	var out []*domain.Subscription
	for rows.Next() {
		s, err := scan(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("subscriptions: iterate: %w", err)
	}
	return out, nil
}

type scanner interface {
	Scan(dest ...any) error
}

func scan(row scanner) (*domain.Subscription, error) {
	var s domain.Subscription
	var status string
	var metadata []byte

	if err := row.Scan(
		&s.ID, &s.CustomerID, &s.PlanID, &status, &s.StartedAt,
		&s.CurrentPeriodStart, &s.CurrentPeriodEnd, &s.NextBillingAt, &s.TrialEndAt,
		&s.CancelAtPeriodEnd, &s.CanceledAt, &s.GraceEndsAt, &metadata,
		&s.CreatedAt, &s.UpdatedAt,
	); err != nil {
		return nil, fmt.Errorf("subscriptions: scan: %w", err)
	}

	s.Status = domain.Status(status)
	if len(metadata) > 0 {
		if err := json.Unmarshal(metadata, &s.Metadata); err != nil {
			return nil, fmt.Errorf("subscriptions: unmarshal metadata: %w", err)
		}
	}
	return &s, nil
}

func nullable(s string) any {
	if s == "" {
		return nil
	}
	return s
}
