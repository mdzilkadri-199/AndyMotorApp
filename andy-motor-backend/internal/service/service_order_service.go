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
	"gorm.io/gorm"
)

type ServiceOrderService interface {
	CreateServiceOrder(ctx context.Context, userID uint, req dto.CreateServiceOrderRequest) (*model.ServiceOrder, error)
	GetServiceOrders(ctx context.Context, search, status string, customerID, vehicleID uint, page, limit int) ([]model.ServiceOrder, int64, error)
	GetServiceOrderByID(ctx context.Context, id uint) (*model.ServiceOrder, error)
	ReplaceServiceOrderItems(ctx context.Context, id uint, req dto.ReplaceServiceOrderItemsRequest) (*model.ServiceOrder, error)
	UpdateServiceOrderStatus(ctx context.Context, id, userID uint, req dto.UpdateServiceOrderStatusRequest) (*model.ServiceOrder, error)
}

// Interface kecil agar mudah di-fake; CustomerRepository dan VehicleRepository otomatis memenuhinya.
type serviceOrderCustomerFinder interface {
	FindByID(ctx context.Context, id uint) (*model.Customer, error)
}

type serviceOrderVehicleFinder interface {
	FindByID(ctx context.Context, id uint) (*model.Vehicle, error)
}

type serviceOrderService struct {
	repo      repository.ServiceOrderRepository
	customers serviceOrderCustomerFinder
	vehicles  serviceOrderVehicleFinder
}

func NewServiceOrderService(repo repository.ServiceOrderRepository, customers serviceOrderCustomerFinder, vehicles serviceOrderVehicleFinder) ServiceOrderService {
	return &serviceOrderService{repo: repo, customers: customers, vehicles: vehicles}
}

func (s *serviceOrderService) CreateServiceOrder(ctx context.Context, userID uint, req dto.CreateServiceOrderRequest) (*model.ServiceOrder, error) {
	lines, err := mergeServiceOrderLines(req.Items)
	if err != nil {
		return nil, err
	}

	if _, err := s.customers.FindByID(ctx, req.CustomerID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperror.NotFound("Pelanggan tidak ditemukan")
		}
		return nil, apperror.Internal(err)
	}
	vehicle, err := s.vehicles.FindByID(ctx, req.VehicleID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperror.NotFound("Kendaraan tidak ditemukan")
		}
		return nil, apperror.Internal(err)
	}
	if vehicle.CustomerID != req.CustomerID {
		return nil, apperror.BadRequest("Kendaraan bukan milik pelanggan ini")
	}

	order, err := s.repo.Create(ctx, repository.CreateServiceOrderParams{
		OrderNo:    newServiceOrderNo(time.Now()),
		CustomerID: req.CustomerID,
		VehicleID:  req.VehicleID,
		MechanicID: req.MechanicID,
		Complaint:  strings.TrimSpace(req.Complaint),
		Discount:   req.Discount,
		Note:       strings.TrimSpace(req.Note),
		CreatedBy:  userID,
		Lines:      lines,
	})
	if err != nil {
		return nil, mapServiceOrderError(err)
	}
	return order, nil
}

func (s *serviceOrderService) GetServiceOrders(ctx context.Context, search, status string, customerID, vehicleID uint, page, limit int) ([]model.ServiceOrder, int64, error) {
	status = strings.ToLower(strings.TrimSpace(status))
	if status != "" && !model.ServiceOrderStatus(status).Valid() {
		return nil, 0, apperror.BadRequest("Status harus pending, in_progress, completed, atau cancelled")
	}
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}
	orders, total, err := s.repo.FindAll(ctx, repository.ServiceOrderFilter{
		Search:     strings.TrimSpace(search),
		Status:     status,
		CustomerID: customerID,
		VehicleID:  vehicleID,
	}, limit, (page-1)*limit)
	if err != nil {
		return nil, 0, apperror.Internal(err)
	}
	return orders, total, nil
}

func (s *serviceOrderService) GetServiceOrderByID(ctx context.Context, id uint) (*model.ServiceOrder, error) {
	order, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, mapServiceOrderError(err)
	}
	return order, nil
}

func (s *serviceOrderService) ReplaceServiceOrderItems(ctx context.Context, id uint, req dto.ReplaceServiceOrderItemsRequest) (*model.ServiceOrder, error) {
	lines, err := mergeServiceOrderLines(req.Items)
	if err != nil {
		return nil, err
	}
	order, err := s.repo.ReplaceItems(ctx, repository.ReplaceServiceOrderItemsParams{
		ID:       id,
		Discount: req.Discount,
		Lines:    lines,
	})
	if err != nil {
		return nil, mapServiceOrderError(err)
	}
	return order, nil
}

func (s *serviceOrderService) UpdateServiceOrderStatus(ctx context.Context, id, userID uint, req dto.UpdateServiceOrderStatusRequest) (*model.ServiceOrder, error) {
	status := model.ServiceOrderStatus(strings.ToLower(strings.TrimSpace(req.Status)))
	// pending bukan tujuan yang sah: order selalu lahir pending.
	if !status.Valid() || status == model.ServiceOrderPending {
		return nil, apperror.BadRequest("Status tujuan harus in_progress, completed, atau cancelled")
	}
	order, err := s.repo.UpdateStatus(ctx, repository.UpdateServiceOrderStatusParams{
		ID:         id,
		Status:     status,
		MechanicID: req.MechanicID,
		UserID:     userID,
	})
	if err != nil {
		return nil, mapServiceOrderError(err)
	}
	return order, nil
}

// mergeServiceOrderLines memvalidasi tipe/qty dan menggabungkan baris yang sama.
func mergeServiceOrderLines(items []dto.ServiceOrderItemRequest) ([]repository.ServiceOrderLine, error) {
	if len(items) == 0 {
		return nil, apperror.BadRequest("Order servis harus memiliki minimal satu item")
	}
	type key struct {
		t  model.ServiceOrderItemType
		id uint
	}
	index := map[key]int{}
	lines := make([]repository.ServiceOrderLine, 0, len(items))

	for _, it := range items {
		t := model.ServiceOrderItemType(it.Type)
		if !t.Valid() {
			return nil, apperror.BadRequest("Tipe item harus service atau sparepart")
		}
		if it.Qty <= 0 {
			return nil, apperror.BadRequest("Qty harus lebih dari 0")
		}
		k := key{t, it.ItemID}
		if i, ok := index[k]; ok {
			lines[i].Qty += it.Qty
			continue
		}
		index[k] = len(lines)
		lines = append(lines, repository.ServiceOrderLine{ItemType: t, RefID: it.ItemID, Qty: it.Qty})
	}
	return lines, nil
}

func mapServiceOrderError(err error) error {
	var appErr *apperror.Error
	if errors.As(err, &appErr) {
		return err
	}

	var missing *repository.ServiceOrderItemMissingError
	var inactive *repository.ServiceItemInactiveError
	var stock *repository.InsufficientStockError
	var transition *repository.InvalidTransitionError

	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return apperror.NotFound("Order servis tidak ditemukan")
	case errors.As(err, &missing):
		return apperror.NotFound(missing.Error())
	case errors.As(err, &inactive):
		return apperror.BadRequest(inactive.Error())
	case errors.As(err, &stock):
		return apperror.Conflict(stock.Error())
	case errors.As(err, &transition):
		return apperror.Conflict(transition.Error())
	case errors.Is(err, repository.ErrInvalidDiscount):
		return apperror.BadRequest("Diskon tidak valid")
	case errors.Is(err, repository.ErrMechanicInvalid):
		return apperror.BadRequest("Mekanik tidak valid atau tidak aktif")
	case errors.Is(err, repository.ErrServiceOrderNotEditable):
		return apperror.Conflict("Order servis yang sudah selesai atau dibatalkan tidak dapat diubah")
	case apperror.IsUniqueViolation(err):
		return apperror.Conflict("Nomor order bentrok, silakan coba lagi")
	}
	return apperror.Internal(err)
}

func newServiceOrderNo(t time.Time) string {
	return fmt.Sprintf("SO-%s-%04d", t.Format("20060102-150405"), rand.Intn(10000))
}
