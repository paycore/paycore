package config_test

import (
	"strings"
	"testing"

	"github.com/paycore/paycore/apps/backend-go/internal/infrastructure/config"
)

// setEnv sets the minimum required configuration plus any overrides.
func setEnv(t *testing.T, overrides map[string]string) {
	t.Helper()

	base := map[string]string{
		"APP_ENV":      "development",
		"DATABASE_URL": "postgres://paycore:paycore@localhost:5432/paycore?sslmode=disable",
	}
	for k, v := range overrides {
		base[k] = v
	}
	for k, v := range base {
		t.Setenv(k, v)
	}
}

// TestLoadTrimsSurroundingWhitespace guards the failure that make's `include`
// produces: everything up to an inline `#` becomes the value, trailing spaces
// included.
func TestLoadTrimsSurroundingWhitespace(t *testing.T) {
	setEnv(t, map[string]string{
		"APP_ENV":                  "development           ",
		"LOG_LEVEL":                "  info  ",
		"HTTP_PORT":                " 9000 ",
		"BILLING_GRACE_PERIOD":     " 48h ",
		"OTEL_TRACE_SAMPLE_RATIO":  " 0.5 ",
		"METRICS_ENABLED":          " false ",
		"BILLING_DEFAULT_CURRENCY": " zmw ",
	})

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if cfg.App.Env != config.EnvDevelopment {
		t.Errorf("APP_ENV = %q, want development", cfg.App.Env)
	}
	if cfg.HTTP.Port != 9000 {
		t.Errorf("HTTP_PORT = %d, want 9000", cfg.HTTP.Port)
	}
	if cfg.Billing.GracePeriod.Hours() != 48 {
		t.Errorf("BILLING_GRACE_PERIOD = %v, want 48h", cfg.Billing.GracePeriod)
	}
	if cfg.Observability.TraceSampleRatio != 0.5 {
		t.Errorf("OTEL_TRACE_SAMPLE_RATIO = %v, want 0.5", cfg.Observability.TraceSampleRatio)
	}
	if cfg.Observability.MetricsEnabled {
		t.Error("METRICS_ENABLED = true, want false")
	}
	if cfg.Billing.DefaultCurrency != "ZMW" {
		t.Errorf("BILLING_DEFAULT_CURRENCY = %q, want ZMW", cfg.Billing.DefaultCurrency)
	}
}

func TestLoadRequiresADatabaseURL(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("DATABASE_URL", "")

	if _, err := config.Load(); err == nil {
		t.Fatal("Load without DATABASE_URL must fail")
	} else if !strings.Contains(err.Error(), "DATABASE_URL") {
		t.Fatalf("error = %v, want it to name DATABASE_URL", err)
	}
}

func TestLoadRejectsAnUnknownEnvironment(t *testing.T) {
	setEnv(t, map[string]string{"APP_ENV": "prod"})

	if _, err := config.Load(); err == nil {
		t.Fatal(`APP_ENV="prod" must be rejected; the valid values are development, staging, production, test`)
	}
}

// TestProductionRequiresProviderCredentials covers the rule that a deployment
// which cannot collect money should refuse to boot rather than fail silently.
func TestProductionRequiresProviderCredentials(t *testing.T) {
	setEnv(t, map[string]string{"APP_ENV": "production"})

	_, err := config.Load()
	if err == nil {
		t.Fatal("production without Lipila credentials must fail to load")
	}
	for _, want := range []string{"LIPILA_BASE_URL", "LIPILA_API_KEY"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error does not mention %s: %v", want, err)
		}
	}
}

// TestRedactedHidesSecrets guards the rule that secrets never reach the logs.
func TestRedactedHidesSecrets(t *testing.T) {
	setEnv(t, map[string]string{
		"DATABASE_URL":          "postgres://paycore:supersecret@localhost:5432/paycore",
		"LIPILA_API_KEY":        "live_key_material",
		"LIPILA_WEBHOOK_SECRET": "whsec_material",
		"API_KEYS":              "web=deadbeef",
	})

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	redacted := cfg.Redacted()
	for _, secret := range []string{"supersecret", "live_key_material", "whsec_material", "deadbeef"} {
		if strings.Contains(redactedString(t, redacted), secret) {
			t.Errorf("Redacted() still contains %q", secret)
		}
	}
	// The non-secret parts must survive, or the redacted copy is useless.
	if !strings.Contains(redactedString(t, redacted), "localhost:5432") {
		t.Error("Redacted() dropped the database host")
	}
}

func redactedString(t *testing.T, cfg config.Config) string {
	t.Helper()
	return strings.Join([]string{
		cfg.Database.URL,
		cfg.Lipila.APIKey,
		cfg.Lipila.WebhookSecret,
		cfg.Auth.APIKeys["web"],
	}, " ")
}
