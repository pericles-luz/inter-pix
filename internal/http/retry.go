package http

import (
	"context"
	"fmt"
	"math/rand"
	"net/http"
	"time"
)

// RetryStrategy defines the retry behavior for HTTP requests
type RetryStrategy struct {
	maxRetries  int
	minDelay    time.Duration
	maxDelay    time.Duration
	shouldRetry func(*http.Response, error) bool
}

// NewRetryStrategy creates a new retry strategy
func NewRetryStrategy(maxRetries int, minDelay, maxDelay time.Duration) *RetryStrategy {
	return &RetryStrategy{
		maxRetries:  maxRetries,
		minDelay:    minDelay,
		maxDelay:    maxDelay,
		shouldRetry: defaultShouldRetry,
	}
}

// defaultShouldRetry determines if a request should be retried based on the response or error
func defaultShouldRetry(resp *http.Response, err error) bool {
	// Retry on network errors
	if err != nil {
		return true
	}

	// Retry on 5xx server errors
	if resp.StatusCode >= 500 {
		return true
	}

	// Retry on 429 Too Many Requests
	if resp.StatusCode == 429 {
		return true
	}

	// Don't retry on other status codes
	return false
}

// Execute executes a function with retry logic
func (r *RetryStrategy) Execute(ctx context.Context, fn func() (*http.Response, error)) (*http.Response, error) {
	var lastErr error
	var resp *http.Response

	for attempt := 0; attempt <= r.maxRetries; attempt++ {
		// Execute the function
		resp, lastErr = fn()

		// Check if we should retry
		if !r.shouldRetry(resp, lastErr) {
			// Success or non-retryable error
			return resp, lastErr
		}

		// Don't wait after the last attempt
		if attempt == r.maxRetries {
			break
		}

		// Calculate random delay between minDelay and maxDelay
		delay := randomDelay(r.minDelay, r.maxDelay)

		// Wait before retrying, respecting context cancellation
		select {
		case <-ctx.Done():
			// Context cancelled, return the context error
			if resp != nil && resp.Body != nil {
				resp.Body.Close()
			}
			return nil, ctx.Err()
		case <-time.After(delay):
			// Continue to next attempt
		}

		// Close the response body if it exists before retrying
		if resp != nil && resp.Body != nil {
			resp.Body.Close()
		}
	}

	// All retries exhausted
	return resp, fmt.Errorf("retry failed after %d attempts: %w", r.maxRetries+1, lastErr)
}

// randomDelay generates a random delay between min and max duration
func randomDelay(min, max time.Duration) time.Duration {
	if min >= max {
		return min
	}
	delta := max - min
	return min + time.Duration(rand.Int63n(int64(delta)))
}

// IsRetryable checks if an HTTP method is safe to retry (idempotent)
func IsRetryable(method string) bool {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodOptions, http.MethodPut, http.MethodDelete:
		return true
	default:
		return false
	}
}
