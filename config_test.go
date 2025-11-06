package interpix

import (
	"testing"
	"time"
)

func TestEnvironment_String(t *testing.T) {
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

func TestEnvironment_BaseURL(t *testing.T) {
	tests := []struct {
		env  Environment
		want string
	}{
		{Sandbox, "https://cdpj-sandbox.partners.bancointer.com.br"},
		{Production, "https://cdpj.partners.bancointer.com.br"},
		{Environment(999), ""},
	}

	for _, tt := range tests {
		t.Run(tt.env.String(), func(t *testing.T) {
			if got := tt.env.BaseURL(); got != tt.want {
				t.Errorf("Environment.BaseURL() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestEnvironment_TokenURL(t *testing.T) {
	tests := []struct {
		env  Environment
		want string
	}{
		{Sandbox, "https://cdpj-sandbox.partners.bancointer.com.br/oauth/v2/token"},
		{Production, "https://cdpj.partners.bancointer.com.br/oauth/v2/token"},
		{Environment(999), ""},
	}

	for _, tt := range tests {
		t.Run(tt.env.String(), func(t *testing.T) {
			if got := tt.env.TokenURL(); got != tt.want {
				t.Errorf("Environment.TokenURL() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDefaultRetryConfig(t *testing.T) {
	cfg := DefaultRetryConfig()

	if cfg.MaxRetries != 3 {
		t.Errorf("DefaultRetryConfig().MaxRetries = %v, want 3", cfg.MaxRetries)
	}

	if cfg.MinRetryDelay != 1000*time.Millisecond {
		t.Errorf("DefaultRetryConfig().MinRetryDelay = %v, want 1000ms", cfg.MinRetryDelay)
	}

	if cfg.MaxRetryDelay != 1500*time.Millisecond {
		t.Errorf("DefaultRetryConfig().MaxRetryDelay = %v, want 1500ms", cfg.MaxRetryDelay)
	}
}

func TestConfig_Validate(t *testing.T) {
	tests := []struct {
		name    string
		config  *Config
		wantErr bool
	}{
		{
			name: "valid config",
			config: &Config{
				ClientID:     "test-id",
				ClientSecret: "test-secret",
				CertPath:     "/path/to/cert.pem",
				KeyPath:      "/path/to/key.pem",
				HTTPTimeout:  30 * time.Second,
				RetryConfig:  DefaultRetryConfig(),
			},
			wantErr: false,
		},
		{
			name: "missing client ID",
			config: &Config{
				ClientSecret: "test-secret",
				CertPath:     "/path/to/cert.pem",
				KeyPath:      "/path/to/key.pem",
				HTTPTimeout:  30 * time.Second,
				RetryConfig:  DefaultRetryConfig(),
			},
			wantErr: true,
		},
		{
			name: "missing client secret",
			config: &Config{
				ClientID:    "test-id",
				CertPath:    "/path/to/cert.pem",
				KeyPath:     "/path/to/key.pem",
				HTTPTimeout: 30 * time.Second,
				RetryConfig: DefaultRetryConfig(),
			},
			wantErr: true,
		},
		{
			name: "missing cert path",
			config: &Config{
				ClientID:     "test-id",
				ClientSecret: "test-secret",
				KeyPath:      "/path/to/key.pem",
				HTTPTimeout:  30 * time.Second,
				RetryConfig:  DefaultRetryConfig(),
			},
			wantErr: true,
		},
		{
			name: "missing key path",
			config: &Config{
				ClientID:     "test-id",
				ClientSecret: "test-secret",
				CertPath:     "/path/to/cert.pem",
				HTTPTimeout:  30 * time.Second,
				RetryConfig:  DefaultRetryConfig(),
			},
			wantErr: true,
		},
		{
			name: "invalid timeout",
			config: &Config{
				ClientID:     "test-id",
				ClientSecret: "test-secret",
				CertPath:     "/path/to/cert.pem",
				KeyPath:      "/path/to/key.pem",
				HTTPTimeout:  0,
				RetryConfig:  DefaultRetryConfig(),
			},
			wantErr: true,
		},
		{
			name: "negative max retries",
			config: &Config{
				ClientID:     "test-id",
				ClientSecret: "test-secret",
				CertPath:     "/path/to/cert.pem",
				KeyPath:      "/path/to/key.pem",
				HTTPTimeout:  30 * time.Second,
				RetryConfig: RetryConfig{
					MaxRetries:    -1,
					MinRetryDelay: 1000 * time.Millisecond,
					MaxRetryDelay: 1500 * time.Millisecond,
				},
			},
			wantErr: true,
		},
		{
			name: "min delay greater than max delay",
			config: &Config{
				ClientID:     "test-id",
				ClientSecret: "test-secret",
				CertPath:     "/path/to/cert.pem",
				KeyPath:      "/path/to/key.pem",
				HTTPTimeout:  30 * time.Second,
				RetryConfig: RetryConfig{
					MaxRetries:    3,
					MinRetryDelay: 2000 * time.Millisecond,
					MaxRetryDelay: 1000 * time.Millisecond,
				},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Config.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
