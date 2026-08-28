package idempotency

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/paycore/paycore/apps/backend-go/internal/infrastructure/postgres"
)

// PostgresStore is the idempotency_keys table.
//
// The uniqueness of (scope, key) is enforced by a database constraint, not by
// a read-then-write in application code: two concurrent requests carrying the
// same key must not both proceed.
type PostgresStore struct {
	tx *postgres.TxManager
}

// NewPostgresStore returns a Store backed by PostgreSQL.
func NewPostgresStore(tx *postgres.TxManager) *PostgresStore {
	return &PostgresStore{tx: tx}
}

var _ Store = (*PostgresStore)(nil)

// Begin reserves (scope, key), returning the existing record if there is one.
func (s *PostgresStore) Begin(ctx context.Context, scope Scope, key, requestHash string, ttl time.Duration) (*Record, error) {
	if ttl <= 0 {
		ttl = DefaultTTL
	}

	// The INSERT loses the race harmlessly when another request got there
	// first; the SELECT that follows tells us what the winner stored.
	const insert = `
		INSERT INTO idempotency_keys (scope, key, request_hash, state, expires_at)
		VALUES ($1, $2, $3, 'IN_PROGRESS', now() + $4::interval)
		ON CONFLICT (scope, key) DO NOTHING
		RETURNING key`

	var inserted string
	err := s.tx.Querier(ctx).QueryRow(ctx, insert, string(scope), key, requestHash,
		fmt.Sprintf("%d milliseconds", ttl.Milliseconds())).Scan(&inserted)
	if err == nil {
		return nil, nil // reservation is ours
	}
	if !postgres.IsNoRows(err) {
		return nil, fmt.Errorf("idempotency: reserve %s/%s: %w", scope, key, err)
	}

	existing, err := s.Get(ctx, scope, key)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		// The row expired between the insert and the read; let the caller
		// retry rather than guessing.
		return nil, ErrInProgress
	}
	if existing.RequestHash != requestHash {
		return existing, ErrKeyReused
	}
	if existing.State == StateInProgress {
		return existing, ErrInProgress
	}
	return existing, nil
}

// Complete stores the response for a reserved key.
func (s *PostgresStore) Complete(ctx context.Context, scope Scope, key string, status int, body []byte) error {
	const query = `
		UPDATE idempotency_keys
		SET state = 'COMPLETED', response_status = $3, response_body = $4, completed_at = now()
		WHERE scope = $1 AND key = $2`

	if _, err := s.tx.Querier(ctx).Exec(ctx, query, string(scope), key, status, body); err != nil {
		return fmt.Errorf("idempotency: complete %s/%s: %w", scope, key, err)
	}
	return nil
}

// Release removes a reservation whose operation failed.
func (s *PostgresStore) Release(ctx context.Context, scope Scope, key string) error {
	const query = `DELETE FROM idempotency_keys WHERE scope = $1 AND key = $2 AND state = 'IN_PROGRESS'`

	if _, err := s.tx.Querier(ctx).Exec(ctx, query, string(scope), key); err != nil {
		return fmt.Errorf("idempotency: release %s/%s: %w", scope, key, err)
	}
	return nil
}

// Get returns a stored record, or nil when the key is unknown or expired.
func (s *PostgresStore) Get(ctx context.Context, scope Scope, key string) (*Record, error) {
	const query = `
		SELECT key, scope, request_hash, state, COALESCE(response_status, 0),
		       COALESCE(response_body, ''::bytea), created_at, completed_at, expires_at
		FROM idempotency_keys
		WHERE scope = $1 AND key = $2 AND expires_at > now()`

	var r Record
	var scopeStr, state string
	err := s.tx.Querier(ctx).QueryRow(ctx, query, string(scope), key).Scan(
		&r.Key, &scopeStr, &r.RequestHash, &state, &r.ResponseStatus,
		&r.ResponseBody, &r.CreatedAt, &r.CompletedAt, &r.ExpiresAt,
	)
	if err != nil {
		if postgres.IsNoRows(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("idempotency: get %s/%s: %w", scope, key, err)
	}
	r.Scope = Scope(scopeStr)
	r.State = State(state)
	return &r, nil
}

// DeleteExpired removes records past their expiry.
func (s *PostgresStore) DeleteExpired(ctx context.Context, before time.Time) (int64, error) {
	const query = `DELETE FROM idempotency_keys WHERE expires_at < $1`

	tag, err := s.tx.Querier(ctx).Exec(ctx, query, before)
	if err != nil {
		return 0, fmt.Errorf("idempotency: delete expired: %w", err)
	}
	return tag.RowsAffected(), nil
}

// IsConflict reports whether err means the caller must use a fresh key.
func IsConflict(err error) bool {
	return errors.Is(err, ErrKeyReused) || errors.Is(err, ErrInProgress)
}
