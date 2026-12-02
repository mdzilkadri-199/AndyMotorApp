package service

import (
	"context"
	"testing"
	"time"

	"github.com/elizi199id-cloud/andy-motor-backend/internal/apperror"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/auth"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/model"
)

type fakeUsers struct {
	users     map[uint]*model.User
	lastLogin map[uint]time.Time
}

func (f *fakeUsers) FindByUsername(_ context.Context, username string) (*model.User, error) {
	for _, u := range f.users {
		if u.Username == username {
			return u, nil
		}
	}
	return nil, nil
}

func (f *fakeUsers) FindByID(_ context.Context, id uint) (*model.User, error) {
	return f.users[id], nil
}

func (f *fakeUsers) UpdateLastLogin(_ context.Context, id uint, at time.Time) error {
	f.lastLogin[id] = at
	return nil
}

func newTestUser(t *testing.T, id uint, username, password string, status model.UserStatus) *model.User {
	t.Helper()
	hash, err := HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	return &model.User{
		BaseModel:    model.BaseModel{ID: id},
		Name:         "Test " + username,
		Username:     username,
		Email:        username + "@test.local",
		PasswordHash: hash,
		Role:         model.RoleKasir,
		Status:       status,
	}
}

func newTestAuth(users ...*model.User) (*AuthService, *fakeUsers) {
	repo := &fakeUsers{users: map[uint]*model.User{}, lastLogin: map[uint]time.Time{}}
	for _, u := range users {
		repo.users[u.ID] = u
	}
	tokens := auth.NewTokenManager("test-secret-test-secret-test-secret-123", time.Hour)
	return NewAuthService(repo, tokens), repo
}

func assertKind(t *testing.T, err error, want apperror.Kind) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected error of kind %v, got nil", want)
	}
	if got := apperror.From(err).Kind; got != want {
		t.Fatalf("error kind = %v, want %v", got, want)
	}
}

func TestLogin(t *testing.T) {
	svc, repo := newTestAuth(
		newTestUser(t, 1, "rina", "rahasia123", model.UserStatusActive),
		newTestUser(t, 2, "dedi", "rahasia123", model.UserStatusInactive),
	)
	ctx := context.Background()

	t.Run("sukses, username tidak peka huruf besar", func(t *testing.T) {
		result, err := svc.Login(ctx, "  RINA ", "rahasia123")
		if err != nil {
			t.Fatalf("Login() error = %v", err)
		}
		if result.Token == "" || result.User.ID != 1 {
			t.Fatalf("unexpected result: %+v", result)
		}
		if repo.lastLogin[1].IsZero() {
			t.Fatal("last login was not recorded")
		}
	})

	t.Run("password salah", func(t *testing.T) {
		_, err := svc.Login(ctx, "rina", "salah")
		assertKind(t, err, apperror.KindUnauthorized)
	})

	t.Run("username tidak ada", func(t *testing.T) {
		_, err := svc.Login(ctx, "tidakada", "rahasia123")
		assertKind(t, err, apperror.KindUnauthorized)
	})

	t.Run("akun nonaktif dengan password benar", func(t *testing.T) {
		_, err := svc.Login(ctx, "dedi", "rahasia123")
		assertKind(t, err, apperror.KindForbidden)
	})

	t.Run("akun nonaktif dengan password salah tetap generik", func(t *testing.T) {
		_, err := svc.Login(ctx, "dedi", "salah")
		assertKind(t, err, apperror.KindUnauthorized)
	})
}

func TestAuthenticate(t *testing.T) {
	user := newTestUser(t, 1, "rina", "rahasia123", model.UserStatusActive)
	svc, repo := newTestAuth(user)
	ctx := context.Background()

	result, err := svc.Login(ctx, "rina", "rahasia123")
	if err != nil {
		t.Fatal(err)
	}

	t.Run("token valid", func(t *testing.T) {
		p, err := svc.Authenticate(ctx, result.Token)
		if err != nil {
			t.Fatalf("Authenticate() error = %v", err)
		}
		if p.UserID != 1 || p.Role != model.RoleKasir {
			t.Fatalf("unexpected principal: %+v", p)
		}
	})

	t.Run("token sampah", func(t *testing.T) {
		_, err := svc.Authenticate(ctx, "bukan-token")
		assertKind(t, err, apperror.KindUnauthorized)
	})

	t.Run("user dinonaktifkan setelah login", func(t *testing.T) {
		repo.users[1].Status = model.UserStatusInactive
		_, err := svc.Authenticate(ctx, result.Token)
		assertKind(t, err, apperror.KindUnauthorized)
	})

	t.Run("user dihapus", func(t *testing.T) {
		delete(repo.users, 1)
		_, err := svc.Authenticate(ctx, result.Token)
		assertKind(t, err, apperror.KindUnauthorized)
	})
}
