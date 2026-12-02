package service

import (
	"context"
	"errors"
	"strings"

	"github.com/elizi199id-cloud/andy-motor-backend/internal/apperror"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/dto"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/model"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/repository"
	"gorm.io/gorm"
)

type VehicleService interface {
	CreateVehicle(ctx context.Context, req dto.CreateVehicleRequest) (*model.Vehicle, error)
	GetVehicles(ctx context.Context, search string, customerID uint, page, limit int) ([]model.Vehicle, int64, error)
	GetVehicleByID(ctx context.Context, id uint) (*model.Vehicle, error)
	UpdateVehicle(ctx context.Context, id uint, req dto.UpdateVehicleRequest) (*model.Vehicle, error)
	DeleteVehicle(ctx context.Context, id uint) error
}

type vehicleService struct {
	repo         repository.VehicleRepository
	customerRepo repository.CustomerRepository
}

func NewVehicleService(repo repository.VehicleRepository, customerRepo repository.CustomerRepository) VehicleService {
	return &vehicleService{repo: repo, customerRepo: customerRepo}
}

func normalizePlate(plate string) string {
	return strings.ToUpper(strings.Join(strings.Fields(plate), " "))
}

func (s *vehicleService) ensureCustomerExists(ctx context.Context, customerID uint) error {
	if _, err := s.customerRepo.FindByID(ctx, customerID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return apperror.NotFound("Pelanggan tidak ditemukan")
		}
		return apperror.Internal(err)
	}
	return nil
}

func (s *vehicleService) saveError(err error) error {
	if apperror.IsUniqueViolation(err) {
		return apperror.Conflict("Plat nomor sudah terdaftar")
	}
	return apperror.Internal(err)
}

func (s *vehicleService) CreateVehicle(ctx context.Context, req dto.CreateVehicleRequest) (*model.Vehicle, error) {
	if err := s.ensureCustomerExists(ctx, req.CustomerID); err != nil {
		return nil, err
	}

	vehicle := &model.Vehicle{
		CustomerID:  req.CustomerID,
		PlateNumber: normalizePlate(req.PlateNumber),
		Brand:       strings.TrimSpace(req.Brand),
		Type:        strings.TrimSpace(req.Type),
		Year:        req.Year,
		Color:       strings.TrimSpace(req.Color),
		Mileage:     req.Mileage,
	}
	if err := s.repo.Create(ctx, vehicle); err != nil {
		return nil, s.saveError(err)
	}
	return s.GetVehicleByID(ctx, vehicle.ID)
}

func (s *vehicleService) GetVehicles(ctx context.Context, search string, customerID uint, page, limit int) ([]model.Vehicle, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}
	vehicles, total, err := s.repo.FindAll(ctx, search, customerID, limit, (page-1)*limit)
	if err != nil {
		return nil, 0, apperror.Internal(err)
	}
	return vehicles, total, nil
}

func (s *vehicleService) GetVehicleByID(ctx context.Context, id uint) (*model.Vehicle, error) {
	vehicle, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperror.NotFound("Kendaraan tidak ditemukan")
		}
		return nil, apperror.Internal(err)
	}
	return vehicle, nil
}

func (s *vehicleService) UpdateVehicle(ctx context.Context, id uint, req dto.UpdateVehicleRequest) (*model.Vehicle, error) {
	vehicle, err := s.GetVehicleByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := s.ensureCustomerExists(ctx, req.CustomerID); err != nil {
		return nil, err
	}

	vehicle.CustomerID = req.CustomerID
	vehicle.Customer = nil
	vehicle.PlateNumber = normalizePlate(req.PlateNumber)
	vehicle.Brand = strings.TrimSpace(req.Brand)
	vehicle.Type = strings.TrimSpace(req.Type)
	vehicle.Year = req.Year
	vehicle.Color = strings.TrimSpace(req.Color)
	vehicle.Mileage = req.Mileage

	if err := s.repo.Update(ctx, vehicle); err != nil {
		return nil, s.saveError(err)
	}
	return s.GetVehicleByID(ctx, id)
}

func (s *vehicleService) DeleteVehicle(ctx context.Context, id uint) error {
	if _, err := s.GetVehicleByID(ctx, id); err != nil {
		return err
	}
	if err := s.repo.Delete(ctx, id); err != nil {
		return apperror.Internal(err)
	}
	return nil
}
