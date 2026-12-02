package repository

import (
	"context"
	"strings"

	"github.com/elizi199id-cloud/andy-motor-backend/internal/model"
)

type UserFilter struct {
	Role   string
	Status string
	Q      string // cari di nama, username, email
}

// FindByEmail mengembalikan (nil, nil) jika tidak ditemukan. Pencocokan tidak peka huruf besar/kecil.
func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*model.User, error) {
	var user model.User
	res := r.db.WithContext(ctx).
		Where("LOWER(email) = ?", strings.ToLower(email)).Limit(1).Find(&user)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, nil
	}
	return &user, nil
}

func (r *UserRepository) List(ctx context.Context, f UserFilter) ([]model.User, error) {
	q := r.db.WithContext(ctx).Model(&model.User{})
	if f.Role != "" {
		q = q.Where("role = ?", f.Role)
	}
	if f.Status != "" {
		q = q.Where("status = ?", f.Status)
	}
	if f.Q != "" {
		like := "%" + strings.ToLower(f.Q) + "%"
		q = q.Where("LOWER(name) LIKE ? OR LOWER(username) LIKE ? OR LOWER(email) LIKE ?", like, like, like)
	}
	users := []model.User{}
	err := q.Order("name ASC").Find(&users).Error
	return users, err
}

func (r *UserRepository) UpdateProfile(ctx context.Context, id uint, name, email string, role model.Role, status model.UserStatus) error {
	return r.db.WithContext(ctx).Model(&model.User{}).Where("id = ?", id).
		Updates(map[string]any{
			"name":   name,
			"email":  email,
			"role":   role,
			"status": status,
		}).Error
}

func (r *UserRepository) UpdateStatus(ctx context.Context, id uint, status model.UserStatus) error {
	return r.db.WithContext(ctx).Model(&model.User{}).Where("id = ?", id).
		Update("status", status).Error
}

func (r *UserRepository) UpdatePasswordHash(ctx context.Context, id uint, hash string) error {
	return r.db.WithContext(ctx).Model(&model.User{}).Where("id = ?", id).
		Update("password_hash", hash).Error
}
