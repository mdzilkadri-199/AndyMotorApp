package app

import (
	"context"
	"fmt"
	"log"

	"github.com/elizi199id-cloud/andy-motor-backend/internal/config"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/model"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/repository"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/service"

	"gorm.io/gorm"
)

func SeedAdmin(ctx context.Context, cfg *config.Config, db *gorm.DB) error {
	userRepo := repository.NewUserRepository(db)
	count, err := userRepo.Count(ctx)
	if err != nil {
		return fmt.Errorf("gagal menghitung jumlah user: %w", err)
	}

	if count > 0 {
		log.Println("seeder: data user sudah ada, melewati pembuatan admin default.")
		return nil
	}

	hashedPassword, err := service.HashPassword(cfg.Seed.AdminPassword)
	if err != nil {
		return fmt.Errorf("gagal melakukan hashing password admin: %w", err)
	}

	admin := &model.User{
		Name:         cfg.Seed.AdminName,
		Username:     cfg.Seed.AdminUsername,
		Email:        cfg.Seed.AdminEmail,
		PasswordHash: hashedPassword,
		Role:         model.RoleAdmin,
		Status:       model.UserStatusActive,
	}

	if err := userRepo.Create(ctx, admin); err != nil {
		return fmt.Errorf("gagal menyimpan akun admin default: %w", err)
	}

	log.Printf("seeder: akun admin berhasil dibuat (username=%s)", cfg.Seed.AdminUsername)
	return nil
}
