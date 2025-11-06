package interpix

import (
	"errors"
	"testing"
)

func TestAPIError_Error(t *testing.T) {
	tests := []struct {
		name    string
		apiErr  *APIError
		wantStr string
	}{
		{
			name: "with request ID",
			apiErr: &APIError{
				StatusCode: 400,
				Message:    "Invalid request",
				Code:       "ERR001",
				RequestID:  "req-123",
			},
			wantStr: "API error [400] (request: req-123): Invalid request (code: ERR001)",
		},
		{
			name: "without request ID",
			apiErr: &APIError{
				StatusCode: 500,
				Message:    "Internal error",
				Code:       "ERR500",
			},
			wantStr: "API error [500]: Internal error (code: ERR500)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.apiErr.Error(); got != tt.wantStr {
				t.Errorf("APIError.Error() = %v, want %v", got, tt.wantStr)
			}
		})
	}
}

func TestAPIError_Is(t *testing.T) {
	tests := []struct {
		name   string
		apiErr *APIError
		target error
		want   bool
	}{
		{
			name:   "401 is unauthorized",
			apiErr: &APIError{StatusCode: 401},
			target: ErrUnauthorized,
			want:   true,
		},
		{
			name:   "403 is unauthorized",
			apiErr: &APIError{StatusCode: 403},
			target: ErrUnauthorized,
			want:   true,
		},
		{
			name:   "404 is not found",
			apiErr: &APIError{StatusCode: 404},
			target: ErrNotFound,
			want:   true,
		},
		{
			name:   "429 is rate limited",
			apiErr: &APIError{StatusCode: 429},
			target: ErrRateLimited,
			want:   true,
		},
		{
			name:   "500 is server error",
			apiErr: &APIError{StatusCode: 500},
			target: ErrServerError,
			want:   true,
		},
		{
			name:   "400 is invalid request",
			apiErr: &APIError{StatusCode: 400},
			target: ErrInvalidRequest,
			want:   true,
		},
		{
			name:   "200 is not an error",
			apiErr: &APIError{StatusCode: 200},
			target: ErrServerError,
			want:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := errors.Is(tt.apiErr, tt.target); got != tt.want {
				t.Errorf("errors.Is() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestErrInvalidConfig_Error(t *testing.T) {
	err := ErrInvalidConfig{
		Field:   "ClientID",
		Message: "client ID is required",
	}

	want := "invalid configuration: ClientID - client ID is required"
	if got := err.Error(); got != want {
		t.Errorf("ErrInvalidConfig.Error() = %v, want %v", got, want)
	}
}

func TestRetryError_Is(t *testing.T) {
	baseErr := errors.New("network error")
	retryErr := &RetryError{
		Attempts: 3,
		LastErr:  baseErr,
	}

	if !errors.Is(retryErr, ErrRetryExhausted) {
		t.Error("RetryError should match ErrRetryExhausted")
	}

	if !errors.Is(retryErr, baseErr) {
		t.Error("RetryError should match wrapped error")
	}
}
