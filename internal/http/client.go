package http

import (
	"bytes"
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Logger is the interface for logging HTTP operations
type Logger interface {
	Debug(msg string, args ...interface{})
	Info(msg string, args ...interface{})
	Warn(msg string, args ...interface{})
	Error(msg string, args ...interface{})
}

// Client is an HTTP client with retry and mTLS support
type Client struct {
	httpClient *http.Client
	retry      *RetryStrategy
	logger     Logger
}

// Config holds the configuration for the HTTP client
type Config struct {
	TLSConfig   *tls.Config
	Timeout     time.Duration
	MaxRetries  int
	MinDelay    time.Duration
	MaxDelay    time.Duration
	Logger      Logger
}

// NewClient creates a new HTTP client with the given configuration
func NewClient(cfg Config) *Client {
	// Create HTTP client with TLS config
	httpClient := &http.Client{
		Timeout: cfg.Timeout,
		Transport: &http.Transport{
			TLSClientConfig:     cfg.TLSConfig,
			MaxIdleConns:        100,
			MaxIdleConnsPerHost: 10,
			IdleConnTimeout:     90 * time.Second,
		},
	}

	// Create retry strategy
	retry := NewRetryStrategy(cfg.MaxRetries, cfg.MinDelay, cfg.MaxDelay)

	return &Client{
		httpClient: httpClient,
		retry:      retry,
		logger:     cfg.Logger,
	}
}

// Do executes an HTTP request with retry logic
func (c *Client) Do(ctx context.Context, req *http.Request) (*http.Response, error) {
	// Set context on the request
	req = req.WithContext(ctx)

	// Log the request
	if c.logger != nil {
		c.logger.Debug("HTTP request: %s %s", req.Method, req.URL.String())
	}

	// Check if the method is retryable
	isRetryable := IsRetryable(req.Method)

	// If not retryable, execute directly without retry
	if !isRetryable {
		return c.executeRequest(req)
	}

	// For retryable requests, we need to handle body reading carefully
	// If the request has a body, we need to be able to replay it
	var bodyBytes []byte
	if req.Body != nil {
		var err error
		bodyBytes, err = io.ReadAll(req.Body)
		if err != nil {
			return nil, fmt.Errorf("failed to read request body: %w", err)
		}
		req.Body.Close()
	}

	// Execute with retry
	resp, err := c.retry.Execute(ctx, func() (*http.Response, error) {
		// Clone the request for each attempt
		reqClone := req.Clone(ctx)

		// Restore body if present
		if bodyBytes != nil {
			reqClone.Body = io.NopCloser(bytes.NewReader(bodyBytes))
			reqClone.GetBody = func() (io.ReadCloser, error) {
				return io.NopCloser(bytes.NewReader(bodyBytes)), nil
			}
		}

		return c.executeRequest(reqClone)
	})

	if err != nil {
		if c.logger != nil {
			c.logger.Error("HTTP request failed: %v", err)
		}
		return nil, err
	}

	if c.logger != nil {
		c.logger.Debug("HTTP response: %d", resp.StatusCode)
	}

	return resp, nil
}

// executeRequest executes a single HTTP request without retry
func (c *Client) executeRequest(req *http.Request) (*http.Response, error) {
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("HTTP request failed: %w", err)
	}
	return resp, nil
}

// Close closes idle connections
func (c *Client) Close() {
	c.httpClient.CloseIdleConnections()
}

// HTTPClient returns the underlying HTTP client
func (c *Client) HTTPClient() *http.Client {
	return c.httpClient
}
