package interpix

import (
	"time"
)

// ClientOption is a function that configures a Client
type ClientOption func(*Config) error

// WithCredentials sets the OAuth client ID and secret
func WithCredentials(clientID, clientSecret string) ClientOption {
	return func(c *Config) error {
		c.ClientID = clientID
		c.ClientSecret = clientSecret
		return nil
	}
}

// WithCertificate sets the paths to the client certificate and private key
func WithCertificate(certPath, keyPath string) ClientOption {
	return func(c *Config) error {
		c.CertPath = certPath
		c.KeyPath = keyPath
		return nil
	}
}

// WithEnvironment sets the API environment (Sandbox or Production)
func WithEnvironment(env Environment) ClientOption {
	return func(c *Config) error {
		c.Environment = env
		return nil
	}
}

// WithTimeout sets the HTTP request timeout
func WithTimeout(timeout time.Duration) ClientOption {
	return func(c *Config) error {
		c.HTTPTimeout = timeout
		return nil
	}
}

// WithRetryConfig sets the retry configuration
func WithRetryConfig(config RetryConfig) ClientOption {
	return func(c *Config) error {
		c.RetryConfig = config
		return nil
	}
}

// WithMaxRetries sets the maximum number of retry attempts
func WithMaxRetries(maxRetries int) ClientOption {
	return func(c *Config) error {
		c.RetryConfig.MaxRetries = maxRetries
		return nil
	}
}

// WithRetryDelay sets the retry delay range (min and max)
func WithRetryDelay(min, max time.Duration) ClientOption {
	return func(c *Config) error {
		c.RetryConfig.MinRetryDelay = min
		c.RetryConfig.MaxRetryDelay = max
		return nil
	}
}

// WithLogger sets the logger instance
func WithLogger(logger Logger) ClientOption {
	return func(c *Config) error {
		c.Logger = logger
		return nil
	}
}

// WithScopes sets custom OAuth scopes
// If not specified, the SDK will request all Pix-related scopes
func WithScopes(scopes ...string) ClientOption {
	return func(c *Config) error {
		c.Scopes = scopes
		return nil
	}
}
