package config

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

var envKeys = []string{
	"APP_ENV", "APP_PORT",
	"DB_HOST", "DB_PORT", "DB_USER", "DB_PASSWORD", "DB_NAME", "DB_SSLMODE",
	"CORS_ORIGINS", "JWT_SECRET", "JWT_EXPIRES_IN",
}

// setEnv mengosongkan semua variabel (agar tidak terpengaruh shell), lalu mengisi values.
// Nilai "" berarti variabel di-set tapi kosong.
func setEnv(t *testing.T, values map[string]string) {
	t.Helper()
	for _, key := range envKeys {
		t.Setenv(key, "")
		_ = os.Unsetenv(key)
	}
	for key, value := range values {
		t.Setenv(key, value)
	}
}

func with(extra map[string]string) map[string]string {
	env := map[string]string{
		"DB_HOST":    "localhost",
		"DB_USER":    "postgres",
		"DB_NAME":    "andy_motor",
		"JWT_SECRET": "default-secret-key-min-32-characters-long!",
	}
	for key, value := range extra {
		env[key] = value
	}
	return env
}

func load(t *testing.T, env map[string]string) (Config, error) {
	t.Helper()
	setEnv(t, env)
	cfg, err := fromEnv()
	if err != nil {
		return cfg, err
	}
	return cfg, cfg.Validate()
}

func TestDefaults(t *testing.T) {
	cfg, err := load(t, with(nil))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.App.Env != EnvDevelopment || cfg.App.Port != 8080 {
		t.Errorf("app = %+v, want development:8080", cfg.App)
	}
	if cfg.DB.Port != 5432 || cfg.DB.SSLMode != "disable" {
		t.Errorf("db = %v, want port 5432 and sslmode disable", cfg.DB)
	}
	if len(cfg.CORS.Origins) != 1 || cfg.CORS.Origins[0] != "http://localhost:4200" {
		t.Errorf("origins = %v, want [http://localhost:4200]", cfg.CORS.Origins)
	}
	if cfg.JWT.ExpiresIn != 24*time.Hour {
		t.Errorf("jwt expires = %v, want 24h", cfg.JWT.ExpiresIn)
	}
}

func TestCustomPortAndMultipleOrigins(t *testing.T) {
	cfg, err := load(t, with(map[string]string{
		"APP_PORT":     "9090",
		"CORS_ORIGINS": "http://localhost:4200, http://127.0.0.1:4200",
	}))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.App.Port != 9090 {
		t.Errorf("port = %d, want 9090", cfg.App.Port)
	}
	if len(cfg.CORS.Origins) != 2 || cfg.CORS.Origins[1] != "http://127.0.0.1:4200" {
		t.Errorf("origins = %v", cfg.CORS.Origins)
	}
}

func TestProductionValid(t *testing.T) {
	cfg, err := load(t, with(map[string]string{
		"APP_ENV":      "production",
		"DB_PASSWORD":  "not-a-real-password",
		"JWT_SECRET":   strings.Repeat("a", 32),
		"CORS_ORIGINS": "https://app.example.com",
	}))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !cfg.IsProduction() {
		t.Error("IsProduction() = false, want true")
	}
}

func TestProductionHasNoDefaultOrigins(t *testing.T) {
	cfg, err := load(t, with(map[string]string{
		"APP_ENV":     "production",
		"DB_PASSWORD": "not-a-real-password",
	}))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(cfg.CORS.Origins) != 0 {
		t.Errorf("origins = %v, want none", cfg.CORS.Origins)
	}
}

func TestInvalidConfig(t *testing.T) {
	tests := []struct {
		name    string
		env     map[string]string
		wantErr string
	}{
		{"empty port", with(map[string]string{"APP_PORT": ""}), "invalid APP_PORT"},
		{"non-numeric port", with(map[string]string{"APP_PORT": "abc"}), "invalid APP_PORT: expected a valid port number"},
		{"port out of range", with(map[string]string{"APP_PORT": "70000"}), "invalid APP_PORT"},
		{"unknown env", with(map[string]string{"APP_ENV": "staging"}), "invalid APP_ENV"},
		{"missing db host", map[string]string{"DB_USER": "postgres", "DB_NAME": "andy_motor"}, "DB_HOST is required"},
		{"invalid sslmode", with(map[string]string{"DB_SSLMODE": "maybe"}), "invalid DB_SSLMODE"},
		{"invalid jwt duration", with(map[string]string{"JWT_EXPIRES_IN": "tomorrow"}), "invalid JWT_EXPIRES_IN"},
		{"zero jwt duration", with(map[string]string{"JWT_EXPIRES_IN": "0s"}), "must be greater than zero"},
		{"wildcard origin", with(map[string]string{"CORS_ORIGINS": "*"}), "wildcard"},
		{"origin with trailing slash", with(map[string]string{"CORS_ORIGINS": "http://localhost:4200/"}), "invalid CORS_ORIGINS entry"},
		{"production without db password", with(map[string]string{"APP_ENV": "production"}), "DB_PASSWORD is required in production"},
		{"production with short jwt secret", with(map[string]string{
			"APP_ENV": "production", "DB_PASSWORD": "x", "JWT_SECRET": "short",
		}), "at least 32"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := load(t, tt.env)
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", tt.wantErr)
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("error = %q, want it to contain %q", err.Error(), tt.wantErr)
			}
		})
	}
}

func TestSecretsAreNotPrinted(t *testing.T) {
	cfg := Config{
		DB:  DatabaseConfig{Password: "db-secret-value"},
		JWT: JWTConfig{Secret: "jwt-secret-value"},
	}
	out := fmt.Sprintf("%v %+v", cfg, cfg)
	if strings.Contains(out, "db-secret-value") || strings.Contains(out, "jwt-secret-value") {
		t.Fatalf("secret leaked in output: %s", out)
	}
}
