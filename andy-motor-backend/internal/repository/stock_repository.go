package repository

import (
	"context"
	"errors"

	"github.com/elizi199id-cloud/andy-motor-backend/internal/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var ErrNoStockChange = errors.New("stok baru sama dengan stok saat ini")

// StockMovementRow = movement + kode/nama sparepart untuk tampilan daftar.
type StockMovementRow struct {
	model.StockMovement
	SparepartCode string `json:"sparepart_code"`
	SparepartName string `json:"sparepart_name"`
}

type StockInParams struct {
	SparepartID uint
	Qty         int
	Note        string
	UserID      uint
}

type StockAdjustParams struct {
	SparepartID uint
	NewStock    int
	Note        string
	UserID      uint
}

type StockRepository interface {
	FindAll(ctx context.Context, sparepartID uint, moveType string, limit, offset int) ([]StockMovementRow, int64, error)
	StockIn(ctx context.Context, p StockInParams) (*model.StockMovement, error)
	Adjust(ctx context.Context, p StockAdjustParams) (*model.StockMovement, error)
}

type stockRepository struct {
	db *gorm.DB
}

func NewStockRepository(db *gorm.DB) StockRepository {
	return &stockRepository{db: db}
}

func (r *stockRepository) FindAll(ctx context.Context, sparepartID uint, moveType string, limit, offset int) ([]StockMovementRow, int64, error) {
	var rows []StockMovementRow
	var total int64

	query := r.db.WithContext(ctx).Model(&model.StockMovement{})
	if sparepartID != 0 {
		query = query.Where("stock_movements.sparepart_id = ?", sparepartID)
	}
	if moveType != "" {
		query = query.Where("stock_movements.type = ?", moveType)
	}
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// LEFT JOIN tanpa filter deleted_at: riwayat tetap menampilkan nama
	// sparepart walau sparepart-nya sudah di-soft-delete.
	err := query.
		Joins("LEFT JOIN spareparts ON spareparts.id = stock_movements.sparepart_id").
		Select("stock_movements.*, spareparts.code AS sparepart_code, spareparts.name AS sparepart_name").
		Order("stock_movements.created_at DESC, stock_movements.id DESC").
		Limit(limit).Offset(offset).
		Scan(&rows).Error
	return rows, total, err
}

func (r *stockRepository) StockIn(ctx context.Context, p StockInParams) (*model.StockMovement, error) {
	var mv model.StockMovement
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var sp model.Sparepart
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&sp, p.SparepartID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return &SparepartMissingError{ID: p.SparepartID}
			}
			return err
		}

		after := sp.Stock + p.Qty
		if err := tx.Model(&model.Sparepart{}).Where("id = ?", sp.ID).Update("stock", after).Error; err != nil {
			return err
		}

		mv = model.StockMovement{
			SparepartID:   sp.ID,
			Type:          model.StockIn,
			Qty:           p.Qty,
			StockBefore:   sp.Stock,
			StockAfter:    after,
			ReferenceType: "restock",
			Note:          p.Note,
			CreatedBy:     p.UserID,
		}
		return tx.Create(&mv).Error
	})
	if err != nil {
		return nil, err
	}
	return &mv, nil
}

func (r *stockRepository) Adjust(ctx context.Context, p StockAdjustParams) (*model.StockMovement, error) {
	var mv model.StockMovement
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var sp model.Sparepart
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&sp, p.SparepartID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return &SparepartMissingError{ID: p.SparepartID}
			}
			return err
		}

		diff := p.NewStock - sp.Stock
		if diff == 0 {
			return ErrNoStockChange
		}
		qty := diff
		if qty < 0 {
			qty = -qty
		}

		if err := tx.Model(&model.Sparepart{}).Where("id = ?", sp.ID).Update("stock", p.NewStock).Error; err != nil {
			return err
		}

		// Qty selalu positif; arah perubahan terbaca dari stock_before vs stock_after.
		mv = model.StockMovement{
			SparepartID:   sp.ID,
			Type:          model.StockAdjustment,
			Qty:           qty,
			StockBefore:   sp.Stock,
			StockAfter:    p.NewStock,
			ReferenceType: "adjustment",
			Note:          p.Note,
			CreatedBy:     p.UserID,
		}
		return tx.Create(&mv).Error
	})
	if err != nil {
		return nil, err
	}
	return &mv, nil
}
