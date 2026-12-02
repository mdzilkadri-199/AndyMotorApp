package service

import (
	"context"
	"fmt"
	"log"
	"regexp"

	"github.com/elizi199id-cloud/andy-motor-backend/internal/model"
)

var usernamePattern = regexp.MustCompile(`^[a-z0-9_.]{3,20}$`)

// UserCreator dipenuhi oleh repository.UserRepository.
type UserCreator interface {
	Count(ctx context.Context) (int64, error)
	Create(ctx context.Context, user *model.User) error
}

type AdminSeed struct {
	Name     string
	Username string
	Email    string
	Password string
}

// SeedAdmin membuat admin pertama hanya jika belum ada user sama sekali.
// Jika seed tidak dikonfigurasi, fungsi ini tidak melakukan apa-apa.
func SeedAdmin(ctx context.Context, repo UserCreator, seed AdminSeed) error {
	if seed.Username == "" && seed.Password == "" {
		return nil
	}

	count, err := repo.Count(ctx)
	if err != nil {
		return fmt.Errorf("seed admin: count users: %w", err)
	}
	if count > 0 {
		return nil
	}

	username := NormalizeUsername(seed.Username)
	if !usernamePattern.MatchString(username) {
		return fmt.Errorf("seed admin: invalid username (3-20 chars: letters, digits, dot, underscore)")
	}

	hash, err := HashPassword(seed.Password)
	if err != nil {
		return fmt.Errorf("seed admin: hash password: %w", err)
	}

	user := &model.User{
		Name:         seed.Name,
		Username:     username,
		Email:        seed.Email,
		PasswordHash: hash,
		Role:         model.RoleAdmin,
		Status:       model.UserStatusActive,
	}
	if err := repo.Create(ctx, user); err != nil {
		return fmt.Errorf("seed admin: create user: %w", err)
	}

	log.Printf("seed admin: created initial admin %q", username)
	return nil
}
