// Package domain holds entities and interfaces only. It must not import
// gin, SQL drivers or whatsmeow.
package domain

import "errors"

var (
	ErrNotFound     = errors.New("not found")
	ErrUnauthorized = errors.New("unauthorized")
	ErrForbidden    = errors.New("forbidden")
	ErrConflict     = errors.New("conflict")
	ErrValidation   = errors.New("validation failed")
)

// ValidationError carries a user-facing message and wraps ErrValidation.
type ValidationError struct{ Msg string }

func (e ValidationError) Error() string { return e.Msg }
func (e ValidationError) Unwrap() error { return ErrValidation }

func Invalid(msg string) error { return ValidationError{Msg: msg} }
