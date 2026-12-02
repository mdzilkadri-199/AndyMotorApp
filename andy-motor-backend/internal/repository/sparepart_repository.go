package repository

import (
	"context"

	"github.com/elizi199id-cloud/andy-motor-backend/internal/model"
	"gorm.io/gorm"
)

type SparepartRepository interface {
	Create(ctx context.Context, sparepart *model.Sparepart) error
	FindAll(ctx context.Context, search, category string, lowStock bool, limit, offset int) ([]model.Sparepart, int64, error)
	FindByID(ctx context.Context, id uint) (*model.Sparepart, error)
	Update(ctx context.Context, sparepart *model.Sparepart) error
	Delete(ctx context.Context, id uint) error
}

type sparepartRepository struct {
	db *gorm.DB
}

func NewSparepartRepository(db *gorm.DB) SparepartRepository {
	return &sparepartRepository{db: db}
}

func (r *sparepartRepository) Create(ctx context.Context, sparepart *model.Sparepart) error {
	return r.db.WithContext(ctx).Create(sparepart).Error
}

func (r *sparepartRepository) FindAll(ctx context.Context, search, category string, lowStock bool, limit, offset int) ([]model.Sparepart, int64, error) {
	var spareparts []model.Sparepart
	var total int64

	query := r.db.WithContext(ctx).Model(&model.Sparepart{})
	if category != "" {
		query = query.Where("category ILIKE ?", category)
	}
	if lowStock {
		query = query.Where("stock <= min_stock")
	}
	if search != "" {
		like := "%" + search + "%"
		query = query.Where("code ILIKE ? OR name ILIKE ? OR brand ILIKE ?", like, like, like)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := query.Order("name ASC, id ASC").Limit(limit).Offset(offset).Find(&spareparts).Error
	return spareparts, total, err
}

func (r *sparepartRepository) FindByID(ctx context.Context, id uint) (*model.Sparepart, error) {
	var sparepart model.Sparepart
	if err := r.db.WithContext(ctx).First(&sparepart, id).Error; err != nil {
		return nil, err
	}
	return &sparepart, nil
}

func (r *sparepartRepository) Update(ctx context.Context, sparepart *model.Sparepart) error {
	return r.db.WithContext(ctx).Save(sparepart).Error
}

func (r *sparepartRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&model.Sparepart{}, id).Error
}
