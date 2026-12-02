package main

import (
	"context"
	"fmt"
	"log"

	"github.com/elizi199id-cloud/andy-motor-backend/internal/app"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/config"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/database"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/model"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load configuration:\n%w", err)
	}
	if err := cfg.Validate(); err != nil {
		return fmt.Errorf("invalid configuration:\n%w", err)
	}

	db, err := database.Connect(cfg)
	if err != nil {
		return err
	}
	defer func() {
		if err := database.Close(db); err != nil {
			log.Printf("failed to close database: %v", err)
		}
	}()
	log.Printf("database terhubung (host=%s port=%d database=%s)", cfg.DB.Host, cfg.DB.Port, cfg.DB.Name)

	// --- PENEMPATAN MIGRASI DAN SEEDING DI SINI ---
	if err := database.Migrate(db,
		&model.User{},
		&model.Customer{},
		&model.Vehicle{},
		&model.Sparepart{},
		&model.ServiceItem{},
		&model.Sale{},
		&model.SaleItem{},
		&model.StockMovement{},
		&model.ServiceOrder{},
		&model.ServiceOrderItem{},
		&model.Payment{},
	); err != nil {
		return fmt.Errorf("gagal melakukan migrasi database: %w", err)
	}
	// Menggunakan &cfg karena SeedAdmin membutuhkan *config.Config
	if err := app.SeedAdmin(context.Background(), &cfg, db); err != nil {
		return fmt.Errorf("gagal melakukan seed admin: %w", err)
	}
	// ----------------------------------------------

	// Menggunakan &cfg karena NewRouter membutuhkan *config.Config
	r := app.NewRouter(&cfg, db)

	addr := fmt.Sprintf(":%d", cfg.App.Port)
	log.Printf("Andy Motor API berjalan (env=%s) di %s", cfg.App.Env, addr)

	if err := r.Run(addr); err != nil {
		return fmt.Errorf("server gagal berjalan: %w", err)
	}
	return nil
}
