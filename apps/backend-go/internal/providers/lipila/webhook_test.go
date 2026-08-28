package lipila_test

import (
	"context"
	"errors"
	"testing"

	"github.com/paycore/paycore/apps/backend-go/internal/providers"
	"github.com/paycore/paycore/apps/backend-go/internal/providers/lipila"
)

const secret = "whsec_test_secret"

func newProvider() *lipila.Provider {
	return lipila.NewProvider(lipila.Config{
		BaseURL:       "https://lipila.test",
		APIKey:        "key",
		WebhookSecret: secret,
	})
}

func TestVerifyWebhookAcceptsAValidSignature(t *testing.T) {
	p := newProvider()
	payload := []byte(`{"event_id":"evt_1","transaction_id":"tx_1","status":"SUCCESS"}`)

	if err := p.VerifyWebhook(context.Background(), payload, lipila.SignPayload(secret, payload)); err != nil {
		t.Fatalf("VerifyWebhook: %v", err)
	}
	// The prefixed form providers commonly send must work too.
	if err := p.VerifyWebhook(context.Background(), payload, "sha256="+lipila.SignPayload(secret, payload)); err != nil {
		t.Fatalf("VerifyWebhook with a sha256= prefix: %v", err)
	}
}

func TestVerifyWebhookRejectsTampering(t *testing.T) {
	p := newProvider()
	payload := []byte(`{"event_id":"evt_1","transaction_id":"tx_1","status":"FAILED"}`)
	signature := lipila.SignPayload(secret, payload)

	// The signature covers the body, so flipping the status invalidates it.
	tampered := []byte(`{"event_id":"evt_1","transaction_id":"tx_1","status":"SUCCESS"}`)
	if err := p.VerifyWebhook(context.Background(), tampered, signature); err == nil {
		t.Fatal("a tampered payload must be rejected")
	}
}

func TestVerifyWebhookFailsClosed(t *testing.T) {
	payload := []byte(`{"event_id":"evt_1"}`)

	t.Run("no signature", func(t *testing.T) {
		if err := newProvider().VerifyWebhook(context.Background(), payload, ""); err == nil {
			t.Fatal("an unsigned callback must be rejected")
		}
	})

	t.Run("no configured secret", func(t *testing.T) {
		p := lipila.NewProvider(lipila.Config{BaseURL: "https://lipila.test"})
		if err := p.VerifyWebhook(context.Background(), payload, "deadbeef"); err == nil {
			t.Fatal("without a configured secret every callback must be rejected")
		}
	})

	t.Run("malformed signature", func(t *testing.T) {
		if err := newProvider().VerifyWebhook(context.Background(), payload, "not-hex!"); err == nil {
			t.Fatal("a malformed signature must be rejected")
		}
	})
}

func TestParseWebhookRequiresAnEventID(t *testing.T) {
	p := newProvider()

	_, err := p.ParseWebhook(context.Background(), []byte(`{"transaction_id":"tx_1","status":"SUCCESS"}`))
	if err == nil {
		t.Fatal("a callback without event_id cannot be deduplicated and must be rejected")
	}

	var provErr *providers.Error
	if !errors.As(err, &provErr) || provErr.Code != "webhook_event_id_missing" {
		t.Fatalf("error = %v, want a classified webhook_event_id_missing provider error", err)
	}
}

func TestParseWebhookMapsStatuses(t *testing.T) {
	p := newProvider()

	tests := map[string]providers.Status{
		"SUCCESS":    providers.StatusSucceeded,
		"COMPLETED":  providers.StatusSucceeded,
		"FAILED":     providers.StatusFailed,
		"PROCESSING": providers.StatusProcessing,
		"PENDING":    providers.StatusPending,
		"EXPIRED":    providers.StatusExpired,
		// An unfamiliar status must never be read as a failure.
		"SOMETHING_NEW": providers.StatusUnknown,
	}

	for lipilaStatus, want := range tests {
		payload := []byte(`{"event_id":"evt_1","transaction_id":"tx_1","status":"` + lipilaStatus + `"}`)
		event, err := p.ParseWebhook(context.Background(), payload)
		if err != nil {
			t.Fatalf("ParseWebhook(%s): %v", lipilaStatus, err)
		}
		if event.Status != want {
			t.Errorf("status %s mapped to %s, want %s", lipilaStatus, event.Status, want)
		}
	}
}

func TestClassifyFailureDrivesRetryPolicy(t *testing.T) {
	if got := lipila.ClassifyFailure("INVALID_PHONE_NUMBER"); got != providers.FailurePermanent {
		t.Errorf("INVALID_PHONE_NUMBER = %s, want PERMANENT", got)
	}
	if got := lipila.ClassifyFailure("TIMEOUT"); got != providers.FailureTransient {
		t.Errorf("TIMEOUT = %s, want TRANSIENT", got)
	}
	if got := lipila.ClassifyFailure("SOMETHING_ELSE"); got != providers.FailureUnknown {
		t.Errorf("an unrecognised code = %s, want UNKNOWN", got)
	}
}
