// Package postgres owns the connection pool and the transaction boundary.
//
// PostgreSQL is the source of truth for subscription and payment records
// (DOCUMENTATION section 2), so this package deliberately exposes explicit
// transactions rather than hiding them behind an ORM.
//
// The transaction is carried on the context: a service opens one with
// TxManager.InTx and every repository called inside that closure transparently
// joins it. That keeps pgx out of the domain and service layers while still
// making "these four writes commit together" the default.
package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Config describes the pool.
type Config struct {
	URL              string
	MaxConns         int32
	MinConns         int32
	MaxConnLifetime  time.Duration
	MaxConnIdleTime  time.Duration
	StatementTimeout time.Duration
	ApplicationName  string
}

// Connect opens and verifies the pool.
func Connect(ctx context.Context, cfg Config) (*pgxpool.Pool, error) {
	poolCfg, err := pgxpool.ParseConfig(cfg.URL)
	if err != nil {
		return nil, fmt.Errorf("postgres: parse DATABASE_URL: %w", err)
	}

	if cfg.MaxConns > 0 {
		poolCfg.MaxConns = cfg.MaxConns
	}
	if cfg.MinConns > 0 {
		poolCfg.MinConns = cfg.MinConns
	}
	if cfg.MaxConnLifetime > 0 {
		poolCfg.MaxConnLifetime = cfg.MaxConnLifetime
	}
	if cfg.MaxConnIdleTime > 0 {
		poolCfg.MaxConnIdleTime = cfg.MaxConnIdleTime
	}

	if poolCfg.ConnConfig.RuntimeParams == nil {
		poolCfg.ConnConfig.RuntimeParams = map[string]string{}
	}
	if cfg.ApplicationName != "" {
		poolCfg.ConnConfig.RuntimeParams["application_name"] = cfg.ApplicationName
	}
	if cfg.StatementTimeout > 0 {
		// No single statement may pin a connection indefinitely.
		poolCfg.ConnConfig.RuntimeParams["statement_timeout"] =
			fmt.Sprintf("%d", cfg.StatementTimeout.Milliseconds())
	}

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, fmt.Errorf("postgres: create pool: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("postgres: ping: %w", err)
	}
	return pool, nil
}

// Querier is the subset of pgx satisfied by both *pgxpool.Pool and pgx.Tx, so
// a repository method runs unchanged inside or outside a transaction.
type Querier interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// TxManager opens transactions and hands repositories the right Querier.
type TxManager struct {
	pool *pgxpool.Pool
	// maxRetries bounds replays of transactions that failed for transient
	// reasons (serialization failure, deadlock).
	maxRetries int
}

// NewTxManager returns a TxManager over pool.
func NewTxManager(pool *pgxpool.Pool) *TxManager {
	return &TxManager{pool: pool, maxRetries: 3}
}

// Pool returns the underlying pool, for health checks and migrations.
func (m *TxManager) Pool() *pgxpool.Pool { return m.pool }

type txCtxKey struct{}

// Querier returns the transaction carried by ctx, or the pool when there is
// none. Repositories call this instead of holding a connection themselves.
func (m *TxManager) Querier(ctx context.Context) Querier {
	if tx, ok := ctx.Value(txCtxKey{}).(pgx.Tx); ok {
		return tx
	}
	return m.pool
}

// InTx runs fn inside a READ COMMITTED transaction, committing on success and
// rolling back on any error or panic.
//
// Every critical state change goes through here: updating a payment, appending
// its event, updating the subscription and writing the outbox row must either
// all land or none of them do (DOCUMENTATION section 14).
//
// Calls nest: if ctx already carries a transaction, fn joins it rather than
// opening a second one, so a service can compose other services safely.
func (m *TxManager) InTx(ctx context.Context, fn func(ctx context.Context) error) error {
	return m.InTxOptions(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted}, fn)
}

// InTxSerializable runs fn at SERIALIZABLE isolation, for state transitions
// whose correctness depends on no concurrent writer having read a stale row.
func (m *TxManager) InTxSerializable(ctx context.Context, fn func(ctx context.Context) error) error {
	return m.InTxOptions(ctx, pgx.TxOptions{IsoLevel: pgx.Serializable}, fn)
}

// InTxOptions runs fn in a transaction with explicit options, replaying it on
// transient serialization failures.
func (m *TxManager) InTxOptions(ctx context.Context, opts pgx.TxOptions, fn func(ctx context.Context) error) error {
	if _, nested := ctx.Value(txCtxKey{}).(pgx.Tx); nested {
		return fn(ctx)
	}

	var lastErr error
	for attempt := 0; attempt <= m.maxRetries; attempt++ {
		err := m.runOnce(ctx, opts, fn)
		if err == nil {
			return nil
		}
		if !IsRetryable(err) {
			return err
		}
		lastErr = err
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Duration(attempt+1) * 10 * time.Millisecond):
		}
	}
	return fmt.Errorf("postgres: transaction failed after %d retries: %w", m.maxRetries, lastErr)
}

func (m *TxManager) runOnce(ctx context.Context, opts pgx.TxOptions, fn func(ctx context.Context) error) error {
	tx, err := m.pool.BeginTx(ctx, opts)
	if err != nil {
		return fmt.Errorf("postgres: begin: %w", err)
	}

	committed := false
	defer func() {
		if committed {
			return
		}
		// Roll back with a context that survives cancellation of ctx: an
		// abandoned transaction would otherwise hold locks until timeout.
		_ = tx.Rollback(context.WithoutCancel(ctx))
	}()

	if err := fn(context.WithValue(ctx, txCtxKey{}, tx)); err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("postgres: commit: %w", err)
	}
	committed = true
	return nil
}

// InTransaction reports whether ctx already carries a transaction. Repository
// methods that must not run outside one check this.
func InTransaction(ctx context.Context) bool {
	_, ok := ctx.Value(txCtxKey{}).(pgx.Tx)
	return ok
}
