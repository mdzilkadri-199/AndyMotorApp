package model

import "time"

type ServiceOrderStatus string

const (
	ServiceOrderPending    ServiceOrderStatus = "pending"
	ServiceOrderInProgress ServiceOrderStatus = "in_progress"
	ServiceOrderCompleted  ServiceOrderStatus = "completed"
	ServiceOrderCancelled  ServiceOrderStatus = "cancelled"
)

func (s ServiceOrderStatus) Valid() bool {
	switch s {
	case ServiceOrderPending, ServiceOrderInProgress, ServiceOrderCompleted, ServiceOrderCancelled:
		return true
	}
	return false
}

// Editable: item order hanya boleh diubah selama belum selesai/dibatalkan.
func (s ServiceOrderStatus) Editable() bool {
	return s == ServiceOrderPending || s == ServiceOrderInProgress
}

func (s ServiceOrderStatus) CanTransitionTo(next ServiceOrderStatus) bool {
	switch s {
	case ServiceOrderPending:
		return next == ServiceOrderInProgress || next == ServiceOrderCancelled
	case ServiceOrderInProgress:
		return next == ServiceOrderCompleted || next == ServiceOrderCancelled
	}
	return false
}

type ServiceOrderItemType string

const (
	ServiceOrderItemService   ServiceOrderItemType = "service"
	ServiceOrderItemSparepart ServiceOrderItemType = "sparepart"
)

func (t ServiceOrderItemType) Valid() bool {
	return t == ServiceOrderItemService || t == ServiceOrderItemSparepart
}

// ServiceOrder adalah transaksi servis. Tidak memakai soft delete:
// dibatalkan lewat status, bukan dihapus.
type ServiceOrder struct {
	ID            uint               `gorm:"primaryKey" json:"id"`
	OrderNo       string             `gorm:"type:varchar(40);not null;uniqueIndex" json:"order_no"`
	CustomerID    uint               `gorm:"not null;index" json:"customer_id"`
	Customer      *Customer          `gorm:"foreignKey:CustomerID" json:"customer,omitempty"`
	VehicleID     uint               `gorm:"not null;index" json:"vehicle_id"`
	Vehicle       *Vehicle           `gorm:"foreignKey:VehicleID" json:"vehicle,omitempty"`
	MechanicID    *uint              `gorm:"index" json:"mechanic_id"`
	Complaint     string             `gorm:"type:varchar(500);not null" json:"complaint"`
	Status        ServiceOrderStatus `gorm:"type:varchar(20);not null;default:pending;index" json:"status"`
	Subtotal      int64              `gorm:"not null" json:"subtotal"`
	Discount      int64              `gorm:"not null;default:0" json:"discount"`
	Total         int64              `gorm:"not null" json:"total"`
	PaidAmount    int64              `gorm:"not null;default:0" json:"paid_amount"`
	PaymentStatus PaymentProgress    `gorm:"type:varchar(20);not null;default:unpaid;index" json:"payment_status"`
	Note          string             `gorm:"type:varchar(255)" json:"note"`
	StartedAt     *time.Time         `json:"started_at"`
	CompletedAt   *time.Time         `json:"completed_at"`
	CreatedBy     uint               `gorm:"not null;index" json:"created_by"`
	Items         []ServiceOrderItem `gorm:"foreignKey:ServiceOrderID" json:"items,omitempty"`
	CreatedAt     time.Time          `json:"created_at"`
	UpdatedAt     time.Time          `json:"updated_at"`
}

// ServiceOrderItem menyimpan snapshot nama dan harga saat item dimasukkan.
// Tepat satu dari ServiceItemID / SparepartID terisi, sesuai ItemType.
type ServiceOrderItem struct {
	ID             uint                 `gorm:"primaryKey" json:"id"`
	ServiceOrderID uint                 `gorm:"not null;index" json:"service_order_id"`
	ItemType       ServiceOrderItemType `gorm:"type:varchar(20);not null" json:"item_type"`
	ServiceItemID  *uint                `gorm:"index" json:"service_item_id"`
	SparepartID    *uint                `gorm:"index" json:"sparepart_id"`
	Name           string               `gorm:"type:varchar(150);not null" json:"name"`
	Qty            int                  `gorm:"not null" json:"qty"`
	UnitPrice      int64                `gorm:"not null" json:"unit_price"`
	Subtotal       int64                `gorm:"not null" json:"subtotal"`
	CreatedAt      time.Time            `json:"created_at"`
}
