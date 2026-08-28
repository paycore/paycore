package lipila

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"strings"
	"time"

	"github.com/paycore/paycore/apps/backend-go/internal/providers"
)

// webhookPayload is the callback Lipila posts.
type webhookPayload struct {
	EventID       string `json:"event_id"`
	EventType     string `json:"event_type"`
	TransactionID string `json:"transaction_id"`
	Reference     string `json:"reference"`
	Status        string `json:"status"`
	// Amount is in minor units.
	Amount         int64          `json:"amount"`
	Currency       string         `json:"currency"`
	FailureCode    string         `json:"failure_code"`
	FailureMessage string         `json:"failure_message"`
	Timestamp      string         `json:"timestamp"`
	Data           map[string]any `json:"data"`
}

// VerifyWebhook authenticates a callback with an HMAC-SHA256 signature over
// the raw request body.
//
// Verification fails closed: an unsigned or unparsable signature is rejected,
// and no signing secret means every webhook is rejected rather than trusted.
// The comparison is constant time so a caller cannot brute-force the digest
// (DOCUMENTATION section 11).
func (p *Provider) VerifyWebhook(_ context.Context, payload []byte, signature string) error {
	secret := p.cfg.WebhookSecret
	if secret == "" {
		secret = p.cfg.Secret
	}
	if secret == "" {
		return providers.NewError(Name, "webhook_secret_missing",
			"No webhook secret is configured; refusing to trust the callback.",
			providers.FailurePermanent, 0, nil)
	}
	if signature == "" {
		return providers.NewError(Name, "webhook_signature_missing",
			"The callback carried no signature.", providers.FailurePermanent, 0, nil)
	}

	// Accept both a bare hex digest and a prefixed form such as "sha256=...".
	if _, rest, found := strings.Cut(signature, "="); found {
		signature = rest
	}
	provided, err := hex.DecodeString(strings.TrimSpace(signature))
	if err != nil {
		return providers.NewError(Name, "webhook_signature_malformed",
			"The callback signature is not valid hex.", providers.FailurePermanent, 0, err)
	}

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(payload)
	expected := mac.Sum(nil)

	if subtle.ConstantTimeCompare(provided, expected) != 1 {
		return providers.NewError(Name, "webhook_signature_invalid",
			"The callback signature did not match.", providers.FailurePermanent, 0, nil)
	}
	return nil
}

// ParseWebhook turns a verified payload into a neutral event.
func (p *Provider) ParseWebhook(_ context.Context, payload []byte) (providers.WebhookEvent, error) {
	var body webhookPayload
	if err := json.Unmarshal(payload, &body); err != nil {
		return providers.WebhookEvent{}, providers.NewError(Name, "webhook_payload_invalid",
			"The callback body is not valid JSON.", providers.FailurePermanent, 0, err)
	}

	// Without an event identifier the delivery cannot be deduplicated, and
	// processing it twice could double-apply its effects.
	if body.EventID == "" {
		return providers.WebhookEvent{}, providers.NewError(Name, "webhook_event_id_missing",
			"The callback carried no event_id.", providers.FailurePermanent, 0, nil)
	}
	if body.TransactionID == "" && body.Reference == "" {
		return providers.WebhookEvent{}, providers.NewError(Name, "webhook_reference_missing",
			"The callback identified no transaction.", providers.FailurePermanent, 0, nil)
	}

	occurredAt := time.Now().UTC()
	if body.Timestamp != "" {
		if parsed, err := time.Parse(time.RFC3339, body.Timestamp); err == nil {
			occurredAt = parsed.UTC()
		}
	}

	return providers.WebhookEvent{
		ProviderEventID:   body.EventID,
		EventType:         body.EventType,
		ProviderReference: body.TransactionID,
		Reference:         body.Reference,
		Status:            mapStatus(body.Status),
		AmountMinor:       body.Amount,
		Currency:          body.Currency,
		FailureCode:       body.FailureCode,
		FailureMessage:    body.FailureMessage,
		OccurredAt:        occurredAt,
		Raw:               payload,
	}, nil
}

// SignPayload produces the signature Lipila would send for payload. It exists
// for tests and for verifying a webhook endpoint end to end.
func SignPayload(secret string, payload []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(payload)
	return hex.EncodeToString(mac.Sum(nil))
}
