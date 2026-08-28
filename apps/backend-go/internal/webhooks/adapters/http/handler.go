// Package http is the HTTP adapter for inbound provider webhooks.
package http

import (
	"io"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/paycore/paycore/apps/backend-go/internal/infrastructure/httpx"
	"github.com/paycore/paycore/apps/backend-go/internal/providers/lipila"
	"github.com/paycore/paycore/apps/backend-go/internal/shared/apperr"
	"github.com/paycore/paycore/apps/backend-go/internal/webhooks/services"
)

// maxWebhookBody bounds an inbound callback.
const maxWebhookBody = 1 << 20 // 1 MiB

// Handler exposes the provider webhook endpoints.
//
// These routes are deliberately outside the authenticated API: a provider has
// no user credentials. They authenticate by signature instead
// (DOCUMENTATION section 22).
type Handler struct {
	processor *services.Processor
	logger    *slog.Logger
}

// NewHandler builds the webhook HTTP adapter.
func NewHandler(processor *services.Processor, logger *slog.Logger) *Handler {
	return &Handler{processor: processor, logger: logger}
}

// Routes mounts the webhook endpoints under /webhooks.
func (h *Handler) Routes(r chi.Router) {
	r.Route("/webhooks", func(r chi.Router) {
		r.Post("/lipila", h.handle(lipila.Name, "X-Lipila-Signature"))
	})
}

func (h *Handler) handle(provider, signatureHeader string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		payload, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxWebhookBody))
		if err != nil {
			httpx.Error(w, r, h.logger, apperr.Invalid("webhook_body_unreadable",
				"The webhook body could not be read."))
			return
		}

		signature := r.Header.Get(signatureHeader)
		if signature == "" {
			// Providers vary in how they name the header; accept the generic
			// one as a fallback.
			signature = r.Header.Get("X-Signature")
		}

		result, err := h.processor.Process(r.Context(), provider, payload, signature)
		if err != nil {
			// A 5xx tells the provider to redeliver, which is what we want
			// for a transient failure. Rejected signatures return 401 and are
			// not worth redelivering.
			httpx.Error(w, r, h.logger, err)
			return
		}

		// A duplicate is a success: the provider must stop redelivering.
		httpx.JSON(w, r, http.StatusOK, map[string]any{
			"received":  true,
			"duplicate": result.Duplicate,
			"event_id":  result.ProviderEventID,
		})
	}
}
