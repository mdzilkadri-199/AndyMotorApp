package model

import "time"

type SaleStatus string

const (
	SaleStatusCompleted SaleStatus = "completed"
	SaleStatusCancelled SaleStatus = "cancelled"
)

// Sale adalah transaksi penjualan sparepart. Tidak memakai soft delete:
// transaksi dibatalkan lewat status, bukan dihapus.
type Sale struct {
	ID            uint            `gorm:"primaryKey" json:"id"`
	InvoiceNo     string          `gorm:"type:varchar(40);not null;uniqueIndex" json:"invoice_no"`
	CustomerID    *uint           `gorm:"index" json:"customer_id"` // nil = pembeli umum
	UserID        uint            `gorm:"not null;index" json:"user_id"`
	Subtotal      int64           `gorm:"not null" json:"subtotal"`
	Discount      int64           `gorm:"not null;default:0" json:"discount"`
	Total         int64           `gorm:"not null" json:"total"`
	PaidAmount    int64           `gorm:"not null;default:0" json:"paid_amount"`
	PaymentStatus PaymentProgress `gorm:"type:varchar(20);not null;default:unpaid;index" json:"payment_status"`
	Status        SaleStatus      `gorm:"type:varchar(20);not null;default:completed;index" json:"status"`
	Note          string          `gorm:"type:varchar(255)" json:"note"`
	Items         []SaleItem      `gorm:"foreignKey:SaleID" json:"items,omitempty"`
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`
}

// SaleItem menyimpan snapshot nama dan harga saat transaksi,
// sehingga laporan lama tidak berubah ketika master sparepart diubah.
type SaleItem struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	SaleID      uint      `gorm:"not null;index" json:"sale_id"`
	SparepartID uint      `gorm:"not null;index" json:"sparepart_id"`
	Name        string    `gorm:"type:varchar(150);not null" json:"name"`
	Qty         int       `gorm:"not null" json:"qty"`
	UnitPrice   int64     `gorm:"not null" json:"unit_price"`
	Subtotal    int64     `gorm:"not null" json:"subtotal"`
	CreatedAt   time.Time `json:"created_at"`
}
