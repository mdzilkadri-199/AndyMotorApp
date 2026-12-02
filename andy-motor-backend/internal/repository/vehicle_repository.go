package repository

import (
	"context"

	"github.com/elizi199id-cloud/andy-motor-backend/internal/model"
	"gorm.io/gorm"
)

type VehicleRepository interface {
	Create(ctx context.Context, vehicle *model.Vehicle) error
	FindAll(ctx context.Context, search string, customerID uint, limit, offset int) ([]model.Vehicle, int64, error)
	FindByID(ctx context.Context, id uint) (*model.Vehicle, error)
	Update(ctx context.Context, vehicle *model.Vehicle) error
	Delete(ctx context.Context, id uint) error
}

type vehicleRepository struct {
	db *gorm.DB
}

func NewVehicleRepository(db *gorm.DB) VehicleRepository {
	return &vehicleRepository{db: db}
}

func (r *vehicleRepository) Create(ctx context.Context, vehicle *model.Vehicle) error {
	return r.db.WithContext(ctx).Create(vehicle).Error
}

func (r *vehicleRepository) FindAll(ctx context.Context, search string, customerID uint, limit, offset int) ([]model.Vehicle, int64, error) {
	var vehicles []model.Vehicle
	var total int64

	query := r.db.WithContext(ctx).Model(&model.Vehicle{})
	if customerID > 0 {
		query = query.Where("customer_id = ?", customerID)
	}
	if search != "" {
		like := "%" + search + "%"
		query = query.Where("plate_number ILIKE ? OR brand ILIKE ? OR type ILIKE ?", like, like, like)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := query.Preload("Customer").
		Order("created_at DESC").
		Limit(limit).Offset(offset).
		Find(&vehicles).Error
	return vehicles, total, err
}

func (r *vehicleRepository) FindByID(ctx context.Context, id uint) (*model.Vehicle, error) {
	var vehicle model.Vehicle
	if err := r.db.WithContext(ctx).Preload("Customer").First(&vehicle, id).Error; err != nil {
		return nil, err
	}
	return &vehicle, nil
}

func (r *vehicleRepository) Update(ctx context.Context, vehicle *model.Vehicle) error {
	// Omit("Customer") agar GORM tidak ikut menyimpan relasi yang di-preload.
	return r.db.WithContext(ctx).Omit("Customer").Save(vehicle).Error
}

func (r *vehicleRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&model.Vehicle{}, id).Error
}
