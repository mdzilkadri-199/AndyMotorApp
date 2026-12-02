package service

import (
	"context"
	"errors"
	"strings"

	"github.com/elizi199id-cloud/andy-motor-backend/internal/apperror"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/dto"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/model"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/repository"
)

type StockService interface {
	GetMovements(ctx context.Context, sparepartID uint, moveType string, page, limit int) ([]repository.StockMovementRow, int64, error)
	StockIn(ctx context.Context, userID uint, req dto.StockInRequest) (*model.StockMovement, error)
	Adjust(ctx context.Context, userID uint, req dto.StockAdjustRequest) (*model.StockMovement, error)
}

type stockService struct {
	repo repository.StockRepository
}

func NewStockService(repo repository.StockRepository) StockService {
	return &stockService{repo: repo}
}

func (s *stockService) GetMovements(ctx context.Context, sparepartID uint, moveType string, page, limit int) ([]repository.StockMovementRow, int64, error) {
	moveType = strings.ToLower(strings.TrimSpace(moveType))
	switch model.StockMovementType(moveType) {
	case "", model.StockIn, model.StockOut, model.StockAdjustment:
	default:
		return nil, 0, apperror.BadRequest("Tipe movement harus in, out, atau adjustment")
	}

	// ASUMSI: ganti dengan helper package pagination yang kamu pakai di service lain.
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}
	return s.repo.FindAll(ctx, sparepartID, moveType, limit, (page-1)*limit)
}

func (s *stockService) StockIn(ctx context.Context, userID uint, req dto.StockInRequest) (*model.StockMovement, error) {
	if req.Qty <= 0 {
		return nil, apperror.BadRequest("Qty harus lebih dari 0")
	}
	mv, err := s.repo.StockIn(ctx, repository.StockInParams{
		SparepartID: req.SparepartID,
		Qty:         req.Qty,
		Note:        strings.TrimSpace(req.Note),
		UserID:      userID,
	})
	if err != nil {
		return nil, mapStockError(err)
	}
	return mv, nil
}

func (s *stockService) Adjust(ctx context.Context, userID uint, req dto.StockAdjustRequest) (*model.StockMovement, error) {
	if req.NewStock == nil || *req.NewStock < 0 {
		return nil, apperror.BadRequest("Stok baru tidak valid")
	}
	note := strings.TrimSpace(req.Note)
	if note == "" {
		return nil, apperror.BadRequest("Catatan wajib diisi untuk koreksi stok")
	}
	mv, err := s.repo.Adjust(ctx, repository.StockAdjustParams{
		SparepartID: req.SparepartID,
		NewStock:    *req.NewStock,
		Note:        note,
		UserID:      userID,
	})
	if err != nil {
		return nil, mapStockError(err)
	}
	return mv, nil
}

func mapStockError(err error) error {
	var missing *repository.SparepartMissingError
	switch {
	case errors.As(err, &missing):
		return apperror.NotFound(missing.Error())
	case errors.Is(err, repository.ErrNoStockChange):
		return apperror.BadRequest("Stok baru sama dengan stok saat ini")
	}
	return err
}
