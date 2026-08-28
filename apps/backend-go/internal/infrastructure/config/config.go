// Package config loads runtime configuration from the environment.
//
// Secrets are never committed: see .env.example for the shape and your secret
// manager for the values (DOCUMENTATION sections 27 and 38).
package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Environment names the deployment tier.
type Environment string

const (
	EnvDevelopment Environment = "development"
	EnvStaging     Environment = "staging"
	EnvProduction  Environment = "production"
	EnvTest        Environment = "test"
)

func (e Environment) IsProduction() bool { return e == EnvProduction }

// Config is the fully resolved configuration for every process in this module
// (api, worker, migrate). Each process uses the sections it needs.
type Config struct {
	App           App
	HTTP          HTTP
	Database      Database
	Redis         Redis
	RabbitMQ      RabbitMQ
	Lipila        Lipila
	Auth          Auth
	Jobs          Jobs
	Billing       Billing
	Retry         Retry
	Observability Observability
}

type App struct {
	Env     Environment
	Name    string
	Version string
	// LogLevel is one of debug, info, warn, error.
	LogLevel string
}

type HTTP struct {
	Port            int
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	IdleTimeout     time.Duration
	ShutdownTimeout time.Duration
	// RateLimitPerMinute is the per-client request budget; 0 disables it.
	RateLimitPerMinute int
}

type Database struct {
	URL             string
	MaxConns        int32
	MinConns        int32
	MaxConnLifetime time.Duration
	MaxConnIdleTime time.Duration
	// StatementTimeout bounds any single query; financial transactions must
	// not be able to pin a connection indefinitely.
	StatementTimeout time.Duration
}

type Redis struct {
	URL string
	// LockTTL bounds how long a crashed worker can hold a renewal lock.
	LockTTL time.Duration
}

type RabbitMQ struct {
	URL string
	// Exchange is the topic exchange domain events are published to.
	Exchange string
	// PublishTimeout bounds a single publish confirmation.
	PublishTimeout time.Duration
}

type Lipila struct {
	BaseURL string
	APIKey  string
	Secret  string
	// WebhookSecret verifies inbound webhook signatures. May differ from Secret.
	WebhookSecret string
	Timeout       time.Duration
	// CallbackURL is where Lipila posts webhooks for collections we create.
	CallbackURL string
}

type Auth struct {
	JWTIssuer    string
	JWTAudience  string
	JWTPublicKey string
	// APIKeys maps a platform client name to its hashed API key.
	APIKeys map[string]string
}

type Jobs struct {
	// Concurrency is the number of jobs a worker process runs in parallel.
	Concurrency int
	// Queues maps queue name to relative weight.
	Queues map[string]int
	// OutboxPollInterval is how often the outbox worker drains pending events.
	OutboxPollInterval time.Duration
	// OutboxBatchSize bounds a single outbox drain.
	OutboxBatchSize int
	// ReconcileInterval is how often PROCESSING payments are re-checked
	// against the provider.
	ReconcileInterval time.Duration
	// ReconcileMinAge skips payments too fresh to be considered stuck.
	ReconcileMinAge time.Duration
}

type Billing struct {
	// GracePeriod is how long a PAST_DUE subscription keeps its entitlements
	// while retries run. Overridable per plan later.
	GracePeriod time.Duration
	// RenewalLeadTime is how far ahead of next_billing_at a renewal is queued.
	RenewalLeadTime time.Duration
	// DefaultCurrency is used when a customer has none.
	DefaultCurrency string
}

type Retry struct {
	// Backoff is the schedule applied to failed payment attempts. The number
	// of entries is the maximum number of retries.
	Backoff []time.Duration
}

type Observability struct {
	OTLPEndpoint string
	// TraceSampleRatio in [0,1]; 1 traces everything.
	TraceSampleRatio float64
	MetricsEnabled   bool
	// MetricsPort serves /metrics and the health endpoints for workers.
	MetricsPort int
}

// Load reads configuration from the process environment and validates it.
func Load() (Config, error) {
	var errs []error
	env := Environment(getString("APP_ENV", string(EnvDevelopment)))

	cfg := Config{
		App: App{
			Env:      env,
			Name:     getString("APP_NAME", "paycore"),
			Version:  getString("APP_VERSION", "dev"),
			LogLevel: getString("LOG_LEVEL", "info"),
		},
		HTTP: HTTP{
			Port:               getInt("HTTP_PORT", 8080, &errs),
			ReadTimeout:        getDuration("HTTP_READ_TIMEOUT", 15*time.Second, &errs),
			WriteTimeout:       getDuration("HTTP_WRITE_TIMEOUT", 30*time.Second, &errs),
			IdleTimeout:        getDuration("HTTP_IDLE_TIMEOUT", 60*time.Second, &errs),
			ShutdownTimeout:    getDuration("HTTP_SHUTDOWN_TIMEOUT", 20*time.Second, &errs),
			RateLimitPerMinute: getInt("HTTP_RATE_LIMIT_PER_MINUTE", 600, &errs),
		},
		Database: Database{
			URL:              getString("DATABASE_URL", ""),
			MaxConns:         int32(getInt("DATABASE_MAX_CONNS", 20, &errs)),
			MinConns:         int32(getInt("DATABASE_MIN_CONNS", 2, &errs)),
			MaxConnLifetime:  getDuration("DATABASE_MAX_CONN_LIFETIME", time.Hour, &errs),
			MaxConnIdleTime:  getDuration("DATABASE_MAX_CONN_IDLE_TIME", 30*time.Minute, &errs),
			StatementTimeout: getDuration("DATABASE_STATEMENT_TIMEOUT", 15*time.Second, &errs),
		},
		Redis: Redis{
			URL:     getString("REDIS_URL", "redis://localhost:6379/0"),
			LockTTL: getDuration("REDIS_LOCK_TTL", 5*time.Minute, &errs),
		},
		RabbitMQ: RabbitMQ{
			URL:            getString("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/"),
			Exchange:       getString("RABBITMQ_EXCHANGE", "paycore.events"),
			PublishTimeout: getDuration("RABBITMQ_PUBLISH_TIMEOUT", 10*time.Second, &errs),
		},
		Lipila: Lipila{
			BaseURL:       getString("LIPILA_BASE_URL", ""),
			APIKey:        getString("LIPILA_API_KEY", ""),
			Secret:        getString("LIPILA_SECRET", ""),
			WebhookSecret: getString("LIPILA_WEBHOOK_SECRET", ""),
			Timeout:       getDuration("LIPILA_TIMEOUT", 20*time.Second, &errs),
			CallbackURL:   getString("LIPILA_CALLBACK_URL", ""),
		},
		Auth: Auth{
			JWTIssuer:    getString("JWT_ISSUER", ""),
			JWTAudience:  getString("JWT_AUDIENCE", "paycore"),
			JWTPublicKey: getString("JWT_PUBLIC_KEY", ""),
			APIKeys:      getMap("API_KEYS"),
		},
		Jobs: Jobs{
			Concurrency:        getInt("JOBS_CONCURRENCY", 10, &errs),
			Queues:             getIntMap("JOBS_QUEUES", map[string]int{"critical": 6, "default": 3, "low": 1}, &errs),
			OutboxPollInterval: getDuration("OUTBOX_POLL_INTERVAL", 2*time.Second, &errs),
			OutboxBatchSize:    getInt("OUTBOX_BATCH_SIZE", 100, &errs),
			ReconcileInterval:  getDuration("RECONCILE_INTERVAL", 5*time.Minute, &errs),
			ReconcileMinAge:    getDuration("RECONCILE_MIN_AGE", 2*time.Minute, &errs),
		},
		Billing: Billing{
			GracePeriod:     getDuration("BILLING_GRACE_PERIOD", 72*time.Hour, &errs),
			RenewalLeadTime: getDuration("BILLING_RENEWAL_LEAD_TIME", 0, &errs),
			DefaultCurrency: strings.ToUpper(getString("BILLING_DEFAULT_CURRENCY", "ZMW")),
		},
		Retry: Retry{
			Backoff: getDurations("PAYMENT_RETRY_BACKOFF", []time.Duration{
				0,
				1 * time.Minute,
				5 * time.Minute,
				30 * time.Minute,
				6 * time.Hour,
				24 * time.Hour,
			}, &errs),
		},
		Observability: Observability{
			OTLPEndpoint:     getString("OTEL_EXPORTER_OTLP_ENDPOINT", ""),
			TraceSampleRatio: getFloat("OTEL_TRACE_SAMPLE_RATIO", 1.0, &errs),
			MetricsEnabled:   getBool("METRICS_ENABLED", true, &errs),
			MetricsPort:      getInt("METRICS_PORT", 9090, &errs),
		},
	}

	if err := cfg.validate(); err != nil {
		errs = append(errs, err)
	}
	if len(errs) > 0 {
		return Config{}, errors.Join(errs...)
	}
	return cfg, nil
}

func (c Config) validate() error {
	var errs []error

	switch c.App.Env {
	case EnvDevelopment, EnvStaging, EnvProduction, EnvTest:
	default:
		errs = append(errs, fmt.Errorf("APP_ENV %q is not one of development, staging, production, test", c.App.Env))
	}
	if c.Database.URL == "" {
		errs = append(errs, errors.New("DATABASE_URL is required"))
	}
	if c.HTTP.Port <= 0 || c.HTTP.Port > 65535 {
		errs = append(errs, fmt.Errorf("HTTP_PORT %d out of range", c.HTTP.Port))
	}
	if len(c.Billing.DefaultCurrency) != 3 {
		errs = append(errs, fmt.Errorf("BILLING_DEFAULT_CURRENCY %q must be a 3-letter ISO 4217 code", c.Billing.DefaultCurrency))
	}
	if c.Observability.TraceSampleRatio < 0 || c.Observability.TraceSampleRatio > 1 {
		errs = append(errs, fmt.Errorf("OTEL_TRACE_SAMPLE_RATIO %v must be within [0,1]", c.Observability.TraceSampleRatio))
	}

	// Outside development a live provider configuration is mandatory: a
	// production deployment that silently cannot collect money is worse than
	// one that refuses to boot.
	if c.App.Env.IsProduction() || c.App.Env == EnvStaging {
		if c.Lipila.BaseURL == "" {
			errs = append(errs, errors.New("LIPILA_BASE_URL is required outside development"))
		}
		if c.Lipila.APIKey == "" {
			errs = append(errs, errors.New("LIPILA_API_KEY is required outside development"))
		}
		if c.Lipila.WebhookSecret == "" && c.Lipila.Secret == "" {
			errs = append(errs, errors.New("LIPILA_WEBHOOK_SECRET (or LIPILA_SECRET) is required outside development"))
		}
		if c.Auth.JWTPublicKey == "" && len(c.Auth.APIKeys) == 0 {
			errs = append(errs, errors.New("JWT_PUBLIC_KEY or API_KEYS must be set outside development"))
		}
	}

	return errors.Join(errs...)
}

// Redacted returns a copy safe to log: every secret is replaced with a
// fixed marker (DOCUMENTATION section 27).
func (c Config) Redacted() Config {
	const redacted = "[REDACTED]"
	out := c
	out.Database.URL = redactURL(c.Database.URL)
	out.Redis.URL = redactURL(c.Redis.URL)
	out.RabbitMQ.URL = redactURL(c.RabbitMQ.URL)
	if c.Lipila.APIKey != "" {
		out.Lipila.APIKey = redacted
	}
	if c.Lipila.Secret != "" {
		out.Lipila.Secret = redacted
	}
	if c.Lipila.WebhookSecret != "" {
		out.Lipila.WebhookSecret = redacted
	}
	if c.Auth.JWTPublicKey != "" {
		out.Auth.JWTPublicKey = redacted
	}
	if len(c.Auth.APIKeys) > 0 {
		out.Auth.APIKeys = map[string]string{}
		for k := range c.Auth.APIKeys {
			out.Auth.APIKeys[k] = redacted
		}
	}
	return out
}

// redactURL strips userinfo from a connection string without needing it to
// parse cleanly.
func redactURL(raw string) string {
	scheme, rest, ok := strings.Cut(raw, "://")
	if !ok {
		return raw
	}
	userinfo, host, ok := strings.Cut(rest, "@")
	if !ok {
		return raw
	}
	user, _, hasPassword := strings.Cut(userinfo, ":")
	if !hasPassword {
		return raw
	}
	return scheme + "://" + user + ":[REDACTED]@" + host
}

// lookup reads an environment variable, trimming surrounding whitespace.
//
// Values routinely arrive with stray spaces — a trailing space before an
// inline comment in a .env file, a copy-paste into a deployment console — and
// a payment service refusing to boot over one is a bad trade.
func lookup(key string) (string, bool) {
	v, ok := os.LookupEnv(key)
	if !ok {
		return "", false
	}
	v = strings.TrimSpace(v)
	return v, v != ""
}

func getString(key, def string) string {
	if v, ok := lookup(key); ok {
		return v
	}
	return def
}

func getInt(key string, def int, errs *[]error) int {
	v, ok := lookup(key)
	if !ok {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		*errs = append(*errs, fmt.Errorf("%s: %q is not an integer", key, v))
		return def
	}
	return n
}

func getFloat(key string, def float64, errs *[]error) float64 {
	v, ok := lookup(key)
	if !ok {
		return def
	}
	f, err := strconv.ParseFloat(v, 64)
	if err != nil {
		*errs = append(*errs, fmt.Errorf("%s: %q is not a number", key, v))
		return def
	}
	return f
}

func getBool(key string, def bool, errs *[]error) bool {
	v, ok := lookup(key)
	if !ok {
		return def
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		*errs = append(*errs, fmt.Errorf("%s: %q is not a boolean", key, v))
		return def
	}
	return b
}

func getDuration(key string, def time.Duration, errs *[]error) time.Duration {
	v, ok := lookup(key)
	if !ok {
		return def
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		*errs = append(*errs, fmt.Errorf("%s: %q is not a duration (e.g. 30s, 5m, 24h)", key, v))
		return def
	}
	return d
}

// getDurations parses a comma-separated duration list, e.g. "0,1m,5m,30m".
func getDurations(key string, def []time.Duration, errs *[]error) []time.Duration {
	v, ok := lookup(key)
	if !ok {
		return def
	}
	parts := strings.Split(v, ",")
	out := make([]time.Duration, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		d, err := time.ParseDuration(p)
		if err != nil {
			*errs = append(*errs, fmt.Errorf("%s: %q is not a duration", key, p))
			return def
		}
		out = append(out, d)
	}
	if len(out) == 0 {
		return def
	}
	return out
}

// getMap parses "name=value,name2=value2".
func getMap(key string) map[string]string {
	v, ok := os.LookupEnv(key)
	if !ok || v == "" {
		return nil
	}
	out := map[string]string{}
	for _, pair := range strings.Split(v, ",") {
		name, value, ok := strings.Cut(strings.TrimSpace(pair), "=")
		if !ok || name == "" {
			continue
		}
		out[name] = value
	}
	return out
}

// getIntMap parses "critical=6,default=3,low=1".
func getIntMap(key string, def map[string]int, errs *[]error) map[string]int {
	raw := getMap(key)
	if len(raw) == 0 {
		return def
	}
	out := make(map[string]int, len(raw))
	for name, value := range raw {
		n, err := strconv.Atoi(value)
		if err != nil {
			*errs = append(*errs, fmt.Errorf("%s: %q is not an integer for %q", key, value, name))
			return def
		}
		out[name] = n
	}
	return out
}
