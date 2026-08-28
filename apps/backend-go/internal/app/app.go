package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
	goredis "github.com/redis/go-redis/v9"

	billingpg "github.com/paycore/paycore/apps/backend-go/internal/billing/adapters/postgres"
	billingservices "github.com/paycore/paycore/apps/backend-go/internal/billing/services"
	customerpg "github.com/paycore/paycore/apps/backend-go/internal/customers/adapters/postgres"
	customerservices "github.com/paycore/paycore/apps/backend-go/internal/customers/services"
	"github.com/paycore/paycore/apps/backend-go/internal/events"
	"github.com/paycore/paycore/apps/backend-go/internal/events/outbox"
	"github.com/paycore/paycore/apps/backend-go/internal/idempotency"
	"github.com/paycore/paycore/apps/backend-go/internal/infrastructure/config"
	"github.com/paycore/paycore/apps/backend-go/internal/infrastructure/httpx"
	"github.com/paycore/paycore/apps/backend-go/internal/infrastructure/logging"
	"github.com/paycore/paycore/apps/backend-go/internal/infrastructure/observability"
	"github.com/paycore/paycore/apps/backend-go/internal/infrastructure/postgres"
	"github.com/paycore/paycore/apps/backend-go/internal/infrastructure/rabbitmq"
	redisinfra "github.com/paycore/paycore/apps/backend-go/internal/infrastructure/redis"
	"github.com/paycore/paycore/apps/backend-go/internal/jobs"
	paymentpg "github.com/paycore/paycore/apps/backend-go/internal/payments/adapters/postgres"
	paymentservices "github.com/paycore/paycore/apps/backend-go/internal/payments/services"
	"github.com/paycore/paycore/apps/backend-go/internal/providers"
	"github.com/paycore/paycore/apps/backend-go/internal/providers/lipila"
	"github.com/paycore/paycore/apps/backend-go/internal/reconciliation"
	"github.com/paycore/paycore/apps/backend-go/internal/shared/clock"
	subscriptionpg "github.com/paycore/paycore/apps/backend-go/internal/subscriptions/adapters/postgres"
	subscriptionservices "github.com/paycore/paycore/apps/backend-go/internal/subscriptions/services"
	webhookpg "github.com/paycore/paycore/apps/backend-go/internal/webhooks/adapters/postgres"
	webhookservices "github.com/paycore/paycore/apps/backend-go/internal/webhooks/services"
)

// Container holds every wired component of the service.
//
// The API and the worker are the same code deployed as different processes
// (DOCUMENTATION section 29), so they share this container and differ only in
// what they run.
type Container struct {
	Config config.Config
	Logger *slog.Logger
	Clock  clock.Clock

	Pool      *pgxpool.Pool
	Redis     *goredis.Client
	TxManager *postgres.TxManager
	Publisher *rabbitmq.Publisher
	Telemetry *observability.Provider

	Outbox       *outbox.Store
	OutboxWorker *outbox.Worker
	Locker       *redisinfra.Locker
	Idempotency  *idempotency.PostgresStore
	Providers    *providers.Registry
	Jobs         *jobs.Client

	Customers     *customerservices.Service
	Plans         *billingservices.PlanService
	Subscriptions *subscriptionservices.Service
	Payments      *paymentservices.Service
	Webhooks      *webhookservices.Processor
	Reconciler    *reconciliation.Reconciler

	closers []func(context.Context) error
}

// New builds the container: infrastructure first, then adapters, then the
// services that depend on them.
func New(ctx context.Context, cfg config.Config, serviceName string) (*Container, error) {
	logger := logging.New(logging.Options{
		Level:       cfg.App.LogLevel,
		JSON:        cfg.App.Env != config.EnvDevelopment,
		ServiceName: serviceName,
		Version:     cfg.App.Version,
		Environment: string(cfg.App.Env),
	})
	slog.SetDefault(logger)

	c := &Container{Config: cfg, Logger: logger, Clock: clock.System{}}

	telemetry, err := observability.Setup(ctx, observability.Config{
		ServiceName:  serviceName,
		Version:      cfg.App.Version,
		Environment:  string(cfg.App.Env),
		OTLPEndpoint: cfg.Observability.OTLPEndpoint,
		SampleRatio:  cfg.Observability.TraceSampleRatio,
		Insecure:     cfg.App.Env == config.EnvDevelopment,
	})
	if err != nil {
		return nil, err
	}
	c.Telemetry = telemetry
	c.closers = append(c.closers, telemetry.Shutdown)

	pool, err := postgres.Connect(ctx, postgres.Config{
		URL:              cfg.Database.URL,
		MaxConns:         cfg.Database.MaxConns,
		MinConns:         cfg.Database.MinConns,
		MaxConnLifetime:  cfg.Database.MaxConnLifetime,
		MaxConnIdleTime:  cfg.Database.MaxConnIdleTime,
		StatementTimeout: cfg.Database.StatementTimeout,
		ApplicationName:  serviceName,
	})
	if err != nil {
		_ = c.Close(ctx)
		return nil, err
	}
	c.Pool = pool
	c.TxManager = postgres.NewTxManager(pool)
	c.closers = append(c.closers, func(context.Context) error { pool.Close(); return nil })

	redisClient, err := redisinfra.Connect(ctx, cfg.Redis.URL)
	if err != nil {
		_ = c.Close(ctx)
		return nil, err
	}
	c.Redis = redisClient
	c.Locker = redisinfra.NewLocker(redisClient)
	c.closers = append(c.closers, func(context.Context) error { return redisClient.Close() })

	publisher, err := rabbitmq.NewPublisher(ctx, rabbitmq.Config{
		URL:            cfg.RabbitMQ.URL,
		Exchange:       cfg.RabbitMQ.Exchange,
		PublishTimeout: cfg.RabbitMQ.PublishTimeout,
		ConnectionName: serviceName,
	}, logger)
	if err != nil {
		_ = c.Close(ctx)
		return nil, err
	}
	c.Publisher = publisher
	c.closers = append(c.closers, func(context.Context) error { return publisher.Close() })

	jobClient, err := jobs.NewClient(cfg.Redis.URL)
	if err != nil {
		_ = c.Close(ctx)
		return nil, err
	}
	c.Jobs = jobClient
	c.closers = append(c.closers, func(context.Context) error { return jobClient.Close() })

	// Adapters.
	c.Outbox = outbox.NewStore(c.TxManager)
	c.Idempotency = idempotency.NewPostgresStore(c.TxManager)

	customerRepo := customerpg.NewRepository(c.TxManager)
	planRepo := billingpg.NewPlanRepository(c.TxManager)
	subscriptionRepo := subscriptionpg.NewRepository(c.TxManager)
	paymentRepo := paymentpg.NewRepository(c.TxManager)
	webhookStore := webhookpg.NewEventStore(c.TxManager)

	c.Providers = providers.NewRegistry(lipila.NewProvider(lipila.Config{
		BaseURL:       cfg.Lipila.BaseURL,
		APIKey:        cfg.Lipila.APIKey,
		Secret:        cfg.Lipila.Secret,
		WebhookSecret: cfg.Lipila.WebhookSecret,
		Timeout:       cfg.Lipila.Timeout,
		CallbackURL:   cfg.Lipila.CallbackURL,
	}))

	// Services.
	c.Customers = customerservices.New(customerservices.Config{
		Repository:      customerRepo,
		TxManager:       c.TxManager,
		EventRecorder:   c.Outbox,
		Clock:           c.Clock,
		Logger:          logger,
		DefaultCurrency: cfg.Billing.DefaultCurrency,
	})

	c.Plans = billingservices.NewPlanService(billingservices.PlanServiceConfig{
		Repository: planRepo,
		TxManager:  c.TxManager,
		Clock:      c.Clock,
		Logger:     logger,
	})

	c.Payments = paymentservices.New(paymentservices.Config{
		Repository:       paymentRepo,
		CustomerReader:   &customerSnapshots{customers: c.Customers},
		Registry:         c.Providers,
		IdempotencyStore: c.Idempotency,
		TxManager:        c.TxManager,
		EventRecorder:    c.Outbox,
		RetryPolicy:      paymentservices.RetryPolicy{Backoff: cfg.Retry.Backoff, MaxUnknownAttempts: 3},
		Clock:            c.Clock,
		Logger:           logger,
		CallbackURL:      cfg.Lipila.CallbackURL,
	})

	c.Subscriptions = subscriptionservices.New(subscriptionservices.Config{
		Repository:       subscriptionRepo,
		PlanReader:       &planReader{plans: c.Plans},
		PaymentInitiator: &paymentInitiator{payments: c.Payments},
		CustomerReader:   &customerGate{customers: c.Customers},
		TxManager:        c.TxManager,
		EventRecorder:    c.Outbox,
		IdempotencyStore: c.Idempotency,
		Clock:            c.Clock,
		Logger:           logger,
		GracePeriod:      cfg.Billing.GracePeriod,
	})

	// The payment and subscription services reference each other: payments
	// report outcomes, subscriptions request payments. The cycle is broken by
	// injecting the notifier after both exist.
	c.Payments.SetSubscriptionNotifier(&subscriptionNotifier{subscriptions: c.Subscriptions})

	applier := &outcomeApplier{payments: c.Payments}

	c.Webhooks = webhookservices.NewProcessor(webhookservices.Config{
		Registry:     c.Providers,
		EventStore:   webhookStore,
		PaymentsPort: applier,
		TxManager:    c.TxManager,
		Clock:        c.Clock,
		Logger:       logger,
	})

	c.Reconciler = reconciliation.New(reconciliation.Config{
		Payments:  c.Payments,
		Applier:   applier,
		Logger:    logger,
		MinAge:    cfg.Jobs.ReconcileMinAge,
		BatchSize: cfg.Jobs.OutboxBatchSize,
	})

	c.OutboxWorker = outbox.NewWorker(c.Outbox, &eventPublisher{publisher: publisher}, c.TxManager, outbox.WorkerConfig{
		PollInterval: cfg.Jobs.OutboxPollInterval,
		BatchSize:    cfg.Jobs.OutboxBatchSize,
	}, logger)

	c.instrument()

	// The root logger already carries service, version and env.
	logger.Info("service wired",
		slog.String("providers", fmt.Sprint(c.Providers.Names())),
	)
	return c, nil
}

// HealthChecks returns the readiness probes for this process.
func (c *Container) HealthChecks() map[string]func(context.Context) error {
	return map[string]func(context.Context) error{
		"postgres": func(ctx context.Context) error { return c.Pool.Ping(ctx) },
		"redis":    func(ctx context.Context) error { return c.Redis.Ping(ctx).Err() },
		"rabbitmq": c.Publisher.Ping,
	}
}

// Close releases every resource, in reverse order of construction.
func (c *Container) Close(ctx context.Context) error {
	var errs []error
	for i := len(c.closers) - 1; i >= 0; i-- {
		if err := c.closers[i](ctx); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// IdempotencyMiddleware builds the middleware for a mutating endpoint.
func (c *Container) IdempotencyMiddleware(required bool) *idempotency.Middleware {
	return idempotency.NewMiddleware(c.Idempotency, required, c.Logger)
}

// Authenticator builds the API authenticator.
func (c *Container) Authenticator() (*httpx.Authenticator, error) {
	return httpx.NewAuthenticator(httpx.AuthenticatorConfig{
		Issuer:       c.Config.Auth.JWTIssuer,
		Audience:     c.Config.Auth.JWTAudience,
		PublicKeyPEM: c.Config.Auth.JWTPublicKey,
		APIKeyHashes: c.Config.Auth.APIKeys,
	})
}

// eventPublisher adapts the RabbitMQ publisher onto the outbox worker's port.
type eventPublisher struct{ publisher *rabbitmq.Publisher }

func (p *eventPublisher) Publish(ctx context.Context, envelope events.Envelope) error {
	body, err := json.Marshal(envelope)
	if err != nil {
		return fmt.Errorf("app: marshal event %s: %w", envelope.EventID, err)
	}

	return p.publisher.Publish(ctx, rabbitmq.Message{
		RoutingKey:    envelope.EventType.String(),
		Body:          body,
		MessageID:     envelope.EventID,
		CorrelationID: envelope.CorrelationID,
		Timestamp:     envelope.OccurredAt,
		Headers: map[string]any{
			"event_type":     envelope.EventType.String(),
			"schema_version": envelope.Version,
			"aggregate_type": string(envelope.AggregateType),
			"aggregate_id":   envelope.AggregateID,
		},
	})
}
