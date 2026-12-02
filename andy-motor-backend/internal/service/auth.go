package service

import (
	"context"
	"log"
	"strings"
	"time"

	"github.com/elizi199id-cloud/andy-motor-backend/internal/apperror"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/auth"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/model"

	"golang.org/x/crypto/bcrypt"
)

const bcryptCost = 12

// UserFinder dipenuhi oleh repository.UserRepository.
// Pencarian yang tidak menemukan data mengembalikan (nil, nil).
type UserFinder interface {
	FindByUsername(ctx context.Context, username string) (*model.User, error)
	FindByID(ctx context.Context, id uint) (*model.User, error)
	UpdateLastLogin(ctx context.Context, id uint, at time.Time) error
}

// TokenIssuer dipenuhi oleh auth.TokenManager.
type TokenIssuer interface {
	Issue(userID uint) (string, time.Time, error)
	Parse(token string) (uint, error)
}

type LoginResult struct {
	Token     string
	ExpiresAt time.Time
	User      *model.User
}

type AuthService struct {
	users     UserFinder
	tokens    TokenIssuer
	dummyHash []byte
	now       func() time.Time
}

func NewAuthService(users UserFinder, tokens TokenIssuer) *AuthService {
	// Hash palsu dipakai saat username tidak ditemukan, agar waktu respons
	// tidak membocorkan apakah username itu ada.
	dummy, err := bcrypt.GenerateFromPassword([]byte("dummy-password-for-timing"), bcryptCost)
	if err != nil {
		log.Printf("auth: failed to prepare dummy hash: %v", err)
	}
	return &AuthService{users: users, tokens: tokens, dummyHash: dummy, now: time.Now}
}

// HashPassword menghasilkan hash bcrypt untuk password.
func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

// NormalizeUsername menyeragamkan username agar login tidak peka huruf besar/kecil.
func NormalizeUsername(username string) string {
	return strings.ToLower(strings.TrimSpace(username))
}

func (s *AuthService) Login(ctx context.Context, username, password string) (LoginResult, error) {
	user, err := s.users.FindByUsername(ctx, NormalizeUsername(username))
	if err != nil {
		return LoginResult{}, apperror.Internal(err)
	}

	hash := s.dummyHash
	if user != nil {
		hash = []byte(user.PasswordHash)
	}
	passwordErr := bcrypt.CompareHashAndPassword(hash, []byte(password))

	if user == nil || passwordErr != nil {
		return LoginResult{}, apperror.Unauthorized("Username atau password salah")
	}
	if user.Status != model.UserStatusActive {
		return LoginResult{}, apperror.Forbidden("Akun Anda dinonaktifkan. Hubungi admin")
	}

	token, expiresAt, err := s.tokens.Issue(user.ID)
	if err != nil {
		return LoginResult{}, apperror.Internal(err)
	}

	now := s.now()
	if err := s.users.UpdateLastLogin(ctx, user.ID, now); err != nil {
		// Gagal mencatat login terakhir tidak boleh menggagalkan login.
		log.Printf("auth: failed to update last login for user %d: %v", user.ID, err)
	} else {
		user.LastLoginAt = &now
	}

	return LoginResult{Token: token, ExpiresAt: expiresAt, User: user}, nil
}

// Authenticate memverifikasi token dan memastikan user masih ada dan aktif.
// Role dibaca dari database, bukan dari token.
func (s *AuthService) Authenticate(ctx context.Context, token string) (auth.Principal, error) {
	id, err := s.tokens.Parse(token)
	if err != nil {
		return auth.Principal{}, apperror.Unauthorized("Token tidak valid atau sudah kedaluwarsa")
	}

	user, err := s.users.FindByID(ctx, id)
	if err != nil {
		return auth.Principal{}, apperror.Internal(err)
	}
	if user == nil || user.Status != model.UserStatusActive {
		return auth.Principal{}, apperror.Unauthorized("Sesi tidak valid, silakan login kembali")
	}

	return auth.Principal{
		UserID:   user.ID,
		Username: user.Username,
		Role:     user.Role,
	}, nil
}

func (s *AuthService) Me(ctx context.Context, id uint) (*model.User, error) {
	user, err := s.users.FindByID(ctx, id)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if user == nil {
		return nil, apperror.NotFound("Pengguna tidak ditemukan")
	}
	return user, nil
}
