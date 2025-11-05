package auth

import (
	"sync"
	"time"
)

// TokenCache provides thread-safe caching for OAuth tokens
type TokenCache struct {
	mu        sync.RWMutex
	token     string
	expiresAt time.Time
}

// NewTokenCache creates a new token cache
func NewTokenCache() *TokenCache {
	return &TokenCache{}
}

// Get retrieves the cached token if it's still valid
// Returns the token and true if valid, empty string and false otherwise
func (c *TokenCache) Get() (string, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	// Check if token exists and is not expired
	if c.token == "" || time.Now().After(c.expiresAt) {
		return "", false
	}

	return c.token, true
}

// Set stores a new token with its expiration time
// expiresIn is the number of seconds until the token expires
func (c *TokenCache) Set(token string, expiresIn int) {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Set token with a buffer (5 minutes before actual expiry)
	// This ensures we refresh the token before it actually expires
	buffer := 5 * time.Minute
	expiryDuration := time.Duration(expiresIn) * time.Second

	if expiryDuration > buffer {
		expiryDuration -= buffer
	}

	c.token = token
	c.expiresAt = time.Now().Add(expiryDuration)
}

// Clear removes the cached token
func (c *TokenCache) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.token = ""
	c.expiresAt = time.Time{}
}

// IsExpired checks if the cached token is expired
func (c *TokenCache) IsExpired() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return c.token == "" || time.Now().After(c.expiresAt)
}
