package repository

import (
	"context"
	"errors"
	"fmt"
	"sort"

	"github.com/elizi199id-cloud/andy-motor-backend/internal/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrInvalidDiscount      = errors.New("diskon tidak valid")
	ErrSaleAlreadyCancelled = errors.New("penjualan sudah dibatalkan")
	ErrSaleHasPayments      = errors.New("penjualan memiliki pembayaran aktif")
)

type SparepartMissingError struct{ ID uint }

func (e *SparepartMissingError) Error() string {
	return fmt.Sprintf("sparepart id %d tidak ditemukan", e.ID)
}

type InsufficientStockError struct {
	ID        uint
	Name      string
	Available int
	Requested int
}

func (e *InsufficientStockError) Error() string {
	return fmt.Sprintf("stok %s tidak mencukupi (tersisa %d, diminta %d)", e.Name, e.Available, e.Requested)
}

type SaleLine struct {
	SparepartID uint
	Qty         int
}

type CreateSaleParams struct {
	InvoiceNo  string
	CustomerID *uint
	UserID     uint
	Discount   int64
	Note       string
	Lines      []SaleLine
}

type SaleRepository interface {
	// Create menyimpan sale, item, pengurangan stok, dan stock movement dalam satu transaksi.
	Create(ctx context.Context, p CreateSaleParams) (*model.Sale, error)
	FindAll(ctx context.Context, search, status string, limit, offset int) ([]model.Sale, int64, error)
	FindByID(ctx context.Context, id uint) (*model.Sale, error)
	// Cancel mengubah status, mengembalikan stok, dan mencatat movement balik dalam satu transaksi.
	Cancel(ctx context.Context, id, userID uint) (*model.Sale, error)
}

type saleRepository struct {
	db *gorm.DB
}

func NewSaleRepository(db *gorm.DB) SaleRepository {
	return &saleRepository{db: db}
}

func (r *saleRepository) Create(ctx context.Context, p CreateSaleParams) (*model.Sale, error) {
	// Urutan lock konsisten (by ID) supaya dua transaksi tidak saling deadlock.
	lines := append([]SaleLine(nil), p.Lines...)
	sort.Slice(lines, func(i, j int) bool { return lines[i].SparepartID < lines[j].SparepartID })

	var sale model.Sale
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var subtotal int64
		items := make([]model.SaleItem, 0, len(lines))
		movements := make([]model.StockMovement, 0, len(lines))

		for _, ln := range lines {
			var sp model.Sparepart
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&sp, ln.SparepartID).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return &SparepartMissingError{ID: ln.SparepartID}
				}
				return err
			}
			if sp.Stock < ln.Qty {
				return &InsufficientStockError{ID: sp.ID, Name: sp.Name, Available: sp.Stock, Requested: ln.Qty}
			}

			lineTotal := sp.SellingPrice * int64(ln.Qty)
			subtotal += lineTotal
			items = append(items, model.SaleItem{
				SparepartID: sp.ID,
				Name:        sp.Name,
				Qty:         ln.Qty,
				UnitPrice:   sp.SellingPrice,
				Subtotal:    lineTotal,
			})

			after := sp.Stock - ln.Qty
			if err := tx.Model(&model.Sparepart{}).Where("id = ?", sp.ID).Update("stock", after).Error; err != nil {
				return err
			}
			movements = append(movements, model.StockMovement{
				SparepartID:   sp.ID,
				Type:          model.StockOut,
				Qty:           ln.Qty,
				StockBefore:   sp.Stock,
				StockAfter:    after,
				ReferenceType: "sale",
				CreatedBy:     p.UserID,
			})
		}

		if p.Discount < 0 || p.Discount > subtotal {
			return ErrInvalidDiscount
		}

		sale = model.Sale{
			InvoiceNo:  p.InvoiceNo,
			CustomerID: p.CustomerID,
			UserID:     p.UserID,
			Subtotal:   subtotal,
			Discount:   p.Discount,
			Total:      subtotal - p.Discount,
			Status:     model.SaleStatusCompleted,
			Note:       p.Note,
		}
		if err := tx.Create(&sale).Error; err != nil {
			return err
		}

		for i := range items {
			items[i].SaleID = sale.ID
			movements[i].ReferenceID = sale.ID
		}
		if err := tx.Create(&items).Error; err != nil {
			return err
		}
		if err := tx.Create(&movements).Error; err != nil {
			return err
		}
		sale.Items = items
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &sale, nil
}

func (r *saleRepository) FindAll(ctx context.Context, search, status string, limit, offset int) ([]model.Sale, int64, error) {
	var sales []model.Sale
	var total int64

	query := r.db.WithContext(ctx).Model(&model.Sale{})
	if status != "" {
		query = query.Where("status = ?", status)
	}
	if search != "" {
		query = query.Where("invoice_no ILIKE ?", "%"+search+"%")
	}
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := query.Preload("Items").Order("created_at DESC, id DESC").Limit(limit).Offset(offset).Find(&sales).Error

	return sales, total, err
}

func (r *saleRepository) FindByID(ctx context.Context, id uint) (*model.Sale, error) {
	var sale model.Sale
	if err := r.db.WithContext(ctx).Preload("Items").First(&sale, id).Error; err != nil {
		return nil, err
	}
	return &sale, nil
}

func (r *saleRepository) Cancel(ctx context.Context, id, userID uint) (*model.Sale, error) {
	var sale model.Sale
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Lock baris sale agar dua pembatalan bersamaan tidak mengembalikan stok dua kali.
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&sale, id).Error; err != nil {
			return err // gorm.ErrRecordNotFound dipetakan di service
		}
		if sale.Status == model.SaleStatusCancelled {
			return ErrSaleAlreadyCancelled
		}

		var activePayments int64
		if err := tx.Model(&model.Payment{}).
			Where("payable_type = ? AND payable_id = ? AND status = ?", model.PayableSale, sale.ID, model.PaymentActive).
			Count(&activePayments).Error; err != nil {
			return err
		}
		if activePayments > 0 {
			return ErrSaleHasPayments
		}

		var items []model.SaleItem
		if err := tx.Where("sale_id = ?", sale.ID).Order("sparepart_id ASC").Find(&items).Error; err != nil {
			return err
		}

		for _, it := range items {
			var sp model.Sparepart
			// Unscoped: stok tetap dikembalikan walau sparepart sudah di-soft-delete.
			if err := tx.Unscoped().Clauses(clause.Locking{Strength: "UPDATE"}).First(&sp, it.SparepartID).Error; err != nil {
				return err
			}
			after := sp.Stock + it.Qty
			if err := tx.Unscoped().Model(&model.Sparepart{}).Where("id = ?", sp.ID).Update("stock", after).Error; err != nil {
				return err
			}
			if err := tx.Create(&model.StockMovement{
				SparepartID:   sp.ID,
				Type:          model.StockIn,
				Qty:           it.Qty,
				StockBefore:   sp.Stock,
				StockAfter:    after,
				ReferenceType: "sale_cancel",
				ReferenceID:   sale.ID,
				CreatedBy:     userID,
			}).Error; err != nil {
				return err
			}
		}

		if err := tx.Model(&sale).Update("status", model.SaleStatusCancelled).Error; err != nil {
			return err
		}
		sale.Items = items
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &sale, nil
}
