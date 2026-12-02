package dto

// Type: "sale" atau "service_order" (RefID = id penjualan / order servis).
// CashReceived hanya untuk method cash; kosong berarti uang pas.
type CreatePaymentRequest struct {
	Type         string `json:"type" binding:"required,oneof=sale service_order"`
	RefID        uint   `json:"ref_id" binding:"required"`
	Method       string `json:"method" binding:"required,oneof=cash transfer qris debit"`
	Amount       int64  `json:"amount" binding:"required,min=1"`
	CashReceived *int64 `json:"cash_received" binding:"omitempty,min=1"`
	Note         string `json:"note" binding:"max=255"`
}

type VoidPaymentRequest struct {
	Reason string `json:"reason" binding:"required,max=255"`
}

// PaymentQuery adalah filter daftar pembayaran dari query string.
type PaymentQuery struct {
	Type   string
	RefID  uint
	Status string
	Search string
}
