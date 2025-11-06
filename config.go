package interpix

import (
	"time"
)

// Environment represents the API environment (Sandbox or Production)
type Environment int

const (
	// Sandbox environment for testing
	Sandbox Environment = iota
	// Production environment for live operations
	Production
)

// String returns the string representation of the environment
func (e Environment) String() string {
	switch e {
	case Sandbox:
		return "sandbox"
	case Production:
		return "production"
	default:
		return "unknown"
	}
}

// BaseURL returns the base URL for the environment
func (e Environment) BaseURL() string {
	switch e {
	case Sandbox:
		return "https://cdpj-sandbox.partners.bancointer.com.br"
	case Production:
		return "https://cdpj.partners.bancointer.com.br"
	default:
		return ""
	}
}

// TokenURL returns the OAuth token URL for the environment
func (e Environment) TokenURL() string {
	switch e {
	case Sandbox:
		return "https://cdpj-sandbox.partners.bancointer.com.br/oauth/v2/token"
	case Production:
		return "https://cdpj.partners.bancointer.com.br/oauth/v2/token"
	default:
		return ""
	}
}

// RetryConfig defines the retry behavior for HTTP requests
type RetryConfig struct {
	// MaxRetries is the maximum number of retry attempts (default: 3)
	MaxRetries int
	// MinRetryDelay is the minimum delay between retries (default: 1000ms)
	MinRetryDelay time.Duration
	// MaxRetryDelay is the maximum delay between retries (default: 1500ms)
	MaxRetryDelay time.Duration
}

// DefaultRetryConfig returns the default retry configuration
func DefaultRetryConfig() RetryConfig {
	return RetryConfig{
		MaxRetries:    3,
		MinRetryDelay: 1000 * time.Millisecond,
		MaxRetryDelay: 1500 * time.Millisecond,
	}
}

// Logger is the interface for logging in the SDK
type Logger interface {
	// Debug logs a debug message
	Debug(msg string, args ...interface{})
	// Info logs an info message
	Info(msg string, args ...interface{})
	// Warn logs a warning message
	Warn(msg string, args ...interface{})
	// Error logs an error message
	Error(msg string, args ...interface{})
}

// Config holds the configuration for the Inter Pix client
type Config struct {
	// ClientID is the OAuth client ID
	ClientID string
	// ClientSecret is the OAuth client secret
	ClientSecret string
	// CertPath is the path to the client certificate file (PEM format)
	CertPath string
	// KeyPath is the path to the client private key file (PEM format)
	KeyPath string
	// Environment specifies whether to use Sandbox or Production
	Environment Environment
	// HTTPTimeout is the timeout for HTTP requests (default: 30s)
	HTTPTimeout time.Duration
	// RetryConfig defines the retry behavior
	RetryConfig RetryConfig
	// Logger is the logger instance (optional)
	Logger Logger
	// Scopes are the OAuth scopes to request (optional, defaults to all Pix scopes)
	Scopes []string
}

// DefaultConfig returns a configuration with sensible defaults
func DefaultConfig() *Config {
	return &Config{
		Environment: Sandbox,
		HTTPTimeout: 30 * time.Second,
		RetryConfig: DefaultRetryConfig(),
	}
}

// Validate checks if the configuration is valid
func (c *Config) Validate() error {
	if c.ClientID == "" {
		return ErrInvalidConfig{Field: "ClientID", Message: "client ID is required"}
	}
	if c.ClientSecret == "" {
		return ErrInvalidConfig{Field: "ClientSecret", Message: "client secret is required"}
	}
	if c.CertPath == "" {
		return ErrInvalidConfig{Field: "CertPath", Message: "certificate path is required"}
	}
	if c.KeyPath == "" {
		return ErrInvalidConfig{Field: "KeyPath", Message: "private key path is required"}
	}
	if c.HTTPTimeout <= 0 {
		return ErrInvalidConfig{Field: "HTTPTimeout", Message: "HTTP timeout must be positive"}
	}
	if c.RetryConfig.MaxRetries < 0 {
		return ErrInvalidConfig{Field: "RetryConfig.MaxRetries", Message: "max retries cannot be negative"}
	}
	if c.RetryConfig.MinRetryDelay <= 0 {
		return ErrInvalidConfig{Field: "RetryConfig.MinRetryDelay", Message: "min retry delay must be positive"}
	}
	if c.RetryConfig.MaxRetryDelay <= 0 {
		return ErrInvalidConfig{Field: "RetryConfig.MaxRetryDelay", Message: "max retry delay must be positive"}
	}
	if c.RetryConfig.MinRetryDelay > c.RetryConfig.MaxRetryDelay {
		return ErrInvalidConfig{Field: "RetryConfig", Message: "min retry delay cannot be greater than max retry delay"}
	}
	return nil
}
