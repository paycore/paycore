// Package postgres is the PostgreSQL adapter for the customer repository.
package postgres

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/paycore/paycore/apps/backend-go/internal/customers/domain"
	"github.com/paycore/paycore/apps/backend-go/internal/customers/ports"
	"github.com/paycore/paycore/apps/backend-go/internal/infrastructure/postgres"
	"github.com/paycore/paycore/apps/backend-go/internal/shared/apperr"
)

// Repository stores customers in PostgreSQL.
type Repository struct {
	tx *postgres.TxManager
}

// NewRepository returns the PostgreSQL customer repository.
func NewRepository(tx *postgres.TxManager) *Repository { return &Repository{tx: tx} }

var _ ports.Repository = (*Repository)(nil)

const customerColumns = `
	id, external_user_id, COALESCE(email, ''), COALESCE(phone, ''),
	COALESCE(country, ''), COALESCE(currency, ''), status,
	COALESCE(metadata, '{}'::jsonb), created_at, updated_at`

// Create inserts a customer.
func (r *Repository) Create(ctx context.Context, c *domain.Customer) error {
	const query = `
		INSERT INTO customers (
			id, external_user_id, email, phone, country, currency,
			status, metadata, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`

	metadata, err := json.Marshal(c.Metadata)
	if err != nil {
		return fmt.Errorf("customers: marshal metadata: %w", err)
	}

	_, err = r.tx.Querier(ctx).Exec(ctx, query,
		c.ID, c.ExternalUserID, nullable(c.Email), nullable(c.Phone),
		nullable(c.Country), nullable(c.Currency), string(c.Status),
		metadata, c.CreatedAt, c.UpdatedAt,
	)
	if err != nil {
		if postgres.IsUniqueViolation(err) {
			return apperr.Conflict("customer_already_exists",
				"A customer already exists for that external_user_id.")
		}
		return fmt.Errorf("customers: create: %w", err)
	}
	return nil
}

// GetByID returns a customer by its identifier.
func (r *Repository) GetByID(ctx context.Context, id string) (*domain.Customer, error) {
	query := `SELECT ` + customerColumns + ` FROM customers WHERE id = $1`
	return r.queryOne(ctx, query, id)
}

// GetByExternalUserID returns the billing customer for an identity subject.
func (r *Repository) GetByExternalUserID(ctx context.Context, externalUserID string) (*domain.Customer, error) {
	query := `SELECT ` + customerColumns + ` FROM customers WHERE external_user_id = $1`
	return r.queryOne(ctx, query, externalUserID)
}

// Update writes the mutable fields of a customer.
func (r *Repository) Update(ctx context.Context, c *domain.Customer) error {
	const query = `
		UPDATE customers
		SET email = $2, phone = $3, country = $4, currency = $5,
		    status = $6, metadata = $7, updated_at = $8
		WHERE id = $1`

	metadata, err := json.Marshal(c.Metadata)
	if err != nil {
		return fmt.Errorf("customers: marshal metadata: %w", err)
	}

	tag, err := r.tx.Querier(ctx).Exec(ctx, query,
		c.ID, nullable(c.Email), nullable(c.Phone), nullable(c.Country),
		nullable(c.Currency), string(c.Status), metadata, c.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("customers: update: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return apperr.NotFound("customer_not_found", "Customer not found.")
	}
	return nil
}

// List returns a page of customers, newest first.
func (r *Repository) List(ctx context.Context, limit, offset int) ([]*domain.Customer, error) {
	query := `SELECT ` + customerColumns + ` FROM customers ORDER BY created_at DESC LIMIT $1 OFFSET $2`

	rows, err := r.tx.Querier(ctx).Query(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("customers: list: %w", err)
	}
	defer rows.Close()

	var out []*domain.Customer
	for rows.Next() {
		c, err := scan(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("customers: iterate: %w", err)
	}
	return out, nil
}

func (r *Repository) queryOne(ctx context.Context, query string, args ...any) (*domain.Customer, error) {
	rows, err := r.tx.Querier(ctx).Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("customers: query: %w", err)
	}
	defer rows.Close()

	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return nil, fmt.Errorf("customers: query: %w", err)
		}
		return nil, apperr.NotFound("customer_not_found", "Customer not found.")
	}
	return scan(rows)
}

// scanner is satisfied by pgx.Rows and pgx.Row.
type scanner interface {
	Scan(dest ...any) error
}

func scan(row scanner) (*domain.Customer, error) {
	var c domain.Customer
	var status string
	var metadata []byte

	if err := row.Scan(
		&c.ID, &c.ExternalUserID, &c.Email, &c.Phone, &c.Country,
		&c.Currency, &status, &metadata, &c.CreatedAt, &c.UpdatedAt,
	); err != nil {
		return nil, fmt.Errorf("customers: scan: %w", err)
	}

	c.Status = domain.Status(status)
	if len(metadata) > 0 {
		if err := json.Unmarshal(metadata, &c.Metadata); err != nil {
			return nil, fmt.Errorf("customers: unmarshal metadata: %w", err)
		}
	}
	return &c, nil
}

func nullable(s string) any {
	if s == "" {
		return nil
	}
	return s
}
