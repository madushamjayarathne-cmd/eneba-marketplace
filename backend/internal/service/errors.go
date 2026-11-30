// Package service holds business rules. It depends on no HTTP or SQL types.
package service

import (
	"errors"
	"fmt"
	"strings"
)

var (
	ErrNotFound     = errors.New("not found")
	ErrInvalidInput = errors.New("invalid input")

	ErrUnauthorized        = errors.New("authentication required")
	ErrInvalidCredentials  = errors.New("invalid email or password")
	ErrEmailTaken          = errors.New("email already registered")
	ErrInsufficientStock   = errors.New("not enough digital keys available")
	ErrPaymentDeclined     = errors.New("payment declined")
	ErrIdempotencyConflict = errors.New("idempotency key was already used for a different request")
)

// ValidationError lists every invalid field so clients can fix them in one round trip.
type ValidationError struct {
	Fields map[string]string
}

func (e *ValidationError) Error() string {
	parts := make([]string, 0, len(e.Fields))
	for field, msg := range e.Fields {
		parts = append(parts, fmt.Sprintf("%s: %s", field, msg))
	}
	return "invalid input: " + strings.Join(parts, "; ")
}

func (e *ValidationError) Unwrap() error { return ErrInvalidInput }

func newValidationError() *ValidationError {
	return &ValidationError{Fields: map[string]string{}}
}
