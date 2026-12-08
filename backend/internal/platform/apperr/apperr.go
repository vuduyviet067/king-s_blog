// Package apperr defines the domain error kinds shared by every module.
//
// Modules wrap these sentinels (fmt.Errorf("load post: %w", apperr.ErrNotFound)) or
// build an *Error with a specific machine code. The HTTP layer maps them to status codes
// in exactly one place (platform/httpx).
package apperr

import (
	"errors"
	"fmt"
)

// Sentinel kinds. Compare with errors.Is.
var (
	ErrNotFound     = errors.New("not found")
	ErrConflict     = errors.New("conflict")
	ErrValidation   = errors.New("validation failed")
	ErrUnauthorized = errors.New("unauthorized")
	ErrForbidden    = errors.New("forbidden")
)

// Error carries a machine-readable code and optional field details on top of a kind.
type Error struct {
	Kind    error             // one of the sentinels above
	Code    string            // e.g. "post_slug_taken"; defaults to the kind's code
	Message string            // safe to show to end users
	Details map[string]string // optional, e.g. field -> reason
}

func (e *Error) Error() string {
	if e.Message != "" {
		return e.Message
	}
	return e.Kind.Error()
}

// Unwrap lets errors.Is(err, apperr.ErrNotFound) work on *Error values.
func (e *Error) Unwrap() error { return e.Kind }

// New builds an *Error of the given kind.
func New(kind error, code, message string) *Error {
	return &Error{Kind: kind, Code: code, Message: message}
}

// Validation builds a validation error with per-field details.
func Validation(message string, details map[string]string) *Error {
	return &Error{Kind: ErrValidation, Code: "validation_failed", Message: message, Details: details}
}

// NotFoundf builds a not-found error with a formatted message.
func NotFoundf(format string, args ...any) *Error {
	return &Error{Kind: ErrNotFound, Code: "not_found", Message: fmt.Sprintf(format, args...)}
}
