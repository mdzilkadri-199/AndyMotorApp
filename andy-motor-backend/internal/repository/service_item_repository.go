package repository

import (
	"context"

	"github.com/elizi199id-cloud/andy-motor-backend/internal/model"
	"gorm.io/gorm"
)

type ServiceItemRepository interface {
	Create(ctx context.Context, item *model.ServiceItem) error
	FindAll(ctx context.Context, search, category string, active *bool, limit, offset int) ([]model.ServiceItem, int64, error)
	FindByID(ctx context.Context, id uint) (*model.ServiceItem, error)
	Update(ctx context.Context, item *model.ServiceItem) error
	Delete(ctx context.Context, id uint) error
}

type serviceItemRepository struct {
	db *gorm.DB
}

func NewServiceItemRepository(db *gorm.DB) ServiceItemRepository {
	return &serviceItemRepository{db: db}
}

func (r *serviceItemRepository) Create(ctx context.Context, item *model.ServiceItem) error {
	return r.db.WithContext(ctx).Create(item).Error
}

func (r *serviceItemRepository) FindAll(ctx context.Context, search, category string, active *bool, limit, offset int) ([]model.ServiceItem, int64, error) {
	var items []model.ServiceItem
	var total int64

	query := r.db.WithContext(ctx).Model(&model.ServiceItem{})
	if category != "" {
		query = query.Where("category ILIKE ?", category)
	}
	if active != nil {
		query = query.Where("active = ?", *active)
	}
	if search != "" {
		like := "%" + search + "%"
		query = query.Where("code ILIKE ? OR name ILIKE ?", like, like)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := query.Order("name ASC, id ASC").Limit(limit).Offset(offset).Find(&items).Error
	return items, total, err
}

func (r *serviceItemRepository) FindByID(ctx context.Context, id uint) (*model.ServiceItem, error) {
	var item model.ServiceItem
	if err := r.db.WithContext(ctx).First(&item, id).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *serviceItemRepository) Update(ctx context.Context, item *model.ServiceItem) error {
	return r.db.WithContext(ctx).Save(item).Error
}

func (r *serviceItemRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&model.ServiceItem{}, id).Error
}
