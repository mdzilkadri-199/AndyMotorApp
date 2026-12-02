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

type CustomerService interface {
	CreateCustomer(ctx context.Context, req dto.CreateCustomerRequest) (*model.Customer, error)
	GetCustomers(ctx context.Context, search string, page, limit int) ([]model.Customer, int64, error)
	GetCustomerByID(ctx context.Context, id uint) (*model.Customer, error)
	UpdateCustomer(ctx context.Context, id uint, req dto.UpdateCustomerRequest) (*model.Customer, error)
	DeleteCustomer(ctx context.Context, id uint) error
}

type customerService struct {
	repo repository.CustomerRepository
}

func NewCustomerService(repo repository.CustomerRepository) CustomerService {
	return &customerService{repo: repo}
}

func (s *customerService) saveError(err error) error {
	if apperror.IsUniqueViolation(err) {
		return apperror.Conflict("Nomor telepon sudah digunakan")
	}
	return apperror.Internal(err)
}

func (s *customerService) CreateCustomer(ctx context.Context, req dto.CreateCustomerRequest) (*model.Customer, error) {
	customer := &model.Customer{
		Name:    strings.TrimSpace(req.Name),
		Phone:   strings.TrimSpace(req.Phone),
		Address: req.Address,
		Email:   strings.TrimSpace(req.Email),
	}
	if err := s.repo.Create(ctx, customer); err != nil {
		return nil, s.saveError(err)
	}
	return customer, nil
}

func (s *customerService) GetCustomers(ctx context.Context, search string, page, limit int) ([]model.Customer, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}
	customers, total, err := s.repo.FindAll(ctx, search, limit, (page-1)*limit)
	if err != nil {
		return nil, 0, apperror.Internal(err)
	}
	return customers, total, nil
}

func (s *customerService) GetCustomerByID(ctx context.Context, id uint) (*model.Customer, error) {
	customer, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperror.NotFound("Pelanggan tidak ditemukan")
		}
		return nil, apperror.Internal(err)
	}
	return customer, nil
}

func (s *customerService) UpdateCustomer(ctx context.Context, id uint, req dto.UpdateCustomerRequest) (*model.Customer, error) {
	customer, err := s.GetCustomerByID(ctx, id)
	if err != nil {
		return nil, err
	}

	customer.Name = strings.TrimSpace(req.Name)
	customer.Phone = strings.TrimSpace(req.Phone)
	customer.Address = req.Address
	customer.Email = strings.TrimSpace(req.Email)

	if err := s.repo.Update(ctx, customer); err != nil {
		return nil, s.saveError(err)
	}
	return customer, nil
}

func (s *customerService) DeleteCustomer(ctx context.Context, id uint) error {
	if _, err := s.GetCustomerByID(ctx, id); err != nil {
		return err
	}
	if err := s.repo.Delete(ctx, id); err != nil {
		return apperror.Internal(err)
	}
	return nil
}
