package domain

import "errors"

// Domain sentinel errors are mapped to HTTP API errors by the centralized
// API error handler.
var (
	ErrValidation          = errors.New("validation error")
	ErrSlotOutOfWindow     = errors.New("slot out of window")
	ErrMeetingTypeNotFound = errors.New("meeting type not found")
	ErrSlotTaken           = errors.New("slot taken")
)

// ValidationError is a validation failure with a user-facing message.
type ValidationError struct {
	Message string
}

// Error returns the user-facing validation message.
func (e *ValidationError) Error() string {
	return e.Message
}

// Unwrap allows matching validation errors with errors.Is(err, ErrValidation).
func (e *ValidationError) Unwrap() error {
	return ErrValidation
}

// NewValidationError creates a validation error with a user-facing message.
func NewValidationError(message string) error {
	return &ValidationError{Message: message}
}
