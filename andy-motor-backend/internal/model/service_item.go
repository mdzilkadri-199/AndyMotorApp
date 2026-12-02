package model

import (
	"time"

	"gorm.io/gorm"
)

// ServiceItem adalah data master jasa servis (mis. ganti oli, tune up).
// Harga disimpan sebagai rupiah utuh (int64) agar tidak ada masalah pembulatan float.
// Active sengaja tanpa default di tag GORM: default:true akan menimpa nilai false
// saat insert. Nilai selalu diisi eksplisit oleh service.
type ServiceItem struct {
	ID               uint           `gorm:"primaryKey" json:"id"`
	Code             string         `gorm:"type:varchar(50);not null;uniqueIndex:idx_service_items_code,where:deleted_at IS NULL" json:"code"`
	Name             string         `gorm:"type:varchar(150);not null" json:"name"`
	Category         string         `gorm:"type:varchar(50);not null;index" json:"category"`
	EstimatedMinutes int            `gorm:"not null;default:0" json:"estimated_minutes"`
	Price            int64          `gorm:"not null;default:0" json:"price"`
	Active           bool           `gorm:"not null" json:"active"`
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
	DeletedAt        gorm.DeletedAt `gorm:"index" json:"-"`
}
