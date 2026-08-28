package idempotency

import (
	"bytes"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"github.com/paycore/paycore/apps/backend-go/internal/infrastructure/httpx"
	"github.com/paycore/paycore/apps/backend-go/internal/shared/apperr"
)

// Middleware enforces idempotency on a mutating endpoint.
//
// It reserves the key before the handler runs and stores the response after,
// so a client retrying a create request receives the original result instead
// of creating a second payment.
type Middleware struct {
	store  Store
	logger *slog.Logger
	// required rejects requests without a key. Payment creation requires one;
	// less critical endpoints may treat it as optional.
	required bool
}

// NewMiddleware builds an idempotency middleware.
func NewMiddleware(store Store, required bool, logger *slog.Logger) *Middleware {
	return &Middleware{store: store, required: required, logger: logger}
}

// For returns middleware scoped to one operation.
func (m *Middleware) For(scope Scope) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			key := r.Header.Get(httpx.HeaderIdempotency)
			if key == "" {
				if m.required {
					httpx.Error(w, r, m.logger, apperr.Invalid("idempotency_key_required",
						"This endpoint requires an "+httpx.HeaderIdempotency+" header."))
					return
				}
				next.ServeHTTP(w, r)
				return
			}

			body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
			if err != nil {
				httpx.Error(w, r, m.logger, apperr.Invalid("invalid_request_body", "Request body could not be read."))
				return
			}
			r.Body = io.NopCloser(bytes.NewReader(body))

			existing, err := m.store.Begin(r.Context(), scope, key, HashRequest(body), DefaultTTL)
			switch {
			case errors.Is(err, ErrKeyReused):
				httpx.Error(w, r, m.logger, apperr.Conflict("idempotency_key_reused",
					"This idempotency key was already used with a different request body."))
				return
			case errors.Is(err, ErrInProgress):
				w.Header().Set("Retry-After", "1")
				httpx.Error(w, r, m.logger, apperr.Conflict("idempotency_request_in_progress",
					"A request with this idempotency key is still being processed."))
				return
			case err != nil:
				httpx.Error(w, r, m.logger, apperr.Internal("idempotency_unavailable",
					"Could not verify request idempotency.", err))
				return
			}

			// A completed record means this exact request already ran: replay
			// the stored response rather than executing the handler again.
			if existing != nil && existing.State == StateCompleted {
				m.logger.InfoContext(r.Context(), "replaying idempotent response",
					slog.String("scope", string(scope)),
					slog.String("idempotency_key", key),
				)
				w.Header().Set("Content-Type", "application/json; charset=utf-8")
				w.Header().Set("Idempotent-Replay", "true")
				w.WriteHeader(existing.ResponseStatus)
				_, _ = w.Write(existing.ResponseBody)
				return
			}

			rec := &capturingWriter{ResponseWriter: w, status: http.StatusOK}
			next.ServeHTTP(rec, r)

			// Only successful responses are worth replaying. A failure is
			// released so the client can retry with the same key.
			if rec.status >= 200 && rec.status < 300 {
				if err := m.store.Complete(r.Context(), scope, key, rec.status, rec.body.Bytes()); err != nil {
					m.logger.ErrorContext(r.Context(), "failed to store idempotent response",
						slog.String("scope", string(scope)),
						slog.String("error", err.Error()),
					)
				}
				return
			}
			if err := m.store.Release(r.Context(), scope, key); err != nil {
				m.logger.ErrorContext(r.Context(), "failed to release idempotency key",
					slog.String("scope", string(scope)),
					slog.String("error", err.Error()),
				)
			}
		})
	}
}

// capturingWriter records the response so it can be replayed later.
type capturingWriter struct {
	http.ResponseWriter
	status int
	body   bytes.Buffer
}

func (c *capturingWriter) WriteHeader(status int) {
	c.status = status
	c.ResponseWriter.WriteHeader(status)
}

func (c *capturingWriter) Write(b []byte) (int, error) {
	c.body.Write(b)
	return c.ResponseWriter.Write(b)
}
