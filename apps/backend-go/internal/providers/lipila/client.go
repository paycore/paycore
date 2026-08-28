// Package lipila is the Lipila payment-provider adapter.
//
// Everything Lipila-specific lives here: its HTTP shapes, its status
// vocabulary, its error codes and its webhook signature scheme. The rest of
// the platform sees only the neutral types in internal/providers.
//
// The exact request and response fields below follow Lipila's collection API;
// when the live contract differs, this file is the only place that changes.
package lipila

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/paycore/paycore/apps/backend-go/internal/providers"
)

// Name is the provider identifier stored on every payment this adapter makes.
const Name = "lipila"

// Config configures the Lipila client.
type Config struct {
	BaseURL string
	APIKey  string
	Secret  string
	// WebhookSecret verifies inbound callbacks; falls back to Secret.
	WebhookSecret string
	Timeout       time.Duration
	CallbackURL   string
}

// Client is the HTTP client for the Lipila API.
type Client struct {
	cfg  Config
	http *http.Client
}

// NewClient builds a Lipila API client.
func NewClient(cfg Config) *Client {
	if cfg.Timeout <= 0 {
		cfg.Timeout = 20 * time.Second
	}
	return &Client{
		cfg: cfg,
		http: &http.Client{
			Timeout: cfg.Timeout,
			Transport: &http.Transport{
				MaxIdleConns:        50,
				MaxIdleConnsPerHost: 10,
				IdleConnTimeout:     90 * time.Second,
			},
		},
	}
}

// collectionRequest is Lipila's create-collection payload.
type collectionRequest struct {
	// Amount is in minor units; the wire format is an integer, never a float.
	Amount      int64             `json:"amount"`
	Currency    string            `json:"currency"`
	PhoneNumber string            `json:"phone_number,omitempty"`
	Email       string            `json:"email,omitempty"`
	FullName    string            `json:"full_name,omitempty"`
	Reference   string            `json:"reference"`
	Description string            `json:"description,omitempty"`
	CallbackURL string            `json:"callback_url,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
}

// collectionResponse is Lipila's acknowledgement.
type collectionResponse struct {
	TransactionID string         `json:"transaction_id"`
	Reference     string         `json:"reference"`
	Status        string         `json:"status"`
	RedirectURL   string         `json:"redirect_url"`
	Message       string         `json:"message"`
	Data          map[string]any `json:"data"`
}

// transactionResponse is Lipila's transaction lookup.
type transactionResponse struct {
	TransactionID  string         `json:"transaction_id"`
	Reference      string         `json:"reference"`
	Status         string         `json:"status"`
	Amount         int64          `json:"amount"`
	Currency       string         `json:"currency"`
	FailureCode    string         `json:"failure_code"`
	FailureMessage string         `json:"failure_message"`
	CompletedAt    string         `json:"completed_at"`
	Data           map[string]any `json:"data"`
}

// errorResponse is Lipila's error shape.
type errorResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Error   string `json:"error"`
}

// post sends a JSON request and decodes the response.
func (c *Client) post(ctx context.Context, path string, body any, out any) error {
	payload, err := json.Marshal(body)
	if err != nil {
		return providers.NewError(Name, "request_encoding_failed", err.Error(), providers.FailurePermanent, 0, err)
	}
	return c.do(ctx, http.MethodPost, path, bytes.NewReader(payload), out)
}

// get sends a GET request and decodes the response.
func (c *Client) get(ctx context.Context, path string, out any) error {
	return c.do(ctx, http.MethodGet, path, nil, out)
}

func (c *Client) do(ctx context.Context, method, path string, body io.Reader, out any) error {
	url := strings.TrimRight(c.cfg.BaseURL, "/") + path

	req, err := http.NewRequestWithContext(ctx, method, url, body)
	if err != nil {
		return providers.NewError(Name, "request_failed", err.Error(), providers.FailurePermanent, 0, err)
	}

	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	// The API key never appears in logs: it is only ever set here.
	req.Header.Set("Authorization", "Bearer "+c.cfg.APIKey)

	resp, err := c.http.Do(req)
	if err != nil {
		// A transport failure is transient by definition: the request may
		// well have reached Lipila, so the payment is not marked failed.
		return providers.NewError(Name, "network_error", err.Error(), providers.FailureTransient, 0, err)
	}
	defer func() {
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
	}()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return providers.NewError(Name, "response_read_failed", err.Error(), providers.FailureTransient, resp.StatusCode, err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return c.classifyHTTPError(resp.StatusCode, raw)
	}

	if out == nil {
		return nil
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return providers.NewError(Name, "response_decoding_failed", err.Error(), providers.FailureUnknown, resp.StatusCode, err)
	}
	return nil
}

// classifyHTTPError turns a non-2xx response into a classified provider error.
//
// The classification decides whether the payment is retried, so it is
// deliberately conservative: anything ambiguous is retryable rather than
// declared a permanent failure (DOCUMENTATION section 19).
func (c *Client) classifyHTTPError(status int, raw []byte) error {
	var body errorResponse
	_ = json.Unmarshal(raw, &body)

	code := body.Code
	if code == "" {
		code = fmt.Sprintf("http_%d", status)
	}
	message := body.Message
	if message == "" {
		message = body.Error
	}
	if message == "" {
		message = http.StatusText(status)
	}

	class := providers.FailureUnknown
	switch {
	case status == http.StatusTooManyRequests, status >= 500:
		// Rate limiting and provider-side failures resolve on their own.
		class = providers.FailureTransient
	case status == http.StatusRequestTimeout:
		class = providers.FailureTransient
	case status == http.StatusUnauthorized, status == http.StatusForbidden:
		// Our credentials are wrong; retrying with the same ones cannot help.
		class = providers.FailurePermanent
	case status == http.StatusBadRequest, status == http.StatusUnprocessableEntity,
		status == http.StatusNotFound, status == http.StatusConflict:
		class = providers.FailurePermanent
	}

	return providers.NewError(Name, code, message, class, status, nil)
}
