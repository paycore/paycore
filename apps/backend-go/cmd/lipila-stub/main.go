// Command lipila-stub is a local stand-in for the Lipila API.
//
// It exists so the whole payment lifecycle can be exercised before there are
// real provider credentials: it accepts collections, then calls the service's
// webhook back with a signed result, exactly as Lipila would. Point the
// service at it with LIPILA_BASE_URL and nothing else changes — the real
// adapter, the signature check and the webhook path are all still used.
//
//	make run-stub
//
// Outcomes are chosen by the amount, so a test can ask for a failure:
//
//	ends in 99   the collection fails transiently, and is retried
//	ends in 98   the collection fails permanently, and is not retried
//	ends in 97   the collection is never confirmed, for reconciliation
//	anything else succeeds after STUB_CONFIRM_DELAY
//
// This is a development tool. It holds everything in memory and is not built
// into any production image.
package main

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"
)

type transaction struct {
	ID          string
	Reference   string
	Amount      int64
	Currency    string
	Status      string
	FailureCode string
	CallbackURL string
	CompletedAt *time.Time
}

type stub struct {
	mu           sync.Mutex
	transactions map[string]*transaction

	secret       string
	confirmDelay time.Duration
	logger       *slog.Logger
	client       *http.Client
}

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	port := envString("STUB_PORT", "9095")
	secret := envString("LIPILA_WEBHOOK_SECRET", envString("LIPILA_SECRET", ""))
	if secret == "" {
		logger.Error("LIPILA_WEBHOOK_SECRET is required so the stub can sign webhooks the service will accept")
		os.Exit(1)
	}

	delay, err := time.ParseDuration(envString("STUB_CONFIRM_DELAY", "2s"))
	if err != nil {
		logger.Error("STUB_CONFIRM_DELAY is not a duration", slog.String("error", err.Error()))
		os.Exit(1)
	}

	s := &stub{
		transactions: map[string]*transaction{},
		secret:       secret,
		confirmDelay: delay,
		logger:       logger,
		client:       &http.Client{Timeout: 10 * time.Second},
	}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/collections", s.createCollection)
	mux.HandleFunc("GET /v1/transactions/{reference}", s.getTransaction)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		logger.Info("lipila stub listening",
			slog.String("addr", server.Addr),
			slog.Duration("confirm_delay", delay),
		)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("stub failed", slog.String("error", err.Error()))
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = server.Shutdown(shutdownCtx)
}

type collectionRequest struct {
	Amount      int64             `json:"amount"`
	Currency    string            `json:"currency"`
	PhoneNumber string            `json:"phone_number"`
	Email       string            `json:"email"`
	FullName    string            `json:"full_name"`
	Reference   string            `json:"reference"`
	Description string            `json:"description"`
	CallbackURL string            `json:"callback_url"`
	Metadata    map[string]string `json:"metadata"`
}

func (s *stub) createCollection(w http.ResponseWriter, r *http.Request) {
	var req collectionRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"code": "invalid_request", "message": "body is not valid JSON",
		})
		return
	}
	if req.Reference == "" || req.Amount <= 0 || req.Currency == "" {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{
			"code": "invalid_request", "message": "reference, amount and currency are required",
		})
		return
	}

	tx := &transaction{
		ID:          fmt.Sprintf("lpl_%d%04d", time.Now().UnixMilli(), rand.IntN(10000)),
		Reference:   req.Reference,
		Amount:      req.Amount,
		Currency:    strings.ToUpper(req.Currency),
		Status:      "PROCESSING",
		CallbackURL: req.CallbackURL,
	}

	s.mu.Lock()
	s.transactions[tx.ID] = tx
	s.mu.Unlock()

	s.logger.Info("collection accepted",
		slog.String("transaction_id", tx.ID),
		slog.String("reference", tx.Reference),
		slog.Int64("amount", tx.Amount),
		slog.String("currency", tx.Currency),
	)

	// The customer confirms on their handset out of band, so the outcome
	// arrives later, by webhook — the same shape as production.
	go s.settle(tx)

	writeJSON(w, http.StatusOK, map[string]any{
		"transaction_id": tx.ID,
		"reference":      tx.Reference,
		"status":         tx.Status,
		"message":        "collection request sent to the customer",
	})
}

func (s *stub) getTransaction(w http.ResponseWriter, r *http.Request) {
	reference := r.PathValue("reference")

	s.mu.Lock()
	tx, ok := s.transactions[reference]
	if !ok {
		// The service falls back to its own payment id when the provider has
		// not issued a reference yet, so look that up too.
		for _, candidate := range s.transactions {
			if candidate.Reference == reference {
				tx, ok = candidate, true
				break
			}
		}
	}
	s.mu.Unlock()

	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{
			"code": "not_found", "message": "no such transaction",
		})
		return
	}

	body := map[string]any{
		"transaction_id": tx.ID,
		"reference":      tx.Reference,
		"status":         tx.Status,
		"amount":         tx.Amount,
		"currency":       tx.Currency,
	}
	if tx.FailureCode != "" {
		body["failure_code"] = tx.FailureCode
		body["failure_message"] = "the stub was asked to fail this amount"
	}
	if tx.CompletedAt != nil {
		body["completed_at"] = tx.CompletedAt.Format(time.RFC3339)
	}
	writeJSON(w, http.StatusOK, body)
}

// settle decides the outcome and delivers it by webhook.
func (s *stub) settle(tx *transaction) {
	time.Sleep(s.confirmDelay)

	status, failureCode := outcomeFor(tx.Amount)
	if status == "" {
		// Deliberately left in flight: this is the case reconciliation exists
		// for, so no webhook is sent at all.
		s.logger.Warn("leaving transaction unconfirmed on purpose",
			slog.String("transaction_id", tx.ID))
		return
	}

	completedAt := time.Now().UTC()

	s.mu.Lock()
	tx.Status = status
	tx.FailureCode = failureCode
	tx.CompletedAt = &completedAt
	callbackURL := tx.CallbackURL
	s.mu.Unlock()

	if callbackURL == "" {
		s.logger.Warn("no callback_url on the collection, so no webhook was sent",
			slog.String("transaction_id", tx.ID))
		return
	}

	payload, err := json.Marshal(map[string]any{
		"event_id":        fmt.Sprintf("evt_%s_%s", tx.ID, strings.ToLower(status)),
		"event_type":      "collection." + strings.ToLower(status),
		"transaction_id":  tx.ID,
		"reference":       tx.Reference,
		"status":          status,
		"amount":          tx.Amount,
		"currency":        tx.Currency,
		"failure_code":    failureCode,
		"failure_message": failureMessage(failureCode),
		"timestamp":       completedAt.Format(time.RFC3339),
	})
	if err != nil {
		s.logger.Error("could not encode the webhook", slog.String("error", err.Error()))
		return
	}

	req, err := http.NewRequest(http.MethodPost, callbackURL, bytes.NewReader(payload))
	if err != nil {
		s.logger.Error("could not build the webhook request", slog.String("error", err.Error()))
		return
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Lipila-Signature", sign(s.secret, payload))

	resp, err := s.client.Do(req)
	if err != nil {
		s.logger.Error("webhook delivery failed",
			slog.String("transaction_id", tx.ID),
			slog.String("error", err.Error()),
		)
		return
	}
	defer resp.Body.Close()

	s.logger.Info("webhook delivered",
		slog.String("transaction_id", tx.ID),
		slog.String("status", status),
		slog.Int("response", resp.StatusCode),
	)
}

// outcomeFor maps the amount onto an outcome, so a caller can ask for a
// failure without any extra configuration. An empty status means the
// transaction is never confirmed.
func outcomeFor(amountMinor int64) (status, failureCode string) {
	switch amountMinor % 100 {
	case 99:
		return "FAILED", "TEMPORARY_FAILURE"
	case 98:
		return "FAILED", "INVALID_PHONE_NUMBER"
	case 97:
		return "", ""
	default:
		return "SUCCESS", ""
	}
}

func failureMessage(code string) string {
	switch code {
	case "TEMPORARY_FAILURE":
		return "the provider was briefly unavailable"
	case "INVALID_PHONE_NUMBER":
		return "the customer's number is not a valid mobile money account"
	default:
		return ""
	}
}

// sign produces the HMAC-SHA256 signature the service verifies.
func sign(secret string, payload []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(payload)
	return hex.EncodeToString(mac.Sum(nil))
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func envString(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}
