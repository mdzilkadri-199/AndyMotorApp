//go:build integration
// +build integration

// Tes ini butuh PostgreSQL yang berjalan dan .env yang terisi (DB_USER, DB_PASSWORD, dst).
// Jalankan: go test -tags=integration ./internal/database -v

package database

import (
	"context"
	"testing"
	"time"

	"github.com/elizi199id-cloud/andy-motor-backend/internal/config"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/model"

	"github.com/joho/godotenv"
	"gorm.io/gorm"
)

// baseModelProbe hanya ada di tes ini untuk memeriksa BaseModel. Bukan model bisnis.
type baseModelProbe struct {
	model.BaseModel
	Name string
}

func connectForTest(t *testing.T) *gorm.DB {
	t.Helper()

	_ = godotenv.Load("../../.env") // .env ada di root project
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("config: %v", err)
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("config: %v", err)
	}

	db, err := Connect(cfg)
	if err != nil {
		t.Fatalf("cannot connect to PostgreSQL (is it running and is .env filled in?): %v", err)
	}
	t.Cleanup(func() { _ = Close(db) })
	return db
}

func TestConnectAndPing(t *testing.T) {
	db := connectForTest(t)

	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("db.DB(): %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := sqlDB.PingContext(ctx); err != nil {
		t.Fatalf("ping: %v", err)
	}

	var one int
	if err := db.Raw("SELECT 1").Scan(&one).Error; err != nil || one != 1 {
		t.Fatalf("SELECT 1 = %d, err = %v", one, err)
	}
}

// Seluruh tes berjalan di dalam transaksi yang di-rollback, jadi tidak ada tabel atau data tersisa.
func TestBaseModelAndMigrate(t *testing.T) {
	db := connectForTest(t)

	tx := db.Begin()
	if tx.Error != nil {
		t.Fatalf("begin: %v", tx.Error)
	}
	defer tx.Rollback()

	if err := Migrate(tx, &baseModelProbe{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if !tx.Migrator().HasTable(&baseModelProbe{}) {
		t.Fatal("table was not created")
	}

	probe := baseModelProbe{Name: "probe"}
	if err := tx.Create(&probe).Error; err != nil {
		t.Fatalf("create: %v", err)
	}
	if probe.ID == 0 || probe.CreatedAt.IsZero() || probe.UpdatedAt.IsZero() {
		t.Fatalf("base fields not populated: %+v", probe.BaseModel)
	}

	if err := tx.Delete(&probe).Error; err != nil {
		t.Fatalf("delete: %v", err)
	}

	var visible, all int64
	if err := tx.Model(&baseModelProbe{}).Count(&visible).Error; err != nil {
		t.Fatalf("count visible rows: %v", err)
	}
	if err := tx.Unscoped().Model(&baseModelProbe{}).Count(&all).Error; err != nil {
		t.Fatalf("count all rows: %v", err)
	}
	if visible != 0 || all != 1 {
		t.Fatalf("soft delete: visible=%d all=%d, want 0 and 1", visible, all)
	}
}
