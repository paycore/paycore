// Package apperr defines the error vocabulary shared by every bounded context.
//
// Domain and service code returns these errors; the HTTP and job adapters map
// them onto status codes and retry decisions. Adapters never leak provider or
// driver errors to callers verbatim.
package apperr

import (
	"errors"
	"fmt"
)

// Kind classifies an error for transport mapping and retry policy.
type Kind string

const (
	KindInvalidRequest Kind = "invalid_request"
	KindNotFound       Kind = "not_found"
	KindConflict       Kind = "conflict"
	KindUnauthorized   Kind = "unauthorized"
	KindForbidden      Kind = "forbidden"
	KindRateLimited    Kind = "rate_limited"
	KindProvider       Kind = "provider_error"
	KindUnavailable    Kind = "unavailable"
	KindInternal       Kind = "internal"
)

// Error is a domain error carrying a stable machine-readable code.
type Error struct {
	Kind Kind
	// Code is the stable identifier clients may branch on,
	// e.g. "subscription_invalid_transition".
	Code    string
	Message string
	// Details carries safe, non-sensitive context for the caller.
	Details map[string]any
	err     error
}

func (e *Error) Error() string {
	if e.err != nil {
		return fmt.Sprintf("%s: %s: %v", e.Code, e.Message, e.err)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func (e *Error) Unwrap() error { return e.err }

// Retryable reports whether retrying the same operation could succeed.
func (e *Error) Retryable() bool {
	switch e.Kind {
	case KindUnavailable, KindRateLimited, KindProvider, KindInternal:
		return true
	default:
		return false
	}
}

func newErr(kind Kind, code, msg string, cause error) *Error {
	return &Error{Kind: kind, Code: code, Message: msg, err: cause}
}

func Invalid(code, msg string) *Error      { return newErr(KindInvalidRequest, code, msg, nil) }
func NotFound(code, msg string) *Error     { return newErr(KindNotFound, code, msg, nil) }
func Conflict(code, msg string) *Error     { return newErr(KindConflict, code, msg, nil) }
func Unauthorized(code, msg string) *Error { return newErr(KindUnauthorized, code, msg, nil) }
func Forbidden(code, msg string) *Error    { return newErr(KindForbidden, code, msg, nil) }
func RateLimited(code, msg string) *Error  { return newErr(KindRateLimited, code, msg, nil) }

func Provider(code, msg string, cause error) *Error {
	return newErr(KindProvider, code, msg, cause)
}

func Unavailable(code, msg string, cause error) *Error {
	return newErr(KindUnavailable, code, msg, cause)
}

func Internal(code, msg string, cause error) *Error {
	return newErr(KindInternal, code, msg, cause)
}

// WithDetails attaches non-sensitive context. Never put credentials, tokens or
// full payment instrument data here: details are returned to clients.
func (e *Error) WithDetails(d map[string]any) *Error {
	e.Details = d
	return e
}

// KindOf reports the Kind of err, defaulting to KindInternal.
func KindOf(err error) Kind {
	var appErr *Error
	if errors.As(err, &appErr) {
		return appErr.Kind
	}
	return KindInternal
}

// IsRetryable reports whether err is worth retrying. Unknown errors are
// treated as retryable: a payment platform prefers a duplicate-safe retry over
// silently dropping work.
func IsRetryable(err error) bool {
	var appErr *Error
	if errors.As(err, &appErr) {
		return appErr.Retryable()
	}
	return err != nil
}
