package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/elizi199id-cloud/andy-motor-backend/internal/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var ErrPaymentAlreadyVoided = errors.New("pembayaran sudah di-void")

// PayableMissingError: sale / service order yang mau dibayar tidak ada.
type PayableMissingError struct {
	Type model.PayableType
	ID   uint
}

func (e *PayableMissingError) Error() string {
	if e.Type == model.PayableSale {
		return fmt.Sprintf("penjualan id %d tidak ditemukan", e.ID)
	}
	return fmt.Sprintf("order servis id %d tidak ditemukan", e.ID)
}

// PayableNotPayableError: transaksi ada, tetapi statusnya belum/tidak boleh dibayar.
type PayableNotPayableError struct {
	Type   model.PayableType
	Reason string
}

func (e *PayableNotPayableError) Error() string { return e.Reason }

// OverpaymentError: jumlah bayar melebihi sisa tagihan.
type OverpaymentError struct {
	Remaining int64
	Requested int64
}

func (e *OverpaymentError) Error() string {
	if e.Remaining <= 0 {
		return "tagihan sudah lunas"
	}
	return fmt.Sprintf("jumlah pembayaran melebihi sisa tagihan (sisa %d, diminta %d)", e.Remaining, e.Requested)
}

type CreatePaymentParams struct {
	PaymentNo    string
	PayableType  model.PayableType
	PayableID    uint
	Method       model.PaymentMethod
	Amount       int64
	CashReceived *int64
	ChangeAmount int64
	Note         string
	ReceivedBy   uint
}

type VoidPaymentParams struct {
	ID     uint
	Reason string
	UserID uint
}

type PaymentFilter struct {
	PayableType model.PayableType
	PayableID   uint
	Status      model.PaymentStatus
	Search      string
}

type PaymentRepository interface {
	// Create mengunci sale/order, memeriksa sisa tagihan, menyimpan payment,
	// lalu memperbarui paid_amount dan payment_status, semuanya dalam satu transaksi.
	Create(ctx context.Context, p CreatePaymentParams) (*model.Payment, error)
	FindAll(ctx context.Context, f PaymentFilter, limit, offset int) ([]model.Payment, int64, error)
	FindByID(ctx context.Context, id uint) (*model.Payment, error)
	// Void menandai payment sebagai voided dan menghitung ulang paid_amount dan payment_status.
	Void(ctx context.Context, p VoidPaymentParams) (*model.Payment, error)
}

type paymentRepository struct {
	db *gorm.DB
}

func NewPaymentRepository(db *gorm.DB) PaymentRepository {
	return &paymentRepository{db: db}
}

type payableTotals struct {
	Total int64
	Paid  int64
}

// lockPayable mengunci baris sale / service order (SELECT ... FOR UPDATE).
// mustBePayable=true dipakai saat membuat pembayaran; void tidak mensyaratkan status.
func lockPayable(tx *gorm.DB, t model.PayableType, id uint, mustBePayable bool) (payableTotals, error) {
	switch t {
	case model.PayableSale:
		var s model.Sale
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&s, id).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return payableTotals{}, &PayableMissingError{Type: t, ID: id}
			}
			return payableTotals{}, err
		}
		if mustBePayable && s.Status != model.SaleStatusCompleted {
			return payableTotals{}, &PayableNotPayableError{Type: t, Reason: "penjualan yang dibatalkan tidak dapat dibayar"}
		}
		return payableTotals{Total: s.Total, Paid: s.PaidAmount}, nil

	case model.PayableServiceOrder:
		var o model.ServiceOrder
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&o, id).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return payableTotals{}, &PayableMissingError{Type: t, ID: id}
			}
			return payableTotals{}, err
		}
		if mustBePayable && o.Status != model.ServiceOrderCompleted {
			return payableTotals{}, &PayableNotPayableError{Type: t, Reason: "order servis hanya dapat dibayar setelah berstatus completed"}
		}
		return payableTotals{Total: o.Total, Paid: o.PaidAmount}, nil
	}
	return payableTotals{}, fmt.Errorf("tipe pembayaran tidak dikenal: %s", t)
}

// syncPayableTotals menghitung ulang paid_amount dari payment aktif lalu menyimpannya
// beserta payment_status. Dipanggil di dalam transaksi yang sama dengan perubahan payment.
func syncPayableTotals(tx *gorm.DB, t model.PayableType, id uint, total int64) error {
	var paid int64
	err := tx.Raw(
		"SELECT COALESCE(SUM(amount), 0)::bigint FROM payments WHERE payable_type = ? AND payable_id = ? AND status = ?",
		t, id, model.PaymentActive,
	).Scan(&paid).Error
	if err != nil {
		return err
	}

	updates := map[string]any{
		"paid_amount":    paid,
		"payment_status": model.CalcPaymentProgress(total, paid),
	}
	switch t {
	case model.PayableSale:
		return tx.Model(&model.Sale{}).Where("id = ?", id).Updates(updates).Error
	case model.PayableServiceOrder:
		return tx.Model(&model.ServiceOrder{}).Where("id = ?", id).Updates(updates).Error
	}
	return fmt.Errorf("tipe pembayaran tidak dikenal: %s", t)
}

func (r *paymentRepository) Create(ctx context.Context, p CreatePaymentParams) (*model.Payment, error) {
	var payment model.Payment
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		totals, err := lockPayable(tx, p.PayableType, p.PayableID, true)
		if err != nil {
			return err
		}

		remaining := totals.Total - totals.Paid
		if p.Amount > remaining {
			return &OverpaymentError{Remaining: remaining, Requested: p.Amount}
		}

		payment = model.Payment{
			PaymentNo:    p.PaymentNo,
			PayableType:  p.PayableType,
			PayableID:    p.PayableID,
			Method:       p.Method,
			Amount:       p.Amount,
			CashReceived: p.CashReceived,
			ChangeAmount: p.ChangeAmount,
			Status:       model.PaymentActive,
			Note:         p.Note,
			ReceivedBy:   p.ReceivedBy,
		}
		if err := tx.Create(&payment).Error; err != nil {
			return err
		}
		return syncPayableTotals(tx, p.PayableType, p.PayableID, totals.Total)
	})
	if err != nil {
		return nil, err
	}
	return &payment, nil
}

func (r *paymentRepository) FindAll(ctx context.Context, f PaymentFilter, limit, offset int) ([]model.Payment, int64, error) {
	var payments []model.Payment
	var total int64

	query := r.db.WithContext(ctx).Model(&model.Payment{})
	if f.PayableType != "" {
		query = query.Where("payable_type = ?", f.PayableType)
	}
	if f.PayableID != 0 {
		query = query.Where("payable_id = ?", f.PayableID)
	}
	if f.Status != "" {
		query = query.Where("status = ?", f.Status)
	}
	if f.Search != "" {
		query = query.Where("payment_no ILIKE ?", "%"+f.Search+"%")
	}
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := query.Order("created_at DESC, id DESC").Limit(limit).Offset(offset).Find(&payments).Error
	return payments, total, err
}

func (r *paymentRepository) FindByID(ctx context.Context, id uint) (*model.Payment, error) {
	var payment model.Payment
	if err := r.db.WithContext(ctx).First(&payment, id).Error; err != nil {
		return nil, err
	}
	return &payment, nil
}

func (r *paymentRepository) Void(ctx context.Context, p VoidPaymentParams) (*model.Payment, error) {
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var pay model.Payment
		// Lock payment agar dua void bersamaan tidak lolos keduanya.
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&pay, p.ID).Error; err != nil {
			return err // gorm.ErrRecordNotFound dipetakan di service
		}
		if pay.Status == model.PaymentVoided {
			return ErrPaymentAlreadyVoided
		}

		totals, err := lockPayable(tx, pay.PayableType, pay.PayableID, false)
		if err != nil {
			return err
		}

		if err := tx.Model(&pay).Updates(map[string]any{
			"status":      model.PaymentVoided,
			"voided_by":   p.UserID,
			"void_reason": p.Reason,
			"voided_at":   time.Now(),
		}).Error; err != nil {
			return err
		}
		return syncPayableTotals(tx, pay.PayableType, pay.PayableID, totals.Total)
	})
	if err != nil {
		return nil, err
	}
	return r.FindByID(ctx, p.ID)
}
