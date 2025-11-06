package auth

import (
	"sync"
	"testing"
)

func TestTokenCache_GetSet(t *testing.T) {
	cache := NewTokenCache()

	// Initially empty
	if token, valid := cache.Get(); valid {
		t.Errorf("Expected empty cache, got token: %s", token)
	}

	// Set token
	cache.Set("test-token", 3600)

	// Should retrieve token
	token, valid := cache.Get()
	if !valid {
		t.Error("Expected valid token")
	}
	if token != "test-token" {
		t.Errorf("Got token %s, want test-token", token)
	}
}

func TestTokenCache_Expiration(t *testing.T) {
	cache := NewTokenCache()

	// Set token with long expiry (3600 seconds = 1 hour)
	// After 5-minute buffer, it becomes 55 minutes
	cache.Set("test-token", 3600)

	// Should be valid immediately
	if _, valid := cache.Get(); !valid {
		t.Error("Token should be valid immediately after set")
	}

	// Test with short expiry that's less than buffer
	// When expiresIn (100s) < buffer (300s), no buffer is subtracted
	// So token should be valid for 100 seconds
	cache.Set("short-token", 100)

	// Should be valid immediately
	if _, valid := cache.Get(); !valid {
		t.Error("Token with 100s expiry should be valid immediately")
	}
}

func TestTokenCache_Clear(t *testing.T) {
	cache := NewTokenCache()

	cache.Set("test-token", 3600)

	// Should have token
	if _, valid := cache.Get(); !valid {
		t.Error("Expected valid token")
	}

	// Clear cache
	cache.Clear()

	// Should be empty
	if _, valid := cache.Get(); valid {
		t.Error("Cache should be empty after clear")
	}
}

func TestTokenCache_IsExpired(t *testing.T) {
	cache := NewTokenCache()

	if !cache.IsExpired() {
		t.Error("Empty cache should be expired")
	}

	cache.Set("test-token", 3600)

	if cache.IsExpired() {
		t.Error("Fresh token should not be expired")
	}
}

func TestTokenCache_Concurrency(t *testing.T) {
	cache := NewTokenCache()
	var wg sync.WaitGroup

	// Launch multiple goroutines to access cache concurrently
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			// Alternate between setting and getting
			if id%2 == 0 {
				cache.Set("token", 3600)
			} else {
				cache.Get()
			}
		}(i)
	}

	wg.Wait()

	// Should still work after concurrent access
	if _, valid := cache.Get(); !valid {
		t.Error("Cache should be valid after concurrent access")
	}
}
