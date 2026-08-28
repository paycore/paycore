// Package httpx holds the HTTP plumbing shared by every adapter: middleware,
// response rendering and the mapping from domain errors to status codes.
package httpx

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/paycore/paycore/apps/backend-go/internal/infrastructure/logging"
	"github.com/paycore/paycore/apps/backend-go/internal/shared/apperr"
)

// ErrorBody is the error envelope returned by every endpoint.
type ErrorBody struct {
	Error ErrorDetail `json:"error"`
}

// ErrorDetail is the machine-readable description of a failure.
type ErrorDetail struct {
	Type    string         `json:"type"`
	Code    string         `json:"code"`
	Message string         `json:"message"`
	Details map[string]any `json:"details,omitempty"`
	// RequestID lets a client quote one identifier in a support ticket.
	RequestID string `json:"request_id,omitempty"`
}

// JSON writes a JSON response with the given status code.
func JSON(w http.ResponseWriter, r *http.Request, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if body == nil || status == http.StatusNoContent {
		return
	}
	if err := json.NewEncoder(w).Encode(body); err != nil {
		// The status line is already on the wire; all we can do is record it.
		slog.ErrorContext(r.Context(), "failed to encode response body", slog.String("error", err.Error()))
	}
}

// Error maps err onto a status code and writes the error envelope.
//
// Internal failures are logged in full and reported to the client without
// detail: error strings from the database or a provider must not leak.
func Error(w http.ResponseWriter, r *http.Request, logger *slog.Logger, err error) {
	var appErr *apperr.Error
	if !errors.As(err, &appErr) {
		appErr = apperr.Internal("internal_error", "An unexpected error occurred.", err)
	}

	status := StatusFor(appErr.Kind)
	log := logging.FromContext(r.Context(), logger)
	attrs := []any{
		slog.String("error", err.Error()),
		slog.String("error_code", appErr.Code),
		slog.String("error_kind", string(appErr.Kind)),
		slog.Int("status", status),
		slog.String("path", r.URL.Path),
		slog.String("method", r.Method),
	}
	if status >= http.StatusInternalServerError {
		log.ErrorContext(r.Context(), "request failed", attrs...)
	} else {
		log.WarnContext(r.Context(), "request rejected", attrs...)
	}

	message := appErr.Message
	details := appErr.Details
	if appErr.Kind == apperr.KindInternal {
		message = "An unexpected error occurred."
		details = nil
	}

	JSON(w, r, status, ErrorBody{Error: ErrorDetail{
		Type:      string(appErr.Kind),
		Code:      appErr.Code,
		Message:   message,
		Details:   details,
		RequestID: logging.RequestID(r.Context()),
	}})
}

// StatusFor maps an error kind onto an HTTP status code.
func StatusFor(kind apperr.Kind) int {
	switch kind {
	case apperr.KindInvalidRequest:
		return http.StatusBadRequest
	case apperr.KindUnauthorized:
		return http.StatusUnauthorized
	case apperr.KindForbidden:
		return http.StatusForbidden
	case apperr.KindNotFound:
		return http.StatusNotFound
	case apperr.KindConflict:
		return http.StatusConflict
	case apperr.KindRateLimited:
		return http.StatusTooManyRequests
	case apperr.KindProvider, apperr.KindUnavailable:
		return http.StatusServiceUnavailable
	default:
		return http.StatusInternalServerError
	}
}

// DecodeJSON reads and validates a JSON request body.
//
// The body size is capped and unknown fields are rejected: a payment API
// should never silently ignore a field a client believed it was sending.
func DecodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	const maxBodyBytes = 1 << 20 // 1 MiB

	if ct := r.Header.Get("Content-Type"); ct != "" &&
		ct != "application/json" && ct != "application/json; charset=utf-8" {
		return apperr.Invalid("unsupported_content_type", "Content-Type must be application/json.")
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(dst); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			return apperr.Invalid("request_body_too_large", "Request body is too large.")
		}
		return apperr.Invalid("invalid_request_body", "Request body is not valid JSON: "+err.Error())
	}
	if dec.More() {
		return apperr.Invalid("invalid_request_body", "Request body must contain a single JSON object.")
	}
	return nil
}
