package model

import "time"

type Role string

const (
	RoleAdmin   Role = "admin"
	RoleKasir   Role = "kasir"
	RoleMekanik Role = "mekanik"
)

func (r Role) Valid() bool {
	switch r {
	case RoleAdmin, RoleKasir, RoleMekanik:
		return true
	}
	return false
}

type UserStatus string

const (
	UserStatusActive   UserStatus = "aktif"
	UserStatusInactive UserStatus = "nonaktif"
)

// User adalah akun yang bisa login ke aplikasi.
// PasswordHash tidak pernah ikut ke JSON.
type User struct {
	BaseModel
	Name         string     `gorm:"size:100;not null"`
	Username     string     `gorm:"size:50;not null;uniqueIndex"`
	Email        string     `gorm:"size:100;not null"`
	PasswordHash string     `gorm:"size:255;not null" json:"-"`
	Role         Role       `gorm:"size:20;not null;index"`
	Status       UserStatus `gorm:"size:20;not null;default:aktif"`
	LastLoginAt  *time.Time
}
