package interpix

import (
	"fmt"

	"github.com/pericles-luz/inter-pix/internal/auth"
	httpinternal "github.com/pericles-luz/inter-pix/internal/http"
	"github.com/pericles-luz/inter-pix/pix/automatico"
	"github.com/pericles-luz/inter-pix/pix/cobranca"
	"github.com/pericles-luz/inter-pix/pix/pagamento"
)

// Client is the main Inter Pix API client
type Client struct {
	config     *Config
	httpClient *httpinternal.Client
	auth       *auth.Authenticator

	// API category clients
	Cobranca   *cobranca.Client
	Pagamento  *pagamento.Client
	Automatico *automatico.Client
}

// NewClient creates a new Inter Pix API client with the given options
func NewClient(opts ...ClientOption) (*Client, error) {
	// Start with default configuration
	cfg := DefaultConfig()

	// Apply all options
	for _, opt := range opts {
		if err := opt(cfg); err != nil {
			return nil, fmt.Errorf("failed to apply option: %w", err)
		}
	}

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	// Validate and load TLS certificate
	if err := httpinternal.ValidateCertificate(cfg.CertPath, cfg.KeyPath); err != nil {
		return nil, fmt.Errorf("certificate validation failed: %w", err)
	}

	tlsConfig, err := httpinternal.LoadTLSConfig(cfg.CertPath, cfg.KeyPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load TLS config: %w", err)
	}

	// Create HTTP client with retry and mTLS
	httpClient := httpinternal.NewClient(httpinternal.Config{
		TLSConfig:  tlsConfig,
		Timeout:    cfg.HTTPTimeout,
		MaxRetries: cfg.RetryConfig.MaxRetries,
		MinDelay:   cfg.RetryConfig.MinRetryDelay,
		MaxDelay:   cfg.RetryConfig.MaxRetryDelay,
		Logger:     cfg.Logger,
	})

	// Determine scopes to use
	scopes := cfg.Scopes
	if len(scopes) == 0 {
		// Default to all Pix-related scopes
		scopes = []string{
			"boleto-cobranca.read",
			"boleto-cobranca.write",
			"cob.read",
			"cob.write",
			"pix.read",
			"pix.write",
		}
	}

	// Create authenticator
	authenticator := auth.NewAuthenticator(auth.Config{
		ClientID:     cfg.ClientID,
		ClientSecret: cfg.ClientSecret,
		TokenURL:     cfg.Environment.TokenURL(),
		HTTPClient:   httpClient.HTTPClient(),
		Scopes:       scopes,
	})

	// Get base URL for the environment
	baseURL := cfg.Environment.BaseURL()

	// Create the client
	client := &Client{
		config:     cfg,
		httpClient: httpClient,
		auth:       authenticator,
	}

	// Initialize API category clients
	client.Cobranca = cobranca.NewClient(httpClient, authenticator, baseURL)
	client.Pagamento = pagamento.NewClient(httpClient, authenticator, baseURL)
	client.Automatico = automatico.NewClient(httpClient, authenticator, baseURL)

	return client, nil
}

// Close closes the client and releases resources
func (c *Client) Close() {
	if c.httpClient != nil {
		c.httpClient.Close()
	}
}

// ClearAuthCache clears the OAuth token cache, forcing a new token to be fetched on the next request
func (c *Client) ClearAuthCache() {
	if c.auth != nil {
		c.auth.ClearCache()
	}
}
