package model

import "time"

// PayableType menentukan jenis transaksi yang dibayar.
type PayableType string

const (
	PayableSale         PayableType = "sale"
	PayableServiceOrder PayableType = "service_order"
)

func (t PayableType) Valid() bool {
	return t == PayableSale || t == PayableServiceOrder
}

type PaymentMethod string

const (
	PaymentMethodCash     PaymentMethod = "cash"
	PaymentMethodTransfer PaymentMethod = "transfer"
	PaymentMethodQRIS     PaymentMethod = "qris"
	PaymentMethodDebit    PaymentMethod = "debit"
)

func (m PaymentMethod) Valid() bool {
	switch m {
	case PaymentMethodCash, PaymentMethodTransfer, PaymentMethodQRIS, PaymentMethodDebit:
		return true
	}
	return false
}

// PaymentStatus adalah status satu catatan pembayaran.
// Pembayaran tidak pernah dihapus; koreksi dilakukan lewat void.
type PaymentStatus string

const (
	PaymentActive PaymentStatus = "active"
	PaymentVoided PaymentStatus = "voided"
)

func (s PaymentStatus) Valid() bool {
	return s == PaymentActive || s == PaymentVoided
}

// PaymentProgress adalah ringkasan pembayaran pada Sale / ServiceOrder.
type PaymentProgress string

const (
	PaymentUnpaid  PaymentProgress = "unpaid"
	PaymentPartial PaymentProgress = "partial"
	PaymentPaid    PaymentProgress = "paid"
)

// CalcPaymentProgress menghitung status pembayaran dari total tagihan dan jumlah yang sudah dibayar.
func CalcPaymentProgress(total, paid int64) PaymentProgress {
	switch {
	case paid <= 0:
		return PaymentUnpaid
	case paid >= total:
		return PaymentPaid
	default:
		return PaymentPartial
	}
}

// Payment mencatat satu kali pembayaran untuk sale atau service order.
// Amount adalah bagian yang dihitung ke tagihan; untuk tunai,
// CashReceived - Amount = ChangeAmount (kembalian).
type Payment struct {
	ID           uint          `gorm:"primaryKey" json:"id"`
	PaymentNo    string        `gorm:"type:varchar(40);not null;uniqueIndex" json:"payment_no"`
	PayableType  PayableType   `gorm:"type:varchar(20);not null;index:idx_payments_payable,priority:1" json:"payable_type"`
	PayableID    uint          `gorm:"not null;index:idx_payments_payable,priority:2" json:"payable_id"`
	Method       PaymentMethod `gorm:"type:varchar(20);not null" json:"method"`
	Amount       int64         `gorm:"not null" json:"amount"`
	CashReceived *int64        `json:"cash_received"`
	ChangeAmount int64         `gorm:"not null;default:0" json:"change_amount"`
	Status       PaymentStatus `gorm:"type:varchar(20);not null;default:active;index" json:"status"`
	Note         string        `gorm:"type:varchar(255)" json:"note"`
	ReceivedBy   uint          `gorm:"not null;index" json:"received_by"`
	VoidedBy     *uint         `json:"voided_by"`
	VoidReason   string        `gorm:"type:varchar(255)" json:"void_reason"`
	VoidedAt     *time.Time    `json:"voided_at"`
	CreatedAt    time.Time     `json:"created_at"`
	UpdatedAt    time.Time     `json:"updated_at"`
}
