package model

import "time"

type StockMovementType string

const (
	StockIn         StockMovementType = "in"
	StockOut        StockMovementType = "out"
	StockAdjustment StockMovementType = "adjustment"
)

type StockMovement struct {
	ID            uint              `gorm:"primaryKey" json:"id"`
	SparepartID   uint              `gorm:"not null;index" json:"sparepart_id"`
	Type          StockMovementType `gorm:"type:varchar(20);not null;index" json:"type"`
	Qty           int               `gorm:"not null" json:"qty"` // selalu positif; arah ditentukan Type
	StockBefore   int               `gorm:"not null" json:"stock_before"`
	StockAfter    int               `gorm:"not null" json:"stock_after"`
	ReferenceType string            `gorm:"type:varchar(30);index" json:"reference_type"` // "sale", "sale_cancel"
	ReferenceID   uint              `gorm:"index" json:"reference_id"`
	Note          string            `gorm:"type:varchar(255)" json:"note"`
	CreatedBy     uint              `gorm:"index" json:"created_by"`
	CreatedAt     time.Time         `json:"created_at"`
}
