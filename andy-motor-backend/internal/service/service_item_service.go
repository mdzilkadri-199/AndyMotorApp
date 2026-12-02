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

type ServiceItemService interface {
	CreateServiceItem(ctx context.Context, req dto.CreateServiceItemRequest) (*model.ServiceItem, error)
	GetServiceItems(ctx context.Context, search, category string, active *bool, page, limit int) ([]model.ServiceItem, int64, error)
	GetServiceItemByID(ctx context.Context, id uint) (*model.ServiceItem, error)
	UpdateServiceItem(ctx context.Context, id uint, req dto.UpdateServiceItemRequest) (*model.ServiceItem, error)
	DeleteServiceItem(ctx context.Context, id uint) error
}

type serviceItemService struct {
	repo repository.ServiceItemRepository
}

func NewServiceItemService(repo repository.ServiceItemRepository) ServiceItemService {
	return &serviceItemService{repo: repo}
}

// normalizeServiceItemCode: trim, hilangkan spasi ganda, huruf besar.
func normalizeServiceItemCode(code string) string {
	return strings.ToUpper(strings.Join(strings.Fields(code), " "))
}

func (s *serviceItemService) saveError(err error) error {
	if apperror.IsUniqueViolation(err) {
		return apperror.Conflict("Kode jasa servis sudah digunakan")
	}
	return apperror.Internal(err)
}

// validateServiceItemFields menormalkan dan memvalidasi field yang sama untuk create dan update.
// Kategori opsional: kosong diterima, isi bebas (spasinya dirapikan).
func validateServiceItemFields(rawCode, rawName, rawCategory string) (code, name, category string, err error) {
	code = normalizeServiceItemCode(rawCode)
	name = strings.TrimSpace(rawName)
	if code == "" || name == "" {
		return "", "", "", apperror.Validation("Data tidak valid", map[string]string{
			"code/name": "Kode dan nama jasa servis tidak boleh kosong",
		})
	}
	category = strings.Join(strings.Fields(rawCategory), " ")
	return code, name, category, nil
}

func (s *serviceItemService) CreateServiceItem(ctx context.Context, req dto.CreateServiceItemRequest) (*model.ServiceItem, error) {
	code, name, category, err := validateServiceItemFields(req.Code, req.Name, req.Category)
	if err != nil {
		return nil, err
	}

	active := true
	if req.Active != nil {
		active = *req.Active
	}

	item := &model.ServiceItem{
		Code:             code,
		Name:             name,
		Category:         category,
		EstimatedMinutes: req.EstimatedMinutes,
		Price:            req.Price,
		Active:           active,
	}
	if err := s.repo.Create(ctx, item); err != nil {
		return nil, s.saveError(err)
	}
	return item, nil
}

func (s *serviceItemService) GetServiceItems(ctx context.Context, search, category string, active *bool, page, limit int) ([]model.ServiceItem, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}
	items, total, err := s.repo.FindAll(ctx, strings.TrimSpace(search), strings.TrimSpace(category), active, limit, (page-1)*limit)
	if err != nil {
		return nil, 0, apperror.Internal(err)
	}
	return items, total, nil
}

func (s *serviceItemService) GetServiceItemByID(ctx context.Context, id uint) (*model.ServiceItem, error) {
	item, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperror.NotFound("Jasa servis tidak ditemukan")
		}
		return nil, apperror.Internal(err)
	}
	return item, nil
}

func (s *serviceItemService) UpdateServiceItem(ctx context.Context, id uint, req dto.UpdateServiceItemRequest) (*model.ServiceItem, error) {
	item, err := s.GetServiceItemByID(ctx, id)
	if err != nil {
		return nil, err
	}

	code, name, category, err := validateServiceItemFields(req.Code, req.Name, req.Category)
	if err != nil {
		return nil, err
	}

	item.Code = code
	item.Name = name
	item.Category = category
	item.EstimatedMinutes = req.EstimatedMinutes
	item.Price = req.Price
	if req.Active != nil {
		item.Active = *req.Active
	}

	if err := s.repo.Update(ctx, item); err != nil {
		return nil, s.saveError(err)
	}
	return item, nil
}

func (s *serviceItemService) DeleteServiceItem(ctx context.Context, id uint) error {
	if _, err := s.GetServiceItemByID(ctx, id); err != nil {
		return err
	}
	if err := s.repo.Delete(ctx, id); err != nil {
		return apperror.Internal(err)
	}
	return nil
}
