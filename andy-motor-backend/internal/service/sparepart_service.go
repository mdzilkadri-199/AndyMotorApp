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

const defaultSparepartUnit = "pcs"

type SparepartService interface {
	CreateSparepart(ctx context.Context, req dto.CreateSparepartRequest) (*model.Sparepart, error)
	GetSpareparts(ctx context.Context, search, category string, lowStock bool, page, limit int) ([]model.Sparepart, int64, error)
	GetSparepartByID(ctx context.Context, id uint) (*model.Sparepart, error)
	UpdateSparepart(ctx context.Context, id uint, req dto.UpdateSparepartRequest) (*model.Sparepart, error)
	DeleteSparepart(ctx context.Context, id uint) error
}

type sparepartService struct {
	repo repository.SparepartRepository
}

func NewSparepartService(repo repository.SparepartRepository) SparepartService {
	return &sparepartService{repo: repo}
}

// normalizeSparepartCode: trim, hilangkan spasi ganda, huruf besar.
func normalizeSparepartCode(code string) string {
	return strings.ToUpper(strings.Join(strings.Fields(code), " "))
}

func (s *sparepartService) saveError(err error) error {
	if apperror.IsUniqueViolation(err) {
		return apperror.Conflict("Kode sparepart sudah digunakan")
	}
	return apperror.Internal(err)
}

func (s *sparepartService) CreateSparepart(ctx context.Context, req dto.CreateSparepartRequest) (*model.Sparepart, error) {
	code := normalizeSparepartCode(req.Code)
	name := strings.TrimSpace(req.Name)
	if code == "" || name == "" {
		return nil, apperror.Validation("Data tidak valid", map[string]string{
			"code/name": "Kode dan nama sparepart tidak boleh kosong",
		})
	}

	unit := strings.TrimSpace(req.Unit)
	if unit == "" {
		unit = defaultSparepartUnit
	}

	sparepart := &model.Sparepart{
		Code:          code,
		Name:          name,
		Category:      strings.TrimSpace(req.Category),
		Brand:         strings.TrimSpace(req.Brand),
		Unit:          unit,
		PurchasePrice: req.PurchasePrice,
		SellingPrice:  req.SellingPrice,
		Stock:         req.Stock,
		MinStock:      req.MinStock,
	}
	if err := s.repo.Create(ctx, sparepart); err != nil {
		return nil, s.saveError(err)
	}
	return sparepart, nil
}

func (s *sparepartService) GetSpareparts(ctx context.Context, search, category string, lowStock bool, page, limit int) ([]model.Sparepart, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}
	spareparts, total, err := s.repo.FindAll(ctx, strings.TrimSpace(search), strings.TrimSpace(category), lowStock, limit, (page-1)*limit)
	if err != nil {
		return nil, 0, apperror.Internal(err)
	}
	return spareparts, total, nil
}

func (s *sparepartService) GetSparepartByID(ctx context.Context, id uint) (*model.Sparepart, error) {
	sparepart, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperror.NotFound("Sparepart tidak ditemukan")
		}
		return nil, apperror.Internal(err)
	}
	return sparepart, nil
}

func (s *sparepartService) UpdateSparepart(ctx context.Context, id uint, req dto.UpdateSparepartRequest) (*model.Sparepart, error) {
	sparepart, err := s.GetSparepartByID(ctx, id)
	if err != nil {
		return nil, err
	}

	code := normalizeSparepartCode(req.Code)
	name := strings.TrimSpace(req.Name)
	if code == "" || name == "" {
		return nil, apperror.Validation("Data tidak valid", map[string]string{
			"code/name": "Kode dan nama sparepart tidak boleh kosong",
		})
	}

	unit := strings.TrimSpace(req.Unit)
	if unit == "" {
		unit = defaultSparepartUnit
	}

	sparepart.Code = code
	sparepart.Name = name
	sparepart.Category = strings.TrimSpace(req.Category)
	sparepart.Brand = strings.TrimSpace(req.Brand)
	sparepart.Unit = unit
	sparepart.PurchasePrice = req.PurchasePrice
	sparepart.SellingPrice = req.SellingPrice
	sparepart.MinStock = req.MinStock
	// Stock sengaja tidak diubah di sini (B16).

	if err := s.repo.Update(ctx, sparepart); err != nil {
		return nil, s.saveError(err)
	}
	return sparepart, nil
}

func (s *sparepartService) DeleteSparepart(ctx context.Context, id uint) error {
	if _, err := s.GetSparepartByID(ctx, id); err != nil {
		return err
	}
	if err := s.repo.Delete(ctx, id); err != nil {
		return apperror.Internal(err)
	}
	return nil
}
