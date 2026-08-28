// Package logging provides the structured JSON logger used by every process.
//
// Two rules matter here (DOCUMENTATION section 27): logs are structured JSON in
// production, and secrets never reach them. The ReplaceAttr hook below drops
// known-sensitive keys defensively — the primary defence is still not passing
// them in.
package logging

import (
	"context"
	"log/slog"
	"os"
	"strings"
)

// Context keys for the correlation attributes attached to every log line.
type ctxKey string

const (
	ctxKeyRequestID     ctxKey = "request_id"
	ctxKeyCorrelationID ctxKey = "correlation_id"
)

// sensitiveKeys are scrubbed from log output wherever they appear.
var sensitiveKeys = map[string]struct{}{
	"password":       {},
	"secret":         {},
	"api_key":        {},
	"apikey":         {},
	"authorization":  {},
	"token":          {},
	"access_token":   {},
	"refresh_token":  {},
	"private_key":    {},
	"webhook_secret": {},
	"signature":      {},
	"card_number":    {},
	"pan":            {},
	"cvv":            {},
	"pin":            {},
}

// Options configures the root logger.
type Options struct {
	Level string
	// JSON selects the production handler. Text is easier to read locally.
	JSON        bool
	ServiceName string
	Version     string
	Environment string
}

// New builds the root logger.
func New(opts Options) *slog.Logger {
	handlerOpts := &slog.HandlerOptions{
		Level:       parseLevel(opts.Level),
		AddSource:   parseLevel(opts.Level) == slog.LevelDebug,
		ReplaceAttr: redact,
	}

	var handler slog.Handler
	if opts.JSON {
		handler = slog.NewJSONHandler(os.Stdout, handlerOpts)
	} else {
		handler = slog.NewTextHandler(os.Stdout, handlerOpts)
	}

	return slog.New(handler).With(
		slog.String("service", opts.ServiceName),
		slog.String("version", opts.Version),
		slog.String("env", opts.Environment),
	)
}

func parseLevel(level string) slog.Level {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

func redact(_ []string, a slog.Attr) slog.Attr {
	if _, sensitive := sensitiveKeys[strings.ToLower(a.Key)]; sensitive {
		return slog.String(a.Key, "[REDACTED]")
	}
	return a
}

// WithRequestID returns a context carrying the request identifier.
func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, ctxKeyRequestID, id)
}

// WithCorrelationID returns a context carrying the correlation identifier,
// which follows a business operation across services, jobs and events.
func WithCorrelationID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, ctxKeyCorrelationID, id)
}

// RequestID returns the request identifier carried by ctx, if any.
func RequestID(ctx context.Context) string { return stringValue(ctx, ctxKeyRequestID) }

// CorrelationID returns the correlation identifier carried by ctx, if any.
func CorrelationID(ctx context.Context) string { return stringValue(ctx, ctxKeyCorrelationID) }

func stringValue(ctx context.Context, key ctxKey) string {
	if v, ok := ctx.Value(key).(string); ok {
		return v
	}
	return ""
}

// FromContext returns logger decorated with whatever correlation attributes
// ctx carries, so every line can be tied back to one request or job.
func FromContext(ctx context.Context, logger *slog.Logger) *slog.Logger {
	if logger == nil {
		logger = slog.Default()
	}
	attrs := make([]any, 0, 4)
	if id := RequestID(ctx); id != "" {
		attrs = append(attrs, slog.String("request_id", id))
	}
	if id := CorrelationID(ctx); id != "" {
		attrs = append(attrs, slog.String("correlation_id", id))
	}
	if len(attrs) == 0 {
		return logger
	}
	return logger.With(attrs...)
}
