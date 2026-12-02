package service

import (
	"context"
	"strings"
	"testing"

	"github.com/elizi199id-cloud/andy-motor-backend/internal/apperror"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/dto"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/model"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/repository"

	"golang.org/x/crypto/bcrypt"
)

// memUserStore adalah UserStore in-memory untuk unit test.
type memUserStore struct {
	users  map[uint]*model.User
	nextID uint
}

func newMemUserStore() *memUserStore {
	return &memUserStore{users: map[uint]*model.User{}, nextID: 1}
}

func (m *memUserStore) FindByID(_ context.Context, id uint) (*model.User, error) {
	if u, ok := m.users[id]; ok {
		cp := *u
		return &cp, nil
	}
	return nil, nil
}

func (m *memUserStore) FindByUsername(_ context.Context, username string) (*model.User, error) {
	for _, u := range m.users {
		if u.Username == username {
			cp := *u
			return &cp, nil
		}
	}
	return nil, nil
}

func (m *memUserStore) FindByEmail(_ context.Context, email string) (*model.User, error) {
	for _, u := range m.users {
		if strings.EqualFold(u.Email, email) {
			cp := *u
			return &cp, nil
		}
	}
	return nil, nil
}

func (m *memUserStore) Create(_ context.Context, u *model.User) error {
	u.ID = m.nextID
	m.nextID++
	cp := *u
	m.users[u.ID] = &cp
	return nil
}

func (m *memUserStore) List(_ context.Context, _ repository.UserFilter) ([]model.User, error) {
	out := []model.User{}
	for _, u := range m.users {
		out = append(out, *u)
	}
	return out, nil
}

func (m *memUserStore) UpdateProfile(_ context.Context, id uint, name, email string, role model.Role, status model.UserStatus) error {
	u := m.users[id]
	u.Name, u.Email, u.Role, u.Status = name, email, role, status
	return nil
}

func (m *memUserStore) UpdateStatus(_ context.Context, id uint, status model.UserStatus) error {
	m.users[id].Status = status
	return nil
}

func (m *memUserStore) UpdatePasswordHash(_ context.Context, id uint, hash string) error {
	m.users[id].PasswordHash = hash
	return nil
}

func kindOf(err error) apperror.Kind { return apperror.From(err).Kind }

func newUserReq(username, email, role string) dto.CreateUserRequest {
	return dto.CreateUserRequest{
		Name: "Tes " + username, Username: username, Email: email,
		Password: "Rahasia123", Role: role,
	}
}

func TestUserService_Create(t *testing.T) {
	ctx := context.Background()
	svc := NewUserService(newMemUserStore())

	t.Run("validasi", func(t *testing.T) {
		bad := []dto.CreateUserRequest{
			{Name: "", Username: "budi", Email: "budi@x.id", Password: "Rahasia123", Role: "kasir"},
			{Name: "Budi", Username: "b", Email: "budi@x.id", Password: "Rahasia123", Role: "kasir"},
			{Name: "Budi", Username: "budi", Email: "bukan-email", Password: "Rahasia123", Role: "kasir"},
			{Name: "Budi", Username: "budi", Email: "budi@x.id", Password: "pendek", Role: "kasir"},
			{Name: "Budi", Username: "budi", Email: "budi@x.id", Password: "Rahasia123", Role: "bos"},
		}
		for i, req := range bad {
			_, err := svc.Create(ctx, req)
			if err == nil || kindOf(err) != apperror.KindValidation {
				t.Fatalf("kasus %d: harusnya validasi gagal, err=%v", i, err)
			}
		}
	})

	t.Run("sukses dan duplikat", func(t *testing.T) {
		u, err := svc.Create(ctx, newUserReq("  Budi  ", "Budi@X.id", "kasir"))
		if err != nil {
			t.Fatal(err)
		}
		if u.Username != "budi" || u.Email != "budi@x.id" || u.Status != model.UserStatusActive {
			t.Fatalf("user = %+v", u)
		}
		if u.PasswordHash == "Rahasia123" ||
			bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte("Rahasia123")) != nil {
			t.Fatal("password harus tersimpan sebagai hash bcrypt yang cocok")
		}
		if _, err := svc.Create(ctx, newUserReq("budi", "lain@x.id", "kasir")); kindOf(err) != apperror.KindConflict {
			t.Fatalf("username duplikat harusnya conflict, err=%v", err)
		}
		if _, err := svc.Create(ctx, newUserReq("budi2", "budi@x.id", "kasir")); kindOf(err) != apperror.KindConflict {
			t.Fatalf("email duplikat harusnya conflict, err=%v", err)
		}
	})
}

func TestUserService_AturanAkunSendiri(t *testing.T) {
	ctx := context.Background()
	store := newMemUserStore()
	svc := NewUserService(store)

	admin, err := svc.Create(ctx, newUserReq("admin2", "admin2@x.id", "admin"))
	if err != nil {
		t.Fatal(err)
	}
	other, err := svc.Create(ctx, newUserReq("kasir1", "kasir1@x.id", "kasir"))
	if err != nil {
		t.Fatal(err)
	}

	// Menurunkan role sendiri ditolak.
	_, err = svc.Update(ctx, admin.ID, admin.ID, dto.UpdateUserRequest{
		Name: admin.Name, Email: admin.Email, Role: "kasir", Status: "aktif"})
	if kindOf(err) != apperror.KindConflict {
		t.Fatalf("ubah role sendiri harusnya conflict, err=%v", err)
	}
	// Update tanpa perubahan role/status boleh.
	if _, err := svc.Update(ctx, admin.ID, admin.ID, dto.UpdateUserRequest{
		Name: "Nama Baru", Email: admin.Email, Role: "admin", Status: "aktif"}); err != nil {
		t.Fatalf("update nama sendiri harusnya boleh: %v", err)
	}
	// Menonaktifkan diri sendiri ditolak.
	if _, err := svc.SetStatus(ctx, admin.ID, admin.ID, "nonaktif"); kindOf(err) != apperror.KindConflict {
		t.Fatalf("nonaktifkan diri sendiri harusnya conflict, err=%v", err)
	}
	// Menonaktifkan user lain boleh.
	u, err := svc.SetStatus(ctx, admin.ID, other.ID, "nonaktif")
	if err != nil || u.Status != model.UserStatusInactive {
		t.Fatalf("nonaktifkan user lain gagal: %v", err)
	}
	// Status tidak valid / user tidak ada.
	if _, err := svc.SetStatus(ctx, admin.ID, other.ID, "hilang"); err == nil {
		t.Fatal("status tidak valid harusnya error")
	}
	if _, err := svc.SetStatus(ctx, admin.ID, 999, "aktif"); kindOf(err) != apperror.KindNotFound {
		t.Fatalf("user tidak ada harusnya not found, err=%v", err)
	}
}

func TestUserService_Password(t *testing.T) {
	ctx := context.Background()
	store := newMemUserStore()
	svc := NewUserService(store)
	u, err := svc.Create(ctx, newUserReq("kasir2", "kasir2@x.id", "kasir"))
	if err != nil {
		t.Fatal(err)
	}

	if err := svc.ChangePassword(ctx, u.ID, "salah-total", "Terbaru123"); kindOf(err) != apperror.KindValidation {
		t.Fatalf("password lama salah harusnya ditolak, err=%v", err)
	}
	if err := svc.ChangePassword(ctx, u.ID, "Rahasia123", "Rahasia123"); err == nil {
		t.Fatal("password baru sama dengan lama harusnya ditolak")
	}
	if err := svc.ChangePassword(ctx, u.ID, "Rahasia123", "pendek"); err == nil {
		t.Fatal("password baru terlalu pendek harusnya ditolak")
	}
	if err := svc.ChangePassword(ctx, u.ID, "Rahasia123", "Terbaru123"); err != nil {
		t.Fatal(err)
	}
	if bcrypt.CompareHashAndPassword([]byte(store.users[u.ID].PasswordHash), []byte("Terbaru123")) != nil {
		t.Fatal("hash baru harus cocok dengan password baru")
	}

	if err := svc.ResetPassword(ctx, u.ID, "pendek"); err == nil {
		t.Fatal("reset dengan password pendek harusnya ditolak")
	}
	if err := svc.ResetPassword(ctx, u.ID, "ResetBaru123"); err != nil {
		t.Fatal(err)
	}
	if err := svc.ResetPassword(ctx, 999, "ResetBaru123"); kindOf(err) != apperror.KindNotFound {
		t.Fatalf("user tidak ada harusnya not found, err=%v", err)
	}
}
