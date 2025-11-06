package http

import (
	"context"
	"crypto/rand"
	"fmt"
	"math/big"
	"net/http"
	"strconv"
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

		// Calculate delay - prefer Retry-After header if present
		delay := r.calculateDelay(resp)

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

// calculateDelay determines the retry delay, respecting Retry-After header if present
func (r *RetryStrategy) calculateDelay(resp *http.Response) time.Duration {
	if resp != nil {
		// Check for Retry-After header
		if retryAfter := resp.Header.Get("Retry-After"); retryAfter != "" {
			// Try to parse as seconds
			if seconds, err := strconv.Atoi(retryAfter); err == nil && seconds > 0 {
				delay := time.Duration(seconds) * time.Second
				// Cap at maxDelay to avoid waiting too long
				if delay > r.maxDelay {
					return r.maxDelay
				}
				return delay
			}

			// Try to parse as HTTP-date (RFC1123)
			if t, err := http.ParseTime(retryAfter); err == nil {
				delay := time.Until(t)
				if delay > 0 {
					// Cap at maxDelay
					if delay > r.maxDelay {
						return r.maxDelay
					}
					return delay
				}
			}
		}
	}

	// No Retry-After header or parsing failed, use random delay
	return randomDelay(r.minDelay, r.maxDelay)
}

// randomDelay generates a cryptographically random delay between min and max duration
// This is thread-safe and uses crypto/rand for better randomness
func randomDelay(min, max time.Duration) time.Duration {
	if min >= max {
		return min
	}
	delta := max - min

	// Generate random number using crypto/rand (thread-safe)
	n, err := rand.Int(rand.Reader, big.NewInt(int64(delta)))
	if err != nil {
		// Fallback to middle value if random generation fails
		return min + delta/2
	}

	return min + time.Duration(n.Int64())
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
