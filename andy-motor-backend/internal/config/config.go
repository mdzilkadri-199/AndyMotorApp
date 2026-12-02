package config

import (
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

const (
	EnvDevelopment = "development"
	EnvProduction  = "production"
)

const (
	minProductionJWTSecretLength = 32
	minDevJWTSecretLength        = 16
)

var validSSLModes = map[string]bool{
	"disable":     true,
	"allow":       true,
	"prefer":      true,
	"require":     true,
	"verify-ca":   true,
	"verify-full": true,
}

type Config struct {
	App  AppConfig
	DB   DatabaseConfig
	JWT  JWTConfig
	CORS CORSConfig
	Seed SeedConfig
}

type SeedConfig struct {
	AdminName     string
	AdminUsername string
	AdminEmail    string
	AdminPassword string
}

func (s SeedConfig) String() string {
	return fmt.Sprintf("{AdminName:%s AdminUsername:%s AdminEmail:%s AdminPassword:[REDACTED]}",
		s.AdminName, s.AdminUsername, s.AdminEmail)
}

type AppConfig struct {
	Env  string
	Port int
}

type DatabaseConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	Name     string
	SSLMode  string
}

type JWTConfig struct {
	Secret    string
	ExpiresIn time.Duration
}

type CORSConfig struct {
	Origins []string
}

func (c Config) IsProduction() bool {
	return c.App.Env == EnvProduction
}

func (d DatabaseConfig) String() string {
	return fmt.Sprintf("{Host:%s Port:%d User:%s Password:[REDACTED] Name:%s SSLMode:%s}",
		d.Host, d.Port, d.User, d.Name, d.SSLMode)
}

func (j JWTConfig) String() string {
	return fmt.Sprintf("{Secret:[REDACTED] ExpiresIn:%s}", j.ExpiresIn)
}

func Load() (Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return Config{}, fmt.Errorf("failed to read .env file: %w", err)
	}
	return fromEnv()
}

func fromEnv() (Config, error) {
	l := &loader{}

	env := strings.ToLower(l.text("APP_ENV", EnvDevelopment))

	corsRaw := ""
	if env == EnvDevelopment {
		corsRaw = "http://localhost:4200"
	}
	if value, ok := os.LookupEnv("CORS_ORIGINS"); ok {
		corsRaw = value
	}

	cfg := Config{
		App: AppConfig{
			Env:  env,
			Port: l.port("APP_PORT", 8080),
		},
		DB: DatabaseConfig{
			Host:     optional("DB_HOST"),
			Port:     l.port("DB_PORT", 5432),
			User:     optional("DB_USER"),
			Password: os.Getenv("DB_PASSWORD"),
			Name:     optional("DB_NAME"),
			SSLMode:  strings.ToLower(l.text("DB_SSLMODE", "disable")),
		},
		JWT: JWTConfig{
			Secret:    optional("JWT_SECRET"),
			ExpiresIn: l.duration("JWT_EXPIRES_IN", "24h"),
		},
		CORS: CORSConfig{
			Origins: splitCSV(corsRaw),
		},
		Seed: SeedConfig{
			AdminName:     optional("SEED_ADMIN_NAME"),
			AdminUsername: strings.ToLower(optional("SEED_ADMIN_USERNAME")),
			AdminEmail:    optional("SEED_ADMIN_EMAIL"),
			AdminPassword: os.Getenv("SEED_ADMIN_PASSWORD"),
		},
	}

	return cfg, errors.Join(l.errs...)
}

func (c Config) Validate() error {
	var errs []error
	add := func(format string, args ...any) {
		errs = append(errs, fmt.Errorf(format, args...))
	}

	switch c.App.Env {
	case EnvDevelopment, EnvProduction:
	default:
		add("invalid APP_ENV %q: expected %q or %q", c.App.Env, EnvDevelopment, EnvProduction)
	}

	if c.DB.Host == "" {
		add("DB_HOST is required")
	}
	if c.DB.User == "" {
		add("DB_USER is required")
	}
	if c.DB.Name == "" {
		add("DB_NAME is required")
	}
	if c.IsProduction() && c.DB.Password == "" {
		add("DB_PASSWORD is required in production")
	}
	if !validSSLModes[c.DB.SSLMode] {
		add("invalid DB_SSLMODE %q: expected one of disable, allow, prefer, require, verify-ca, verify-full", c.DB.SSLMode)
	}

	for _, origin := range c.CORS.Origins {
		if err := validateOrigin(origin); err != nil {
			errs = append(errs, err)
		}
	}

	if c.JWT.ExpiresIn <= 0 {
		add("invalid JWT_EXPIRES_IN: must be greater than zero")
	}

	switch {
	case c.JWT.Secret == "":
		add("JWT_SECRET is required")
	case c.IsProduction() && len(c.JWT.Secret) < minProductionJWTSecretLength:
		add("invalid JWT_SECRET: must be at least %d characters in production", minProductionJWTSecretLength)
	case len(c.JWT.Secret) < minDevJWTSecretLength:
		add("invalid JWT_SECRET: must be at least %d characters", minDevJWTSecretLength)
	}

	if (c.Seed.AdminUsername != "") != (c.Seed.AdminPassword != "") {
		add("SEED_ADMIN_USERNAME and SEED_ADMIN_PASSWORD must be set together")
	}
	if c.Seed.AdminPassword != "" && (len(c.Seed.AdminPassword) < 8 || len(c.Seed.AdminPassword) > 72) {
		add("invalid SEED_ADMIN_PASSWORD: must be 8-72 characters")
	}

	return errors.Join(errs...)
}

func validateOrigin(origin string) error {
	if origin == "*" {
		return errors.New(`invalid CORS_ORIGINS: wildcard "*" is not supported, list explicit origins`)
	}
	u, err := url.Parse(origin)
	if err != nil ||
		(u.Scheme != "http" && u.Scheme != "https") ||
		u.Host == "" || u.User != nil ||
		u.Path != "" || u.RawQuery != "" || u.Fragment != "" {
		return fmt.Errorf("invalid CORS_ORIGINS entry %q: expected an origin like http://localhost:4200 (scheme and host only, no path or trailing slash)", origin)
	}
	return nil
}

type loader struct {
	errs []error
}

func (l *loader) fail(format string, args ...any) {
	l.errs = append(l.errs, fmt.Errorf(format, args...))
}

func (l *loader) text(key, fallback string) string {
	value, ok := os.LookupEnv(key)
	if !ok {
		return fallback
	}
	value = strings.TrimSpace(value)
	if value == "" {
		l.fail("invalid %s: value is empty (remove it to use the default %q)", key, fallback)
		return fallback
	}
	return value
}

func (l *loader) port(key string, fallback int) int {
	raw := l.text(key, strconv.Itoa(fallback))
	port, err := strconv.Atoi(raw)
	if err != nil || port < 1 || port > 65535 {
		l.fail("invalid %s: expected a valid port number (1-65535), got %q", key, raw)
		return fallback
	}
	return port
}

func (l *loader) duration(key, fallback string) time.Duration {
	raw := l.text(key, fallback)
	d, err := time.ParseDuration(raw)
	if err != nil {
		l.fail("invalid %s: expected a duration such as 15m or 24h, got %q", key, raw)
		return 0
	}
	return d
}

func optional(key string) string {
	return strings.TrimSpace(os.Getenv(key))
}

func splitCSV(value string) []string {
	var result []string
	for _, part := range strings.Split(value, ",") {
		if part = strings.TrimSpace(part); part != "" {
			result = append(result, part)
		}
	}
	return result
}
