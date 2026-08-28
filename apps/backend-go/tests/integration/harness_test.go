//go:build integration

// Package integration exercises the critical workflows against real
// PostgreSQL, Redis and RabbitMQ (DOCUMENTATION section 35).
//
// These tests are excluded from the default run because they need the local
// stack:
//
//	docker compose up -d
//	make test-integration
package integration

import (
	"context"
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	billingpg "github.com/paycore/paycore/apps/backend-go/internal/billing/adapters/postgres"
	billingservices "github.com/paycore/paycore/apps/backend-go/internal/billing/services"
	customerpg "github.com/paycore/paycore/apps/backend-go/internal/customers/adapters/postgres"
	customerservices "github.com/paycore/paycore/apps/backend-go/internal/customers/services"
	"github.com/paycore/paycore/apps/backend-go/internal/events/outbox"
	"github.com/paycore/paycore/apps/backend-go/internal/idempotency"
	"github.com/paycore/paycore/apps/backend-go/internal/infrastructure/postgres"
	paymentpg "github.com/paycore/paycore/apps/backend-go/internal/payments/adapters/postgres"
	paymentservices "github.com/paycore/paycore/apps/backend-go/internal/payments/services"
	"github.com/paycore/paycore/apps/backend-go/internal/providers"
	"github.com/paycore/paycore/apps/backend-go/internal/shared/clock"
	subscriptionpg "github.com/paycore/paycore/apps/backend-go/internal/subscriptions/adapters/postgres"
	subscriptionservices "github.com/paycore/paycore/apps/backend-go/internal/subscriptions/services"
	webhookpg "github.com/paycore/paycore/apps/backend-go/internal/webhooks/adapters/postgres"
	webhookservices "github.com/paycore/paycore/apps/backend-go/internal/webhooks/services"
	"github.com/paycore/paycore/apps/backend-go/migrations"
)

// env is the harness shared by the integration tests.
type env struct {
	t             *testing.T
	pool          *pgxpool.Pool
	tx            *postgres.TxManager
	clock         *clock.Fixed
	provider      *fakeProvider
	customers     *customerservices.Service
	plans         *billingservices.PlanService
	subscriptions *subscriptionservices.Service
	payments      *paymentservices.Service
	webhooks      *webhookservices.Processor
	outbox        *outbox.Store
}

// newEnv builds the service graph against the local database.
//
// It wires the real repositories and services with a fake payment provider, so
// the test exercises everything except the provider's own network calls.
func newEnv(t *testing.T) *env {
	t.Helper()

	// Deliberately no DATABASE_URL fallback: these tests truncate every table
	// between runs, and pointing them at a development database by accident
	// would wipe it.
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("set TEST_DATABASE_URL to run the integration tests (see make test-integration)")
	}
	if err := assertTestDatabase(databaseURL); err != nil {
		t.Fatalf("refusing to run: %v", err)
	}

	ctx := context.Background()
	pool, err := postgres.Connect(ctx, postgres.Config{
		URL:             databaseURL,
		MaxConns:        4,
		MinConns:        1,
		ApplicationName: "paycore-integration-tests",
	})
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(pool.Close)

	if _, err := migrations.Up(ctx, pool); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	truncate(t, pool)

	txManager := postgres.NewTxManager(pool)
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelWarn}))
	fixed := &clock.Fixed{T: time.Date(2026, time.August, 28, 12, 0, 0, 0, time.UTC)}
	outboxStore := outbox.NewStore(txManager)
	provider := newFakeProvider()

	customers := customerservices.New(customerservices.Config{
		Repository:      customerpg.NewRepository(txManager),
		TxManager:       txManager,
		EventRecorder:   outboxStore,
		Clock:           fixed,
		Logger:          logger,
		DefaultCurrency: "ZMW",
	})

	plans := billingservices.NewPlanService(billingservices.PlanServiceConfig{
		Repository: billingpg.NewPlanRepository(txManager),
		TxManager:  txManager,
		Clock:      fixed,
		Logger:     logger,
	})

	payments := paymentservices.New(paymentservices.Config{
		Repository:       paymentpg.NewRepository(txManager),
		CustomerReader:   &customerReader{customers: customers},
		Registry:         providers.NewRegistry(provider),
		IdempotencyStore: idempotency.NewPostgresStore(txManager),
		TxManager:        txManager,
		EventRecorder:    outboxStore,
		Clock:            fixed,
		Logger:           logger,
	})

	subscriptions := subscriptionservices.New(subscriptionservices.Config{
		Repository:       subscriptionpg.NewRepository(txManager),
		PlanReader:       &planReader{plans: plans},
		PaymentInitiator: &paymentInitiator{payments: payments},
		CustomerReader:   &customerGate{customers: customers},
		TxManager:        txManager,
		EventRecorder:    outboxStore,
		IdempotencyStore: idempotency.NewPostgresStore(txManager),
		Clock:            fixed,
		Logger:           logger,
		GracePeriod:      72 * time.Hour,
	})
	payments.SetSubscriptionNotifier(&subscriptionNotifier{subscriptions: subscriptions})

	webhooks := webhookservices.NewProcessor(webhookservices.Config{
		Registry:     providers.NewRegistry(provider),
		EventStore:   webhookpg.NewEventStore(txManager),
		PaymentsPort: &outcomeApplier{payments: payments},
		TxManager:    txManager,
		Clock:        fixed,
		Logger:       logger,
	})

	return &env{
		t: t, pool: pool, tx: txManager, clock: fixed, provider: provider,
		customers: customers, plans: plans, subscriptions: subscriptions,
		payments: payments, webhooks: webhooks, outbox: outboxStore,
	}
}

// assertTestDatabase refuses to run against a database that is not obviously
// disposable. The tests truncate everything, so the guard is worth the
// inconvenience.
func assertTestDatabase(databaseURL string) error {
	parsed, err := url.Parse(databaseURL)
	if err != nil {
		return fmt.Errorf("TEST_DATABASE_URL is not a valid URL: %w", err)
	}

	name := strings.TrimPrefix(parsed.Path, "/")
	if !strings.HasSuffix(name, "_test") {
		return fmt.Errorf("TEST_DATABASE_URL names database %q; "+
			"the integration tests truncate every table, so the name must end in _test", name)
	}
	return nil
}

// truncate resets the schema between tests.
func truncate(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()

	const query = `
		TRUNCATE outbox_events, idempotency_keys, provider_events,
		         payment_attempts, payments, subscription_events,
		         subscriptions, plans, customers
		RESTART IDENTITY CASCADE`

	if _, err := pool.Exec(context.Background(), query); err != nil {
		t.Fatalf("truncate: %v", err)
	}
}

// pendingOutboxCount reports how many events are waiting to be published.
func (e *env) pendingOutboxCount(ctx context.Context) int64 {
	e.t.Helper()

	var count int64
	err := e.tx.InTx(ctx, func(ctx context.Context) error {
		var err error
		count, err = e.outbox.PendingCount(ctx)
		return err
	})
	if err != nil {
		e.t.Fatalf("count outbox: %v", err)
	}
	return count
}
