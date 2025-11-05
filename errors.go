package interpix

import (
	"errors"
	"fmt"
)

// Common errors
var (
	// ErrUnauthorized indicates authentication failure
	ErrUnauthorized = errors.New("unauthorized: invalid credentials or token")
	// ErrInvalidRequest indicates the request parameters are invalid
	ErrInvalidRequest = errors.New("invalid request parameters")
	// ErrNotFound indicates the requested resource was not found
	ErrNotFound = errors.New("resource not found")
	// ErrRateLimited indicates too many requests have been made
	ErrRateLimited = errors.New("rate limit exceeded")
	// ErrServerError indicates a server-side error
	ErrServerError = errors.New("internal server error")
	// ErrTimeout indicates the request timed out
	ErrTimeout = errors.New("request timeout")
	// ErrRetryExhausted indicates all retry attempts have been exhausted
	ErrRetryExhausted = errors.New("maximum retry attempts exhausted")
	// ErrInvalidCertificate indicates certificate loading or validation failed
	ErrInvalidCertificate = errors.New("invalid certificate or private key")
)

// APIError represents an error returned by the Inter API
type APIError struct {
	// StatusCode is the HTTP status code
	StatusCode int
	// Message is a human-readable error message
	Message string
	// Code is the API-specific error code
	Code string
	// RequestID is the request identifier for debugging
	RequestID string
	// Err is the underlying error, if any
	Err error
}

// Error implements the error interface
func (e *APIError) Error() string {
	if e.RequestID != "" {
		return fmt.Sprintf("API error [%d] (request: %s): %s (code: %s)", e.StatusCode, e.RequestID, e.Message, e.Code)
	}
	return fmt.Sprintf("API error [%d]: %s (code: %s)", e.StatusCode, e.Message, e.Code)
}

// Unwrap returns the underlying error
func (e *APIError) Unwrap() error {
	return e.Err
}

// Is implements error comparison for errors.Is
func (e *APIError) Is(target error) bool {
	if e.Err != nil && errors.Is(e.Err, target) {
		return true
	}

	// Match based on status code ranges
	switch target {
	case ErrUnauthorized:
		return e.StatusCode == 401 || e.StatusCode == 403
	case ErrNotFound:
		return e.StatusCode == 404
	case ErrInvalidRequest:
		return e.StatusCode >= 400 && e.StatusCode < 500
	case ErrRateLimited:
		return e.StatusCode == 429
	case ErrServerError:
		return e.StatusCode >= 500
	}

	return false
}

// NewAPIError creates a new APIError
func NewAPIError(statusCode int, message, code, requestID string) *APIError {
	return &APIError{
		StatusCode: statusCode,
		Message:    message,
		Code:       code,
		RequestID:  requestID,
	}
}

// ErrInvalidConfig represents a configuration validation error
type ErrInvalidConfig struct {
	// Field is the name of the invalid configuration field
	Field string
	// Message describes why the configuration is invalid
	Message string
}

// Error implements the error interface
func (e ErrInvalidConfig) Error() string {
	return fmt.Sprintf("invalid configuration: %s - %s", e.Field, e.Message)
}

// RetryError wraps an error that occurred during retry attempts
type RetryError struct {
	// Attempts is the number of attempts made
	Attempts int
	// LastErr is the last error encountered
	LastErr error
}

// Error implements the error interface
func (e *RetryError) Error() string {
	return fmt.Sprintf("retry failed after %d attempts: %v", e.Attempts, e.LastErr)
}

// Unwrap returns the last error
func (e *RetryError) Unwrap() error {
	return e.LastErr
}

// Is implements error comparison
func (e *RetryError) Is(target error) bool {
	if target == ErrRetryExhausted {
		return true
	}
	return errors.Is(e.LastErr, target)
}
