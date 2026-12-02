package database

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/elizi199id-cloud/andy-motor-backend/internal/config"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Nilai awal yang sederhana untuk development. Belum diekspos ke .env;
// jika perlu dituning untuk production, pindahkan ke konfigurasi.
const (
	maxOpenConns    = 10
	maxIdleConns    = 5
	connMaxLifetime = 30 * time.Minute
	connMaxIdleTime = 10 * time.Minute
	connectTimeout  = 5 * time.Second
)

// Connect membuka koneksi GORM ke PostgreSQL dan memastikan database benar-benar bisa diakses.
func Connect(cfg config.Config) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(buildDSN(cfg.DB)), &gorm.Config{
		Logger:               newLogger(cfg),
		NowFunc:              func() time.Time { return time.Now().UTC() },
		DisableAutomaticPing: true, // ping dilakukan sekali, eksplisit, dengan timeout
	})
	if err != nil {
		return nil, connectError(cfg.DB, err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, connectError(cfg.DB, err)
	}
	sqlDB.SetMaxOpenConns(maxOpenConns)
	sqlDB.SetMaxIdleConns(maxIdleConns)
	sqlDB.SetConnMaxLifetime(connMaxLifetime)
	sqlDB.SetConnMaxIdleTime(connMaxIdleTime)

	ctx, cancel := context.WithTimeout(context.Background(), connectTimeout)
	defer cancel()
	if err := sqlDB.PingContext(ctx); err != nil {
		_ = sqlDB.Close()
		return nil, connectError(cfg.DB, err)
	}

	return db, nil
}

// Close menutup connection pool.
func Close(db *gorm.DB) error {
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

// buildDSN membuat DSN berbentuk URL. net/url meng-escape karakter khusus pada
// user dan password. Hasilnya berisi password, jadi JANGAN pernah dicetak atau di-log.
func buildDSN(db config.DatabaseConfig) string {
	u := url.URL{
		Scheme: "postgres",
		Host:   net.JoinHostPort(db.Host, strconv.Itoa(db.Port)),
		Path:   "/" + db.Name,
	}
	if db.Password != "" {
		u.User = url.UserPassword(db.User, db.Password)
	} else {
		u.User = url.User(db.User)
	}

	q := url.Values{}
	q.Set("sslmode", db.SSLMode)
	q.Set("connect_timeout", strconv.Itoa(int(connectTimeout.Seconds())))
	q.Set("TimeZone", "UTC")
	u.RawQuery = q.Encode()

	return u.String()
}

// connectError menyusun pesan error yang aman: tanpa password, dan tanpa rantai error asli
// karena teksnya bisa memuat credential.
func connectError(db config.DatabaseConfig, err error) error {
	detail := err.Error()
	if db.Password != "" {
		for _, secret := range passwordForms(db.Password) {
			detail = strings.ReplaceAll(detail, secret, "[REDACTED]")
		}
	}
	return fmt.Errorf("failed to connect to database (host=%s port=%d database=%s user=%s): %s",
		db.Host, db.Port, db.Name, db.User, detail)
}

// passwordForms mengembalikan bentuk-bentuk password yang mungkin muncul di teks error.
func passwordForms(password string) []string {
	userinfo := strings.TrimPrefix(url.UserPassword("u", password).String(), "u:")
	return []string{
		password,
		userinfo,
		url.QueryEscape(password),
		url.PathEscape(password),
	}
}

func newLogger(cfg config.Config) logger.Interface {
	level := logger.Info // development: tampilkan SQL untuk debugging
	if cfg.IsProduction() {
		level = logger.Warn
	}
	return logger.New(log.Default(), logger.Config{
		SlowThreshold:             200 * time.Millisecond,
		LogLevel:                  level,
		IgnoreRecordNotFoundError: true,
		ParameterizedQueries:      true, // nilai parameter tidak ikut dicetak
		Colorful:                  !cfg.IsProduction(),
	})
}
