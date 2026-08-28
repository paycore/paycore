package app

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"

	billinghttp "github.com/paycore/paycore/apps/backend-go/internal/billing/adapters/http"
	customerhttp "github.com/paycore/paycore/apps/backend-go/internal/customers/adapters/http"
	"github.com/paycore/paycore/apps/backend-go/internal/idempotency"
	"github.com/paycore/paycore/apps/backend-go/internal/infrastructure/httpx"
	paymenthttp "github.com/paycore/paycore/apps/backend-go/internal/payments/adapters/http"
	subscriptionhttp "github.com/paycore/paycore/apps/backend-go/internal/subscriptions/adapters/http"
	webhookhttp "github.com/paycore/paycore/apps/backend-go/internal/webhooks/adapters/http"
)

// APIVersion is the mount point of the current public API.
const APIVersion = "/api/v1"

// Router builds the HTTP handler for the API process.
func (c *Container) Router() (http.Handler, error) {
	authenticator, err := c.Authenticator()
	if err != nil {
		return nil, err
	}

	r := chi.NewRouter()

	// Order matters: identifiers first so every later log line and error
	// response carries them, then panic recovery, then logging.
	r.Use(httpx.RequestID)
	r.Use(httpx.Recoverer(c.Logger))
	r.Use(httpx.AccessLog(c.Logger))
	r.Use(httpx.SecurityHeaders)
	r.Use(httpx.Timeout(c.Config.HTTP.WriteTimeout))

	live, ready := httpx.Health(c.HealthChecks())
	r.Get("/healthz", live)
	r.Get("/readyz", ready)

	r.Route(APIVersion, func(r chi.Router) {
		// Webhooks authenticate by provider signature, never by user
		// credentials, so they sit outside the authenticated tree and outside
		// the per-client rate limit (DOCUMENTATION section 22).
		webhookhttp.NewHandler(c.Webhooks, c.Logger).Routes(r)

		r.Group(func(r chi.Router) {
			r.Use(httpx.RateLimit(c.Config.HTTP.RateLimitPerMinute, c.Logger))
			r.Use(authenticator.Authenticate)

			customerhttp.NewHandler(c.Customers, c.IdempotencyMiddleware(false), c.Logger).Routes(r)
			billinghttp.NewPlanHandler(c.Plans, c.Logger).Routes(r)
			subscriptionhttp.NewHandler(c.Subscriptions, c.IdempotencyMiddleware(false), c.Logger).Routes(r)

			// Creating a payment always requires an idempotency key.
			payments := paymenthttp.NewHandler(c.Payments, c.IdempotencyMiddleware(true), c.Logger)
			payments.Routes(r)
			r.With(httpx.RequireScope("payments:read")).
				Get("/customers/{customerID}/payments", payments.ListByCustomer)
		})
	})

	// otelhttp produces the server span every log line's trace_id points at.
	return otelhttp.NewHandler(r, "paycore-api"), nil
}

// idempotencyScopes documents which endpoints are protected by which scope.
// It exists so the list stays visible next to the router that enforces it.
var idempotencyScopes = map[string]idempotency.Scope{
	"POST " + APIVersion + "/payments":      idempotency.ScopePaymentCreate,
	"POST " + APIVersion + "/subscriptions": idempotency.ScopeSubscriptionCreate,
	"POST " + APIVersion + "/customers":     idempotency.ScopeCustomerCreate,
}

// IdempotencyScopes returns the endpoint-to-scope map, for documentation and
// tests.
func IdempotencyScopes() map[string]idempotency.Scope { return idempotencyScopes }
