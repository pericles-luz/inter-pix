package interpix

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// LoadEnv loads environment variables from a .env file
// If no path is provided, it looks for .env in the current directory
func LoadEnv(paths ...string) error {
	if len(paths) == 0 {
		paths = []string{".env"}
	}
	return godotenv.Load(paths...)
}

// NewClientFromEnv creates a new client using configuration from environment variables
// It optionally loads a .env file if a path is provided
// Environment variables:
//   - INTER_PIX_CLIENT_ID (required)
//   - INTER_PIX_CLIENT_SECRET (required)
//   - INTER_PIX_CERT_PATH (required)
//   - INTER_PIX_KEY_PATH (required)
//   - INTER_PIX_ENVIRONMENT (optional, default: "sandbox", values: "sandbox" or "production")
//   - INTER_PIX_HTTP_TIMEOUT (optional, default: "30s", format: duration string like "30s", "1m")
//   - INTER_PIX_MAX_RETRIES (optional, default: "3")
//   - INTER_PIX_MIN_RETRY_DELAY (optional, default: "1000ms")
//   - INTER_PIX_MAX_RETRY_DELAY (optional, default: "1500ms")
//   - INTER_PIX_SCOPES (optional, comma-separated list of scopes)
func NewClientFromEnv(envPath ...string) (*Client, error) {
	// Load .env file if path is provided
	if len(envPath) > 0 {
		if err := LoadEnv(envPath...); err != nil {
			// Ignore error if file doesn't exist, but return other errors
			if !os.IsNotExist(err) {
				return nil, fmt.Errorf("failed to load .env file: %w", err)
			}
		}
	}

	cfg, err := LoadConfigFromEnv()
	if err != nil {
		return nil, err
	}

	// Create client options from config
	opts := []ClientOption{
		WithCredentials(cfg.ClientID, cfg.ClientSecret),
		WithCertificate(cfg.CertPath, cfg.KeyPath),
		WithEnvironment(cfg.Environment),
		WithTimeout(cfg.HTTPTimeout),
		WithRetryConfig(cfg.RetryConfig),
	}

	if len(cfg.Scopes) > 0 {
		opts = append(opts, WithScopes(cfg.Scopes...))
	}

	return NewClient(opts...)
}

// LoadConfigFromEnv loads configuration from environment variables
func LoadConfigFromEnv() (*Config, error) {
	cfg := DefaultConfig()

	// Required fields
	clientID := os.Getenv("INTER_PIX_CLIENT_ID")
	if clientID == "" {
		return nil, fmt.Errorf("INTER_PIX_CLIENT_ID environment variable is required")
	}
	cfg.ClientID = clientID

	clientSecret := os.Getenv("INTER_PIX_CLIENT_SECRET")
	if clientSecret == "" {
		return nil, fmt.Errorf("INTER_PIX_CLIENT_SECRET environment variable is required")
	}
	cfg.ClientSecret = clientSecret

	certPath := os.Getenv("INTER_PIX_CERT_PATH")
	if certPath == "" {
		return nil, fmt.Errorf("INTER_PIX_CERT_PATH environment variable is required")
	}
	cfg.CertPath = certPath

	keyPath := os.Getenv("INTER_PIX_KEY_PATH")
	if keyPath == "" {
		return nil, fmt.Errorf("INTER_PIX_KEY_PATH environment variable is required")
	}
	cfg.KeyPath = keyPath

	// Optional fields
	if env := os.Getenv("INTER_PIX_ENVIRONMENT"); env != "" {
		switch strings.ToLower(env) {
		case "sandbox":
			cfg.Environment = Sandbox
		case "production":
			cfg.Environment = Production
		default:
			return nil, fmt.Errorf("invalid INTER_PIX_ENVIRONMENT: %s (must be 'sandbox' or 'production')", env)
		}
	}

	if timeout := os.Getenv("INTER_PIX_HTTP_TIMEOUT"); timeout != "" {
		duration, err := time.ParseDuration(timeout)
		if err != nil {
			return nil, fmt.Errorf("invalid INTER_PIX_HTTP_TIMEOUT: %w", err)
		}
		cfg.HTTPTimeout = duration
	}

	if maxRetries := os.Getenv("INTER_PIX_MAX_RETRIES"); maxRetries != "" {
		retries, err := strconv.Atoi(maxRetries)
		if err != nil {
			return nil, fmt.Errorf("invalid INTER_PIX_MAX_RETRIES: %w", err)
		}
		cfg.RetryConfig.MaxRetries = retries
	}

	if minDelay := os.Getenv("INTER_PIX_MIN_RETRY_DELAY"); minDelay != "" {
		duration, err := time.ParseDuration(minDelay)
		if err != nil {
			return nil, fmt.Errorf("invalid INTER_PIX_MIN_RETRY_DELAY: %w", err)
		}
		cfg.RetryConfig.MinRetryDelay = duration
	}

	if maxDelay := os.Getenv("INTER_PIX_MAX_RETRY_DELAY"); maxDelay != "" {
		duration, err := time.ParseDuration(maxDelay)
		if err != nil {
			return nil, fmt.Errorf("invalid INTER_PIX_MAX_RETRY_DELAY: %w", err)
		}
		cfg.RetryConfig.MaxRetryDelay = duration
	}

	if scopes := os.Getenv("INTER_PIX_SCOPES"); scopes != "" {
		cfg.Scopes = strings.Split(scopes, ",")
		// Trim whitespace from each scope
		for i, scope := range cfg.Scopes {
			cfg.Scopes[i] = strings.TrimSpace(scope)
		}
	}

	return cfg, nil
}
