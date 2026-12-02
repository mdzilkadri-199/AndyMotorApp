package database

import (
	"errors"
	"net/url"
	"strings"
	"testing"

	"github.com/elizi199id-cloud/andy-motor-backend/internal/config"
)

func TestBuildDSNEscapesSpecialCharacters(t *testing.T) {
	db := config.DatabaseConfig{
		Host:     "localhost",
		Port:     5432,
		User:     "app user",
		Password: "p@ss word/#?%",
		Name:     "andy_motor",
		SSLMode:  "disable",
	}

	u, err := url.Parse(buildDSN(db))
	if err != nil {
		t.Fatalf("DSN is not a valid URL: %v", err)
	}

	password, _ := u.User.Password()
	if u.User.Username() != db.User || password != db.Password {
		t.Errorf("credentials did not survive escaping: user=%q password=%q", u.User.Username(), password)
	}
	if u.Hostname() != "localhost" || u.Port() != "5432" || u.Path != "/andy_motor" {
		t.Errorf("unexpected host/port/path: %s", u.Redacted())
	}
	if u.Query().Get("sslmode") != "disable" {
		t.Errorf("sslmode = %q, want disable", u.Query().Get("sslmode"))
	}
}

func TestConnectErrorRedactsPassword(t *testing.T) {
	db := config.DatabaseConfig{Host: "h", Port: 5432, User: "u", Password: "S3c@ret%pass", Name: "d"}
	raw := errors.New("cannot parse postgres://u:" + url.QueryEscape(db.Password) + "@h/d (password was S3c@ret%pass)")

	msg := connectError(db, raw).Error()

	if strings.Contains(msg, "S3c@ret%pass") || strings.Contains(msg, url.QueryEscape("S3c@ret%pass")) {
		t.Fatalf("password leaked in error: %s", msg)
	}
	if !strings.Contains(msg, "failed to connect to database") {
		t.Errorf("unexpected message: %s", msg)
	}
}

// Port 1 di localhost tidak punya listener, jadi koneksi langsung ditolak.
// Tes ini membuktikan kegagalan koneksi benar-benar menjadi error (tanpa PostgreSQL).
func TestConnectFailsWhenDatabaseUnreachable(t *testing.T) {
	cfg := config.Config{
		App: config.AppConfig{Env: config.EnvDevelopment, Port: 8080},
		DB: config.DatabaseConfig{
			Host:     "127.0.0.1",
			Port:     1,
			User:     "postgres",
			Password: "unit-test-password",
			Name:     "andy_motor",
			SSLMode:  "disable",
		},
	}

	db, err := Connect(cfg)
	if err == nil {
		_ = Close(db)
		t.Fatal("expected an error, got nil")
	}
	if !strings.Contains(err.Error(), "failed to connect to database") {
		t.Errorf("unexpected message: %v", err)
	}
	if strings.Contains(err.Error(), "unit-test-password") {
		t.Errorf("password leaked in error: %v", err)
	}
}

func TestMigrateWithoutModelsIsNoop(t *testing.T) {
	if err := Migrate(nil); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
