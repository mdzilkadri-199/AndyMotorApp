package model

import (
	"time"

	"gorm.io/gorm"
)

// BaseModel di-embed oleh model bisnis.
//
// DeletedAt mengaktifkan soft delete: Delete hanya mengisi deleted_at dan query
// biasa otomatis menyaring baris yang sudah dihapus (gunakan Unscoped untuk melihat semuanya).
// Alasannya: transaksi nanti mereferensikan pelanggan, kendaraan, dan sparepart,
// sehingga riwayatnya tidak boleh rusak saat data master "dihapus".
type BaseModel struct {
	ID        uint `gorm:"primaryKey"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
}
