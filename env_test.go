package interpix

import (
	"os"
	"testing"
	"time"
)

func TestLoadConfigFromEnv(t *testing.T) {
	// Save original environment and restore after test
	originalEnv := saveEnv()
	defer restoreEnv(originalEnv)

	tests := []struct {
		name    string
		envVars map[string]string
		wantErr bool
		check   func(*testing.T, *Config)
	}{
		{
			name: "valid configuration with required fields only",
			envVars: map[string]string{
				"INTER_PIX_CLIENT_ID":     "test-client-id",
				"INTER_PIX_CLIENT_SECRET": "test-client-secret",
				"INTER_PIX_CERT_PATH":     "/path/to/cert.crt",
				"INTER_PIX_KEY_PATH":      "/path/to/key.key",
			},
			wantErr: false,
			check: func(t *testing.T, cfg *Config) {
				if cfg.ClientID != "test-client-id" {
					t.Errorf("ClientID = %v, want test-client-id", cfg.ClientID)
				}
				if cfg.ClientSecret != "test-client-secret" {
					t.Errorf("ClientSecret = %v, want test-client-secret", cfg.ClientSecret)
				}
				if cfg.CertPath != "/path/to/cert.crt" {
					t.Errorf("CertPath = %v, want /path/to/cert.crt", cfg.CertPath)
				}
				if cfg.KeyPath != "/path/to/key.key" {
					t.Errorf("KeyPath = %v, want /path/to/key.key", cfg.KeyPath)
				}
				if cfg.Environment != Sandbox {
					t.Errorf("Environment = %v, want Sandbox", cfg.Environment)
				}
			},
		},
		{
			name: "valid configuration with all fields",
			envVars: map[string]string{
				"INTER_PIX_CLIENT_ID":       "test-client-id",
				"INTER_PIX_CLIENT_SECRET":   "test-client-secret",
				"INTER_PIX_CERT_PATH":       "/path/to/cert.crt",
				"INTER_PIX_KEY_PATH":        "/path/to/key.key",
				"INTER_PIX_ENVIRONMENT":     "production",
				"INTER_PIX_HTTP_TIMEOUT":    "60s",
				"INTER_PIX_MAX_RETRIES":     "5",
				"INTER_PIX_MIN_RETRY_DELAY": "500ms",
				"INTER_PIX_MAX_RETRY_DELAY": "2000ms",
				"INTER_PIX_SCOPES":          "cob.read, cob.write, pix.read",
			},
			wantErr: false,
			check: func(t *testing.T, cfg *Config) {
				if cfg.Environment != Production {
					t.Errorf("Environment = %v, want Production", cfg.Environment)
				}
				if cfg.HTTPTimeout != 60*time.Second {
					t.Errorf("HTTPTimeout = %v, want 60s", cfg.HTTPTimeout)
				}
				if cfg.RetryConfig.MaxRetries != 5 {
					t.Errorf("MaxRetries = %v, want 5", cfg.RetryConfig.MaxRetries)
				}
				if cfg.RetryConfig.MinRetryDelay != 500*time.Millisecond {
					t.Errorf("MinRetryDelay = %v, want 500ms", cfg.RetryConfig.MinRetryDelay)
				}
				if cfg.RetryConfig.MaxRetryDelay != 2000*time.Millisecond {
					t.Errorf("MaxRetryDelay = %v, want 2000ms", cfg.RetryConfig.MaxRetryDelay)
				}
				if len(cfg.Scopes) != 3 {
					t.Errorf("len(Scopes) = %v, want 3", len(cfg.Scopes))
				}
				expectedScopes := []string{"cob.read", "cob.write", "pix.read"}
				for i, scope := range expectedScopes {
					if cfg.Scopes[i] != scope {
						t.Errorf("Scopes[%d] = %v, want %v", i, cfg.Scopes[i], scope)
					}
				}
			},
		},
		{
			name: "missing client ID",
			envVars: map[string]string{
				"INTER_PIX_CLIENT_SECRET": "test-client-secret",
				"INTER_PIX_CERT_PATH":     "/path/to/cert.crt",
				"INTER_PIX_KEY_PATH":      "/path/to/key.key",
			},
			wantErr: true,
		},
		{
			name: "missing client secret",
			envVars: map[string]string{
				"INTER_PIX_CLIENT_ID": "test-client-id",
				"INTER_PIX_CERT_PATH": "/path/to/cert.crt",
				"INTER_PIX_KEY_PATH":  "/path/to/key.key",
			},
			wantErr: true,
		},
		{
			name: "missing cert path",
			envVars: map[string]string{
				"INTER_PIX_CLIENT_ID":     "test-client-id",
				"INTER_PIX_CLIENT_SECRET": "test-client-secret",
				"INTER_PIX_KEY_PATH":      "/path/to/key.key",
			},
			wantErr: true,
		},
		{
			name: "missing key path",
			envVars: map[string]string{
				"INTER_PIX_CLIENT_ID":     "test-client-id",
				"INTER_PIX_CLIENT_SECRET": "test-client-secret",
				"INTER_PIX_CERT_PATH":     "/path/to/cert.crt",
			},
			wantErr: true,
		},
		{
			name: "invalid environment",
			envVars: map[string]string{
				"INTER_PIX_CLIENT_ID":     "test-client-id",
				"INTER_PIX_CLIENT_SECRET": "test-client-secret",
				"INTER_PIX_CERT_PATH":     "/path/to/cert.crt",
				"INTER_PIX_KEY_PATH":      "/path/to/key.key",
				"INTER_PIX_ENVIRONMENT":   "invalid",
			},
			wantErr: true,
		},
		{
			name: "invalid timeout",
			envVars: map[string]string{
				"INTER_PIX_CLIENT_ID":     "test-client-id",
				"INTER_PIX_CLIENT_SECRET": "test-client-secret",
				"INTER_PIX_CERT_PATH":     "/path/to/cert.crt",
				"INTER_PIX_KEY_PATH":      "/path/to/key.key",
				"INTER_PIX_HTTP_TIMEOUT":  "invalid",
			},
			wantErr: true,
		},
		{
			name: "invalid max retries",
			envVars: map[string]string{
				"INTER_PIX_CLIENT_ID":     "test-client-id",
				"INTER_PIX_CLIENT_SECRET": "test-client-secret",
				"INTER_PIX_CERT_PATH":     "/path/to/cert.crt",
				"INTER_PIX_KEY_PATH":      "/path/to/key.key",
				"INTER_PIX_MAX_RETRIES":   "invalid",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Clear environment
			clearInterPixEnv()

			// Set test environment variables
			for k, v := range tt.envVars {
				os.Setenv(k, v)
			}

			cfg, err := LoadConfigFromEnv()
			if (err != nil) != tt.wantErr {
				t.Errorf("LoadConfigFromEnv() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && tt.check != nil {
				tt.check(t, cfg)
			}
		})
	}
}

func TestEnvironmentString(t *testing.T) {
	tests := []struct {
		env  Environment
		want string
	}{
		{Sandbox, "sandbox"},
		{Production, "production"},
		{Environment(999), "unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			if got := tt.env.String(); got != tt.want {
				t.Errorf("Environment.String() = %v, want %v", got, tt.want)
			}
		})
	}
}

// Helper functions

func saveEnv() map[string]string {
	env := make(map[string]string)
	envVars := []string{
		"INTER_PIX_CLIENT_ID",
		"INTER_PIX_CLIENT_SECRET",
		"INTER_PIX_CERT_PATH",
		"INTER_PIX_KEY_PATH",
		"INTER_PIX_ENVIRONMENT",
		"INTER_PIX_HTTP_TIMEOUT",
		"INTER_PIX_MAX_RETRIES",
		"INTER_PIX_MIN_RETRY_DELAY",
		"INTER_PIX_MAX_RETRY_DELAY",
		"INTER_PIX_SCOPES",
	}
	for _, key := range envVars {
		if val := os.Getenv(key); val != "" {
			env[key] = val
		}
	}
	return env
}

func restoreEnv(env map[string]string) {
	clearInterPixEnv()
	for k, v := range env {
		os.Setenv(k, v)
	}
}

func clearInterPixEnv() {
	envVars := []string{
		"INTER_PIX_CLIENT_ID",
		"INTER_PIX_CLIENT_SECRET",
		"INTER_PIX_CERT_PATH",
		"INTER_PIX_KEY_PATH",
		"INTER_PIX_ENVIRONMENT",
		"INTER_PIX_HTTP_TIMEOUT",
		"INTER_PIX_MAX_RETRIES",
		"INTER_PIX_MIN_RETRY_DELAY",
		"INTER_PIX_MAX_RETRY_DELAY",
		"INTER_PIX_SCOPES",
	}
	for _, key := range envVars {
		os.Unsetenv(key)
	}
}
