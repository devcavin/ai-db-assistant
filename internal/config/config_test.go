package config

import (
	"strings"
	"testing"
	"time"
)

const validSecret = "0123456789abcdef0123456789abcdef" // 32 chars

// setEnv resets every variable Load reads, then applies overrides.
func setEnv(t *testing.T, overrides map[string]string) {
	t.Helper()
	for _, key := range []string{
		"PORT", "DATABASE_URL", "JWT_SECRET", "JWT_EXPIRY", "ENVIRONMENT", "PROXY_SERVER_URL",
	} {
		t.Setenv(key, "")
	}
	for key, value := range overrides {
		t.Setenv(key, value)
	}
}

func TestLoad_Valid(t *testing.T) {
	setEnv(t, map[string]string{
		"DATABASE_URL": "postgresql://u:p@localhost:5432/db",
		"JWT_SECRET":   validSecret,
	})

	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.DatabaseURL != "postgresql://u:p@localhost:5432/db" || cfg.JWTSecret != validSecret {
		t.Errorf("required values not loaded: %+v", cfg)
	}
}

func TestLoad_Defaults(t *testing.T) {
	setEnv(t, map[string]string{
		"DATABASE_URL": "postgresql://u:p@localhost:5432/db",
		"JWT_SECRET":   validSecret,
	})

	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Port != "8080" {
		t.Errorf("Port = %q, want 8080", cfg.Port)
	}
	if cfg.Environment != "development" {
		t.Errorf("Environment = %q, want development", cfg.Environment)
	}
	if cfg.ProxyServerURL != "http://localhost:8000" {
		t.Errorf("ProxyServerURL = %q", cfg.ProxyServerURL)
	}
	if cfg.JWTExpiry != 24*time.Hour {
		t.Errorf("JWTExpiry = %v, want 24h", cfg.JWTExpiry)
	}
}

func TestLoad_MissingRequiredReportsAll(t *testing.T) {
	setEnv(t, nil)

	_, err := Load()
	if err == nil {
		t.Fatal("expected an error")
	}
	for _, want := range []string{"DATABASE_URL is required", "JWT_SECRET is required"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not contain %q", err, want)
		}
	}
}

func TestLoad_WhitespaceCountsAsMissing(t *testing.T) {
	setEnv(t, map[string]string{
		"DATABASE_URL": "   ",
		"JWT_SECRET":   validSecret,
	})

	_, err := Load()
	if err == nil || !strings.Contains(err.Error(), "DATABASE_URL is required") {
		t.Fatalf("expected DATABASE_URL error, got %v", err)
	}
}

func TestLoad_JWTSecretRules(t *testing.T) {
	tests := []struct {
		name   string
		secret string
		want   string
	}{
		{"too short", "short", "at least 32 characters"},
		{"placeholder", "CHANGE_ME_generate_with_openssl_rand_base64_64", "placeholder"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setEnv(t, map[string]string{
				"DATABASE_URL": "postgresql://u:p@localhost:5432/db",
				"JWT_SECRET":   tt.secret,
			})

			_, err := Load()
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("expected error containing %q, got %v", tt.want, err)
			}
			if strings.Contains(err.Error(), tt.secret) {
				t.Errorf("error leaks the secret value: %v", err)
			}
		})
	}
}

func TestLoad_JWTExpiry(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		want    time.Duration
		wantErr bool
	}{
		{"custom", "2h", 2 * time.Hour, false},
		{"invalid", "tomorrow", 0, true},
		{"zero", "0s", 0, true},
		{"negative", "-1h", 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setEnv(t, map[string]string{
				"DATABASE_URL": "postgresql://u:p@localhost:5432/db",
				"JWT_SECRET":   validSecret,
				"JWT_EXPIRY":   tt.value,
			})

			cfg, err := Load()
			if tt.wantErr {
				if err == nil || !strings.Contains(err.Error(), "JWT_EXPIRY") {
					t.Fatalf("expected JWT_EXPIRY error, got %v", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if cfg.JWTExpiry != tt.want {
				t.Errorf("JWTExpiry = %v, want %v", cfg.JWTExpiry, tt.want)
			}
		})
	}
}
