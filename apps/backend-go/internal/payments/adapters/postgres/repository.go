// Package postgres is the PostgreSQL adapter for the payment repository.
package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/paycore/paycore/apps/backend-go/internal/infrastructure/postgres"
	"github.com/paycore/paycore/apps/backend-go/internal/payments/domain"
	"github.com/paycore/paycore/apps/backend-go/internal/payments/ports"
	"github.com/paycore/paycore/apps/backend-go/internal/payments/services"
	"github.com/paycore/paycore/apps/backend-go/internal/shared/apperr"
	"github.com/paycore/paycore/apps/backend-go/internal/shared/money"
)

// Repository stores payments and attempts in PostgreSQL.
type Repository struct {
	tx *postgres.TxManager
}

// NewRepository returns the PostgreSQL payment repository.
func NewRepository(tx *postgres.TxManager) *Repository { return &Repository{tx: tx} }

var _ ports.Repository = (*Repository)(nil)

const paymentColumns = `
	id, customer_id, COALESCE(subscription_id, ''), amount_minor, currency,
	status, payment_type, provider, COALESCE(provider_reference, ''),
	COALESCE(description, ''), COALESCE(failure_code, ''), COALESCE(failure_message, ''),
	attempt_count, next_retry_at, COALESCE(metadata, '{}'::jsonb),
	created_at, updated_at, completed_at, failed_at`

const attemptColumns = `
	id, payment_id, attempt_number, provider, COALESCE(provider_reference, ''),
	status, COALESCE(failure_code, ''), COALESCE(failure_message, ''),
	requested_at, completed_at`

// Create inserts a payment.
func (r *Repository) Create(ctx context.Context, p *domain.Payment) error {
	const query = `
		INSERT INTO payments (
			id, customer_id, subscription_id, amount_minor, currency, status,
			payment_type, provider, provider_reference, description,
			failure_code, failure_message, attempt_count, next_retry_at,
			metadata, created_at, updated_at, completed_at, failed_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19)`

	metadata, err := json.Marshal(p.Metadata)
	if err != nil {
		return fmt.Errorf("payments: marshal metadata: %w", err)
	}

	_, err = r.tx.Querier(ctx).Exec(ctx, query,
		p.ID, p.CustomerID, nullable(p.SubscriptionID), p.Amount.Amount, p.Amount.Currency,
		string(p.Status), string(p.Type), p.Provider, nullable(p.ProviderReference),
		nullable(p.Description), nullable(p.FailureCode), nullable(p.FailureMessage),
		p.AttemptCount, p.NextRetryAt, metadata, p.CreatedAt, p.UpdatedAt,
		p.CompletedAt, p.FailedAt,
	)
	if err != nil {
		if postgres.IsUniqueViolation(err) {
			return apperr.Conflict("payment_duplicate", "A payment with that provider reference already exists.")
		}
		return fmt.Errorf("payments: create: %w", err)
	}
	return nil
}

// GetByID returns a payment by its identifier.
func (r *Repository) GetByID(ctx context.Context, id string) (*domain.Payment, error) {
	query := `SELECT ` + paymentColumns + ` FROM payments WHERE id = $1`
	return r.queryOnePayment(ctx, query, id)
}

// GetForUpdate reads a payment and locks the row for the rest of the
// transaction, so a webhook and reconciliation cannot both apply an outcome.
func (r *Repository) GetForUpdate(ctx context.Context, id string) (*domain.Payment, error) {
	if !postgres.InTransaction(ctx) {
		return nil, fmt.Errorf("payments: GetForUpdate must be called inside a transaction")
	}
	query := `SELECT ` + paymentColumns + ` FROM payments WHERE id = $1 FOR UPDATE`
	return r.queryOnePayment(ctx, query, id)
}

// GetByProviderReference finds a payment from what the provider told us.
func (r *Repository) GetByProviderReference(ctx context.Context, provider, reference string) (*domain.Payment, error) {
	query := `SELECT ` + paymentColumns + ` FROM payments
		WHERE provider_reference = $1 AND ($2 = '' OR provider = $2)`
	return r.queryOnePayment(ctx, query, reference, provider)
}

// Update writes the mutable fields of a payment.
func (r *Repository) Update(ctx context.Context, p *domain.Payment) error {
	const query = `
		UPDATE payments
		SET status = $2, provider_reference = COALESCE(NULLIF($3, ''), provider_reference),
		    failure_code = $4, failure_message = $5, attempt_count = $6,
		    next_retry_at = $7, metadata = $8, updated_at = $9,
		    completed_at = $10, failed_at = $11
		WHERE id = $1`

	metadata, err := json.Marshal(p.Metadata)
	if err != nil {
		return fmt.Errorf("payments: marshal metadata: %w", err)
	}

	tag, err := r.tx.Querier(ctx).Exec(ctx, query,
		p.ID, string(p.Status), p.ProviderReference, nullable(p.FailureCode),
		nullable(p.FailureMessage), p.AttemptCount, p.NextRetryAt, metadata,
		p.UpdatedAt, p.CompletedAt, p.FailedAt,
	)
	if err != nil {
		return fmt.Errorf("payments: update: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return apperr.NotFound("payment_not_found", "Payment not found.")
	}
	return nil
}

// ListByCustomer returns a customer's payments, newest first.
func (r *Repository) ListByCustomer(ctx context.Context, customerID string, limit, offset int) ([]*domain.Payment, error) {
	query := `SELECT ` + paymentColumns + ` FROM payments WHERE customer_id = $1
		ORDER BY created_at DESC LIMIT $2 OFFSET $3`
	return r.queryManyPayments(ctx, query, customerID, limit, offset)
}

// ListBySubscription returns a subscription's payments, newest first.
func (r *Repository) ListBySubscription(ctx context.Context, subscriptionID string, limit, offset int) ([]*domain.Payment, error) {
	query := `SELECT ` + paymentColumns + ` FROM payments WHERE subscription_id = $1
		ORDER BY created_at DESC LIMIT $2 OFFSET $3`
	return r.queryManyPayments(ctx, query, subscriptionID, limit, offset)
}

// StuckInFlight returns payments the provider has not resolved.
func (r *Repository) StuckInFlight(ctx context.Context, olderThan time.Time, limit int) ([]*domain.Payment, error) {
	query := `SELECT ` + paymentColumns + ` FROM payments
		WHERE status IN ('PENDING', 'PROCESSING') AND updated_at < $1
		ORDER BY updated_at
		LIMIT $2`
	return r.queryManyPayments(ctx, query, olderThan, limit)
}

// DueForRetry returns failed payments whose retry time has arrived.
func (r *Repository) DueForRetry(ctx context.Context, before time.Time, limit int) ([]*domain.Payment, error) {
	query := `SELECT ` + paymentColumns + ` FROM payments
		WHERE status = 'FAILED' AND next_retry_at IS NOT NULL AND next_retry_at <= $1
		ORDER BY next_retry_at
		LIMIT $2`
	return r.queryManyPayments(ctx, query, before, limit)
}

// AppendAttempt records a new attempt.
func (r *Repository) AppendAttempt(ctx context.Context, a *domain.Attempt) error {
	const query = `
		INSERT INTO payment_attempts (
			id, payment_id, attempt_number, provider, provider_reference,
			status, failure_code, failure_message, requested_at, completed_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`

	_, err := r.tx.Querier(ctx).Exec(ctx, query,
		a.ID, a.PaymentID, a.AttemptNumber, a.Provider, nullable(a.ProviderReference),
		string(a.Status), nullable(a.FailureCode), nullable(a.FailureMessage),
		a.RequestedAt, a.CompletedAt,
	)
	if err != nil {
		if postgres.IsUniqueViolation(err) {
			return apperr.Conflict("payment_attempt_duplicate",
				"That attempt number already exists for this payment.")
		}
		return fmt.Errorf("payments: append attempt: %w", err)
	}
	return nil
}

// UpdateAttempt closes out an attempt.
func (r *Repository) UpdateAttempt(ctx context.Context, a *domain.Attempt) error {
	const query = `
		UPDATE payment_attempts
		SET provider_reference = COALESCE(NULLIF($2, ''), provider_reference),
		    status = $3, failure_code = $4, failure_message = $5, completed_at = $6
		WHERE id = $1`

	tag, err := r.tx.Querier(ctx).Exec(ctx, query,
		a.ID, a.ProviderReference, string(a.Status), nullable(a.FailureCode),
		nullable(a.FailureMessage), a.CompletedAt,
	)
	if err != nil {
		return fmt.Errorf("payments: update attempt: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return apperr.NotFound("payment_attempt_not_found", "Payment attempt not found.")
	}
	return nil
}

// ListAttempts returns every attempt made on a payment, oldest first.
func (r *Repository) ListAttempts(ctx context.Context, paymentID string) ([]*domain.Attempt, error) {
	query := `SELECT ` + attemptColumns + ` FROM payment_attempts
		WHERE payment_id = $1 ORDER BY attempt_number`

	rows, err := r.tx.Querier(ctx).Query(ctx, query, paymentID)
	if err != nil {
		return nil, fmt.Errorf("payments: list attempts: %w", err)
	}
	defer rows.Close()

	var out []*domain.Attempt
	for rows.Next() {
		a, err := scanAttempt(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("payments: iterate attempts: %w", err)
	}
	return out, nil
}

// LatestAttempt returns the most recent attempt on a payment.
func (r *Repository) LatestAttempt(ctx context.Context, paymentID string) (*domain.Attempt, error) {
	query := `SELECT ` + attemptColumns + ` FROM payment_attempts
		WHERE payment_id = $1 ORDER BY attempt_number DESC LIMIT 1`

	rows, err := r.tx.Querier(ctx).Query(ctx, query, paymentID)
	if err != nil {
		return nil, fmt.Errorf("payments: latest attempt: %w", err)
	}
	defer rows.Close()

	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return nil, fmt.Errorf("payments: latest attempt: %w", err)
		}
		return nil, services.ErrNoAttempt()
	}
	return scanAttempt(rows)
}

func (r *Repository) queryOnePayment(ctx context.Context, query string, args ...any) (*domain.Payment, error) {
	rows, err := r.tx.Querier(ctx).Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("payments: query: %w", err)
	}
	defer rows.Close()

	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return nil, fmt.Errorf("payments: query: %w", err)
		}
		return nil, apperr.NotFound("payment_not_found", "Payment not found.")
	}
	return scanPayment(rows)
}

func (r *Repository) queryManyPayments(ctx context.Context, query string, args ...any) ([]*domain.Payment, error) {
	rows, err := r.tx.Querier(ctx).Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("payments: query: %w", err)
	}
	defer rows.Close()

	var out []*domain.Payment
	for rows.Next() {
		p, err := scanPayment(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("payments: iterate: %w", err)
	}
	return out, nil
}

type scanner interface {
	Scan(dest ...any) error
}

func scanPayment(row scanner) (*domain.Payment, error) {
	var p domain.Payment
	var status, paymentType, currency string
	var amountMinor int64
	var metadata []byte

	if err := row.Scan(
		&p.ID, &p.CustomerID, &p.SubscriptionID, &amountMinor, &currency,
		&status, &paymentType, &p.Provider, &p.ProviderReference,
		&p.Description, &p.FailureCode, &p.FailureMessage,
		&p.AttemptCount, &p.NextRetryAt, &metadata,
		&p.CreatedAt, &p.UpdatedAt, &p.CompletedAt, &p.FailedAt,
	); err != nil {
		return nil, fmt.Errorf("payments: scan: %w", err)
	}

	p.Amount = money.Money{Amount: amountMinor, Currency: currency}
	p.Status = domain.Status(status)
	p.Type = domain.Type(paymentType)
	if len(metadata) > 0 {
		if err := json.Unmarshal(metadata, &p.Metadata); err != nil {
			return nil, fmt.Errorf("payments: unmarshal metadata: %w", err)
		}
	}
	return &p, nil
}

func scanAttempt(row scanner) (*domain.Attempt, error) {
	var a domain.Attempt
	var status string

	if err := row.Scan(
		&a.ID, &a.PaymentID, &a.AttemptNumber, &a.Provider, &a.ProviderReference,
		&status, &a.FailureCode, &a.FailureMessage, &a.RequestedAt, &a.CompletedAt,
	); err != nil {
		return nil, fmt.Errorf("payments: scan attempt: %w", err)
	}

	a.Status = domain.Status(status)
	return &a, nil
}

func nullable(s string) any {
	if s == "" {
		return nil
	}
	return s
}
