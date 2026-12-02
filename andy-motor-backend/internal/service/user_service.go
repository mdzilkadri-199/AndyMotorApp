package service

import (
	"context"
	"net/mail"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/elizi199id-cloud/andy-motor-backend/internal/apperror"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/dto"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/model"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/repository"

	"golang.org/x/crypto/bcrypt"
)

const (
	userMinPassword = 8
	userMaxPassword = 72 // batas bcrypt (byte)
)

var userUsernameRe = regexp.MustCompile(`^[a-z0-9._-]{3,50}$`)

// UserStore dipenuhi oleh repository.UserRepository.
// Pencarian yang tidak menemukan data mengembalikan (nil, nil).
type UserStore interface {
	FindByID(ctx context.Context, id uint) (*model.User, error)
	FindByUsername(ctx context.Context, username string) (*model.User, error)
	FindByEmail(ctx context.Context, email string) (*model.User, error)
	Create(ctx context.Context, user *model.User) error
	List(ctx context.Context, f repository.UserFilter) ([]model.User, error)
	UpdateProfile(ctx context.Context, id uint, name, email string, role model.Role, status model.UserStatus) error
	UpdateStatus(ctx context.Context, id uint, status model.UserStatus) error
	UpdatePasswordHash(ctx context.Context, id uint, hash string) error
}

type UserService struct {
	store UserStore
}

func NewUserService(store UserStore) *UserService {
	return &UserService{store: store}
}

// ---------- validasi ----------

func validUserStatus(s model.UserStatus) bool {
	return s == model.UserStatusActive || s == model.UserStatusInactive
}

func validateUserName(d map[string]string, name string) {
	if name == "" {
		d["name"] = "Nama wajib diisi"
	} else if utf8.RuneCountInString(name) > 100 {
		d["name"] = "Nama maksimal 100 karakter"
	}
}

func validateUserUsername(d map[string]string, username string) {
	if !userUsernameRe.MatchString(username) {
		d["username"] = "Username 3-50 karakter: huruf kecil, angka, titik, garis bawah, atau strip"
	}
}

func validateUserEmail(d map[string]string, email string) {
	if email == "" {
		d["email"] = "Email wajib diisi"
		return
	}
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email || len(email) > 100 {
		d["email"] = "Format email tidak valid"
	}
}

func validateUserPassword(d map[string]string, field, pw string) {
	switch {
	case len(pw) < userMinPassword:
		d[field] = "Password minimal 8 karakter"
	case len(pw) > userMaxPassword:
		d[field] = "Password maksimal 72 karakter"
	}
}

// ---------- helper ----------

func (s *UserService) mustFind(ctx context.Context, id uint) (*model.User, error) {
	user, err := s.store.FindByID(ctx, id)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if user == nil {
		return nil, apperror.NotFound("Pengguna tidak ditemukan")
	}
	return user, nil
}

func (s *UserService) ensureEmailFree(ctx context.Context, email string, exceptID uint) error {
	found, err := s.store.FindByEmail(ctx, email)
	if err != nil {
		return apperror.Internal(err)
	}
	if found != nil && found.ID != exceptID {
		return apperror.Conflict("Email sudah dipakai")
	}
	return nil
}

// ---------- use case ----------

func (s *UserService) Create(ctx context.Context, req dto.CreateUserRequest) (*model.User, error) {
	name := strings.TrimSpace(req.Name)
	username := NormalizeUsername(req.Username)
	email := strings.ToLower(strings.TrimSpace(req.Email))
	role := model.Role(req.Role)

	d := map[string]string{}
	validateUserName(d, name)
	validateUserUsername(d, username)
	validateUserEmail(d, email)
	validateUserPassword(d, "password", req.Password)
	if !role.Valid() {
		d["role"] = "Role harus admin, kasir, atau mekanik"
	}
	if len(d) > 0 {
		return nil, apperror.Validation("Data pengguna tidak valid", d)
	}

	existing, err := s.store.FindByUsername(ctx, username)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if existing != nil {
		return nil, apperror.Conflict("Username sudah dipakai")
	}
	if err := s.ensureEmailFree(ctx, email, 0); err != nil {
		return nil, err
	}

	hash, err := HashPassword(req.Password)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	user := &model.User{
		Name:         name,
		Username:     username,
		Email:        email,
		PasswordHash: hash,
		Role:         role,
		Status:       model.UserStatusActive,
	}
	if err := s.store.Create(ctx, user); err != nil {
		if apperror.IsUniqueViolation(err) {
			return nil, apperror.Conflict("Username sudah dipakai")
		}
		return nil, apperror.Internal(err)
	}
	return user, nil
}

func (s *UserService) List(ctx context.Context, role, status, q string) ([]model.User, error) {
	if role != "" && !model.Role(role).Valid() {
		return nil, apperror.BadRequest("Role tidak valid")
	}
	if status != "" && !validUserStatus(model.UserStatus(status)) {
		return nil, apperror.BadRequest("Status harus aktif atau nonaktif")
	}
	users, err := s.store.List(ctx, repository.UserFilter{Role: role, Status: status, Q: strings.TrimSpace(q)})
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return users, nil
}

func (s *UserService) Get(ctx context.Context, id uint) (*model.User, error) {
	return s.mustFind(ctx, id)
}

func (s *UserService) Update(ctx context.Context, actorID, id uint, req dto.UpdateUserRequest) (*model.User, error) {
	user, err := s.mustFind(ctx, id)
	if err != nil {
		return nil, err
	}

	name := strings.TrimSpace(req.Name)
	email := strings.ToLower(strings.TrimSpace(req.Email))
	role := model.Role(req.Role)
	status := model.UserStatus(req.Status)

	d := map[string]string{}
	validateUserName(d, name)
	validateUserEmail(d, email)
	if !role.Valid() {
		d["role"] = "Role harus admin, kasir, atau mekanik"
	}
	if !validUserStatus(status) {
		d["status"] = "Status harus aktif atau nonaktif"
	}
	if len(d) > 0 {
		return nil, apperror.Validation("Data pengguna tidak valid", d)
	}

	if id == actorID && (role != user.Role || status != user.Status) {
		return nil, apperror.Conflict("Anda tidak dapat mengubah role atau status akun sendiri")
	}
	if err := s.ensureEmailFree(ctx, email, id); err != nil {
		return nil, err
	}
	if err := s.store.UpdateProfile(ctx, id, name, email, role, status); err != nil {
		return nil, apperror.Internal(err)
	}
	return s.mustFind(ctx, id)
}

func (s *UserService) SetStatus(ctx context.Context, actorID, id uint, statusStr string) (*model.User, error) {
	status := model.UserStatus(statusStr)
	if !validUserStatus(status) {
		return nil, apperror.Validation("Data status tidak valid",
			map[string]string{"status": "Status harus aktif atau nonaktif"})
	}
	if _, err := s.mustFind(ctx, id); err != nil {
		return nil, err
	}
	if id == actorID && status != model.UserStatusActive {
		return nil, apperror.Conflict("Anda tidak dapat menonaktifkan akun sendiri")
	}
	if err := s.store.UpdateStatus(ctx, id, status); err != nil {
		return nil, apperror.Internal(err)
	}
	return s.mustFind(ctx, id)
}

// ResetPassword dipakai admin untuk mengganti password user lain.
func (s *UserService) ResetPassword(ctx context.Context, id uint, newPassword string) error {
	if _, err := s.mustFind(ctx, id); err != nil {
		return err
	}
	d := map[string]string{}
	validateUserPassword(d, "password", newPassword)
	if len(d) > 0 {
		return apperror.Validation("Password tidak valid", d)
	}
	hash, err := HashPassword(newPassword)
	if err != nil {
		return apperror.Internal(err)
	}
	if err := s.store.UpdatePasswordHash(ctx, id, hash); err != nil {
		return apperror.Internal(err)
	}
	return nil
}

// ChangePassword dipakai user untuk mengganti password sendiri.
func (s *UserService) ChangePassword(ctx context.Context, userID uint, oldPassword, newPassword string) error {
	user, err := s.mustFind(ctx, userID)
	if err != nil {
		return err
	}

	d := map[string]string{}
	if oldPassword == "" {
		d["old_password"] = "Password lama wajib diisi"
	}
	validateUserPassword(d, "new_password", newPassword)
	if len(d) > 0 {
		return apperror.Validation("Data password tidak valid", d)
	}

	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(oldPassword)) != nil {
		return apperror.Validation("Data password tidak valid",
			map[string]string{"old_password": "Password lama salah"})
	}
	if newPassword == oldPassword {
		return apperror.Validation("Data password tidak valid",
			map[string]string{"new_password": "Password baru harus berbeda dari password lama"})
	}

	hash, err := HashPassword(newPassword)
	if err != nil {
		return apperror.Internal(err)
	}
	if err := s.store.UpdatePasswordHash(ctx, userID, hash); err != nil {
		return apperror.Internal(err)
	}
	return nil
}
