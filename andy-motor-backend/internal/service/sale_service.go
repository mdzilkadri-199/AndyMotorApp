package service

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/elizi199id-cloud/andy-motor-backend/internal/apperror"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/dto"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/model"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/repository"
	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
)

type SaleService interface {
	CreateSale(ctx context.Context, userID uint, req dto.CreateSaleRequest) (*model.Sale, error)
	GetSales(ctx context.Context, search, status string, page, limit int) ([]model.Sale, int64, error)
	GetSaleByID(ctx context.Context, id uint) (*model.Sale, error)
	CancelSale(ctx context.Context, id, userID uint) (*model.Sale, error)
}

// saleCustomerFinder dibuat kecil agar mudah di-fake di test.
// CustomerRepository yang sudah ada otomatis memenuhinya.
type saleCustomerFinder interface {
	FindByID(ctx context.Context, id uint) (*model.Customer, error)
}

type saleService struct {
	repo      repository.SaleRepository
	customers saleCustomerFinder
}

func NewSaleService(repo repository.SaleRepository, customers saleCustomerFinder) SaleService {
	return &saleService{repo: repo, customers: customers}
}

func (s *saleService) CreateSale(ctx context.Context, userID uint, req dto.CreateSaleRequest) (*model.Sale, error) {
	if len(req.Items) == 0 {
		return nil, apperror.BadRequest("Penjualan harus memiliki minimal satu item")
	}

	// Gabungkan sparepart yang sama, pertahankan urutan kemunculan.
	index := map[uint]int{}
	lines := make([]repository.SaleLine, 0, len(req.Items))
	for _, it := range req.Items {
		if it.Qty <= 0 {
			return nil, apperror.BadRequest("Qty harus lebih dari 0")
		}
		if i, ok := index[it.SparepartID]; ok {
			lines[i].Qty += it.Qty
			continue
		}
		index[it.SparepartID] = len(lines)
		lines = append(lines, repository.SaleLine{SparepartID: it.SparepartID, Qty: it.Qty})
	}

	if req.CustomerID != nil {
		if _, err := s.customers.FindByID(ctx, *req.CustomerID); err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, apperror.NotFound("Pelanggan tidak ditemukan")
			}
			return nil, err
		}
	}

	sale, err := s.repo.Create(ctx, repository.CreateSaleParams{
		InvoiceNo:  newInvoiceNo(time.Now()),
		CustomerID: req.CustomerID,
		UserID:     userID,
		Discount:   req.Discount,
		Note:       strings.TrimSpace(req.Note),
		Lines:      lines,
	})
	if err != nil {
		return nil, mapSaleError(err)
	}
	return sale, nil
}

func (s *saleService) GetSales(ctx context.Context, search, status string, page, limit int) ([]model.Sale, int64, error) {
	// ASUMSI: ganti dengan helper package pagination yang sudah kamu pakai di service lain.
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}
	return s.repo.FindAll(ctx, strings.TrimSpace(search), strings.TrimSpace(status), limit, (page-1)*limit)
}

func (s *saleService) GetSaleByID(ctx context.Context, id uint) (*model.Sale, error) {
	sale, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, mapSaleError(err)
	}
	return sale, nil
}

func (s *saleService) CancelSale(ctx context.Context, id, userID uint) (*model.Sale, error) {
	sale, err := s.repo.Cancel(ctx, id, userID)
	if err != nil {
		return nil, mapSaleError(err)
	}
	return sale, nil
}

func mapSaleError(err error) error {
	var missing *repository.SparepartMissingError
	var stock *repository.InsufficientStockError
	var pgErr *pgconn.PgError

	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return apperror.NotFound("Penjualan tidak ditemukan")
	case errors.As(err, &missing):
		return apperror.NotFound(missing.Error())
	case errors.As(err, &stock):
		return apperror.Conflict(stock.Error())
	case errors.Is(err, repository.ErrInvalidDiscount):
		return apperror.BadRequest("Diskon tidak valid")
	case errors.Is(err, repository.ErrSaleAlreadyCancelled):
		return apperror.Conflict("Penjualan sudah dibatalkan")
	case errors.Is(err, repository.ErrSaleHasPayments):
		return apperror.Conflict("Penjualan masih memiliki pembayaran aktif, void pembayarannya terlebih dahulu")
	case errors.As(err, &pgErr) && pgErr.Code == "23505":
		return apperror.Conflict("Nomor invoice bentrok, silakan coba lagi")
	}
	return err
}

func newInvoiceNo(t time.Time) string {
	return fmt.Sprintf("INV-%s-%04d", t.Format("20060102-150405"), rand.Intn(10000))
}
