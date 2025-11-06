package auth

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
)

// Authenticator handles OAuth 2.0 authentication with Banco Inter
type Authenticator struct {
	clientID     string
	clientSecret string
	tokenURL     string
	httpClient   *http.Client
	cache        *TokenCache
	scopes       []string

	// Single-flight token refresh protection
	refreshMu sync.Mutex
}

// Config holds the configuration for the authenticator
type Config struct {
	ClientID     string
	ClientSecret string
	TokenURL     string
	HTTPClient   *http.Client
	Scopes       []string
}

// NewAuthenticator creates a new OAuth authenticator
func NewAuthenticator(cfg Config) *Authenticator {
	return &Authenticator{
		clientID:     cfg.ClientID,
		clientSecret: cfg.ClientSecret,
		tokenURL:     cfg.TokenURL,
		httpClient:   cfg.HTTPClient,
		cache:        NewTokenCache(),
		scopes:       cfg.Scopes,
	}
}

// TokenResponse represents the OAuth token response
type TokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
	Scope       string `json:"scope"`
}

// ErrorResponse represents an OAuth error response
type ErrorResponse struct {
	Error            string `json:"error"`
	ErrorDescription string `json:"error_description"`
}

// GetToken retrieves a valid access token, using cache if available
// Uses single-flight pattern to prevent multiple concurrent token refreshes
func (a *Authenticator) GetToken(ctx context.Context) (string, error) {
	// Try to get from cache first (fast path without lock)
	if token, valid := a.cache.Get(); valid {
		return token, nil
	}

	// Lock to ensure only one goroutine refreshes the token
	a.refreshMu.Lock()
	defer a.refreshMu.Unlock()

	// Check cache again in case another goroutine already refreshed
	if token, valid := a.cache.Get(); valid {
		return token, nil
	}

	// Token not in cache or expired, fetch a new one
	return a.fetchNewToken(ctx)
}

// fetchNewToken requests a new access token from the OAuth server
func (a *Authenticator) fetchNewToken(ctx context.Context) (string, error) {
	// Prepare the request body
	data := url.Values{}
	data.Set("grant_type", "client_credentials")
	data.Set("client_id", a.clientID)
	data.Set("client_secret", a.clientSecret)

	if len(a.scopes) > 0 {
		data.Set("scope", strings.Join(a.scopes, " "))
	}

	// Create the request
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.tokenURL, bytes.NewBufferString(data.Encode()))
	if err != nil {
		return "", fmt.Errorf("failed to create token request: %w", err)
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	// Execute the request
	resp, err := a.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to execute token request: %w", err)
	}
	defer resp.Body.Close()

	// Read the response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read token response: %w", err)
	}

	// Check for error response
	if resp.StatusCode != http.StatusOK {
		var errResp ErrorResponse
		if err := json.Unmarshal(body, &errResp); err != nil {
			return "", fmt.Errorf("token request failed with status %d: %s", resp.StatusCode, string(body))
		}
		return "", fmt.Errorf("OAuth error [%s]: %s", errResp.Error, errResp.ErrorDescription)
	}

	// Parse the success response
	var tokenResp TokenResponse
	if err := json.Unmarshal(body, &tokenResp); err != nil {
		return "", fmt.Errorf("failed to parse token response: %w", err)
	}

	// Validate the response
	if tokenResp.AccessToken == "" {
		return "", fmt.Errorf("received empty access token")
	}

	// Cache the token
	a.cache.Set(tokenResp.AccessToken, tokenResp.ExpiresIn)

	return tokenResp.AccessToken, nil
}

// ClearCache clears the cached token
func (a *Authenticator) ClearCache() {
	a.cache.Clear()
}
