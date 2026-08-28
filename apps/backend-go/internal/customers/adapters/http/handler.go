// Package http is the REST adapter for the customer context.
package http

import (
	"log/slog"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/paycore/paycore/apps/backend-go/internal/customers/domain"
	"github.com/paycore/paycore/apps/backend-go/internal/customers/services"
	"github.com/paycore/paycore/apps/backend-go/internal/idempotency"
	"github.com/paycore/paycore/apps/backend-go/internal/infrastructure/httpx"
)

// Handler exposes the customer endpoints.
type Handler struct {
	svc         *services.Service
	logger      *slog.Logger
	idempotency *idempotency.Middleware
}

// NewHandler builds the customer HTTP adapter.
func NewHandler(svc *services.Service, idem *idempotency.Middleware, logger *slog.Logger) *Handler {
	return &Handler{svc: svc, logger: logger, idempotency: idem}
}

// Routes mounts the customer endpoints under /customers.
func (h *Handler) Routes(r chi.Router) {
	r.Route("/customers", func(r chi.Router) {
		r.With(h.idempotency.For(idempotency.ScopeCustomerCreate)).
			With(httpx.RequireScope("customers:write")).
			Post("/", h.create)

		r.With(httpx.RequireScope("customers:read")).Get("/", h.list)
		r.With(httpx.RequireScope("customers:read")).Get("/{customerID}", h.get)
		r.With(httpx.RequireScope("customers:write")).Patch("/{customerID}", h.update)
	})
}

type createRequest struct {
	ExternalUserID string            `json:"external_user_id"`
	Email          string            `json:"email"`
	Phone          string            `json:"phone"`
	Country        string            `json:"country"`
	Currency       string            `json:"currency"`
	Metadata       map[string]string `json:"metadata"`
}

type updateRequest struct {
	Email    *string           `json:"email"`
	Phone    *string           `json:"phone"`
	Country  *string           `json:"country"`
	Currency *string           `json:"currency"`
	Status   *string           `json:"status"`
	Metadata map[string]string `json:"metadata"`
}

// customerResponse is the public representation of a customer.
type customerResponse struct {
	ID             string            `json:"id"`
	ExternalUserID string            `json:"external_user_id"`
	Email          string            `json:"email,omitempty"`
	Phone          string            `json:"phone,omitempty"`
	Country        string            `json:"country,omitempty"`
	Currency       string            `json:"currency,omitempty"`
	Status         string            `json:"status"`
	Metadata       map[string]string `json:"metadata,omitempty"`
	CreatedAt      string            `json:"created_at"`
	UpdatedAt      string            `json:"updated_at"`
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var req createRequest
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.Error(w, r, h.logger, err)
		return
	}

	customer, err := h.svc.CreateCustomer(r.Context(), services.CreateCustomerInput{
		ExternalUserID: req.ExternalUserID,
		Email:          req.Email,
		Phone:          req.Phone,
		Country:        req.Country,
		Currency:       req.Currency,
		Metadata:       req.Metadata,
	})
	if err != nil {
		httpx.Error(w, r, h.logger, err)
		return
	}

	httpx.JSON(w, r, http.StatusCreated, toResponse(customer))
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	customer, err := h.svc.GetCustomer(r.Context(), chi.URLParam(r, "customerID"))
	if err != nil {
		httpx.Error(w, r, h.logger, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, toResponse(customer))
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

	customers, err := h.svc.ListCustomers(r.Context(), limit, offset)
	if err != nil {
		httpx.Error(w, r, h.logger, err)
		return
	}

	items := make([]customerResponse, 0, len(customers))
	for _, c := range customers {
		items = append(items, toResponse(c))
	}
	httpx.JSON(w, r, http.StatusOK, map[string]any{"data": items})
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	var req updateRequest
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.Error(w, r, h.logger, err)
		return
	}

	params := domain.UpdateParams{
		Email:    req.Email,
		Phone:    req.Phone,
		Country:  req.Country,
		Currency: req.Currency,
		Metadata: req.Metadata,
	}
	if req.Status != nil {
		status := domain.Status(*req.Status)
		params.Status = &status
	}

	customer, err := h.svc.UpdateCustomer(r.Context(), chi.URLParam(r, "customerID"), params)
	if err != nil {
		httpx.Error(w, r, h.logger, err)
		return
	}
	httpx.JSON(w, r, http.StatusOK, toResponse(customer))
}

func toResponse(c *domain.Customer) customerResponse {
	return customerResponse{
		ID:             c.ID,
		ExternalUserID: c.ExternalUserID,
		Email:          c.Email,
		Phone:          c.Phone,
		Country:        c.Country,
		Currency:       c.Currency,
		Status:         string(c.Status),
		Metadata:       c.Metadata,
		CreatedAt:      c.CreatedAt.UTC().Format(timeFormat),
		UpdatedAt:      c.UpdatedAt.UTC().Format(timeFormat),
	}
}

// timeFormat is RFC 3339 with second precision, the format every timestamp in
// this API uses.
const timeFormat = "2006-01-02T15:04:05Z07:00"
