package model

import (
	"time"

	"gorm.io/gorm"
)

// Sparepart adalah data master suku cadang.
// Harga disimpan sebagai rupiah utuh (int64) agar tidak ada masalah pembulatan float.
// Stock hanya diisi saat pembuatan; perubahan stok berikutnya dikelola modul
// Inventory & Stock Movement (B16).
type Sparepart struct {
	ID            uint           `gorm:"primaryKey" json:"id"`
	Code          string         `gorm:"type:varchar(50);not null;uniqueIndex:idx_spareparts_code,where:deleted_at IS NULL" json:"code"`
	Name          string         `gorm:"type:varchar(150);not null" json:"name"`
	Category      string         `gorm:"type:varchar(50);index" json:"category"`
	Brand         string         `gorm:"type:varchar(50)" json:"brand"`
	Unit          string         `gorm:"type:varchar(20);not null;default:pcs" json:"unit"`
	PurchasePrice int64          `gorm:"not null;default:0" json:"purchase_price"`
	SellingPrice  int64          `gorm:"not null;default:0" json:"selling_price"`
	Stock         int            `gorm:"not null;default:0" json:"stock"`
	MinStock      int            `gorm:"not null;default:0" json:"min_stock"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`
}
