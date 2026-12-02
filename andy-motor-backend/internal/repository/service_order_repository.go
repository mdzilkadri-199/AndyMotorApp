package repository

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/elizi199id-cloud/andy-motor-backend/internal/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrMechanicInvalid         = errors.New("mekanik tidak valid")
	ErrServiceOrderNotEditable = errors.New("order servis tidak dapat diubah")
)

type ServiceOrderItemMissingError struct {
	Type model.ServiceOrderItemType
	ID   uint
}

func (e *ServiceOrderItemMissingError) Error() string {
	if e.Type == model.ServiceOrderItemService {
		return fmt.Sprintf("jasa servis id %d tidak ditemukan", e.ID)
	}
	return fmt.Sprintf("sparepart id %d tidak ditemukan", e.ID)
}

type ServiceItemInactiveError struct {
	ID   uint
	Name string
}

func (e *ServiceItemInactiveError) Error() string {
	return fmt.Sprintf("jasa servis %s tidak aktif", e.Name)
}

type InvalidTransitionError struct {
	From, To model.ServiceOrderStatus
}

func (e *InvalidTransitionError) Error() string {
	return fmt.Sprintf("status tidak dapat diubah dari %s ke %s", e.From, e.To)
}

type ServiceOrderLine struct {
	ItemType model.ServiceOrderItemType
	RefID    uint // id jasa servis atau id sparepart, sesuai ItemType
	Qty      int
}

type CreateServiceOrderParams struct {
	OrderNo    string
	CustomerID uint
	VehicleID  uint
	MechanicID *uint
	Complaint  string
	Discount   int64
	Note       string
	CreatedBy  uint
	Lines      []ServiceOrderLine
}

type ReplaceServiceOrderItemsParams struct {
	ID       uint
	Discount int64
	Lines    []ServiceOrderLine
}

type UpdateServiceOrderStatusParams struct {
	ID         uint
	Status     model.ServiceOrderStatus
	MechanicID *uint
	UserID     uint
}

type ServiceOrderFilter struct {
	Search     string
	Status     string
	CustomerID uint
	VehicleID  uint
}

type ServiceOrderRepository interface {
	Create(ctx context.Context, p CreateServiceOrderParams) (*model.ServiceOrder, error)
	FindAll(ctx context.Context, f ServiceOrderFilter, limit, offset int) ([]model.ServiceOrder, int64, error)
	FindByID(ctx context.Context, id uint) (*model.ServiceOrder, error)
	ReplaceItems(ctx context.Context, p ReplaceServiceOrderItemsParams) (*model.ServiceOrder, error)
	// UpdateStatus mengubah status; saat completed, stok sparepart dikurangi dalam transaksi yang sama.
	UpdateStatus(ctx context.Context, p UpdateServiceOrderStatusParams) (*model.ServiceOrder, error)
}

type serviceOrderRepository struct {
	db *gorm.DB
}

func NewServiceOrderRepository(db *gorm.DB) ServiceOrderRepository {
	return &serviceOrderRepository{db: db}
}

func ensureActiveMechanic(tx *gorm.DB, mechanicID *uint) error {
	if mechanicID == nil {
		return nil
	}
	var n int64
	err := tx.Model(&model.User{}).
		Where("id = ? AND role = ? AND status = ?", *mechanicID, model.RoleMekanik, model.UserStatusActive).
		Count(&n).Error
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrMechanicInvalid
	}
	return nil
}

// buildServiceOrderItems memvalidasi tiap baris dan mengambil snapshot nama + harga.
func buildServiceOrderItems(tx *gorm.DB, lines []ServiceOrderLine) ([]model.ServiceOrderItem, int64, error) {
	items := make([]model.ServiceOrderItem, 0, len(lines))
	var subtotal int64

	for _, ln := range lines {
		item := model.ServiceOrderItem{ItemType: ln.ItemType, Qty: ln.Qty}
		var price int64

		switch ln.ItemType {
		case model.ServiceOrderItemService:
			var si model.ServiceItem
			if err := tx.First(&si, ln.RefID).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return nil, 0, &ServiceOrderItemMissingError{Type: ln.ItemType, ID: ln.RefID}
				}
				return nil, 0, err
			}
			if !si.Active {
				return nil, 0, &ServiceItemInactiveError{ID: si.ID, Name: si.Name}
			}
			id := si.ID
			item.ServiceItemID = &id
			item.Name = si.Name
			price = si.Price
		case model.ServiceOrderItemSparepart:
			var sp model.Sparepart
			if err := tx.First(&sp, ln.RefID).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return nil, 0, &ServiceOrderItemMissingError{Type: ln.ItemType, ID: ln.RefID}
				}
				return nil, 0, err
			}
			id := sp.ID
			item.SparepartID = &id
			item.Name = sp.Name
			price = sp.SellingPrice
		default:
			return nil, 0, fmt.Errorf("tipe item tidak dikenal: %s", ln.ItemType)
		}

		item.UnitPrice = price
		item.Subtotal = price * int64(ln.Qty)
		subtotal += item.Subtotal
		items = append(items, item)
	}
	return items, subtotal, nil
}

func (r *serviceOrderRepository) Create(ctx context.Context, p CreateServiceOrderParams) (*model.ServiceOrder, error) {
	var order model.ServiceOrder
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := ensureActiveMechanic(tx, p.MechanicID); err != nil {
			return err
		}
		items, subtotal, err := buildServiceOrderItems(tx, p.Lines)
		if err != nil {
			return err
		}
		if p.Discount < 0 || p.Discount > subtotal {
			return ErrInvalidDiscount
		}

		order = model.ServiceOrder{
			OrderNo:    p.OrderNo,
			CustomerID: p.CustomerID,
			VehicleID:  p.VehicleID,
			MechanicID: p.MechanicID,
			Complaint:  p.Complaint,
			Status:     model.ServiceOrderPending,
			Subtotal:   subtotal,
			Discount:   p.Discount,
			Total:      subtotal - p.Discount,
			Note:       p.Note,
			CreatedBy:  p.CreatedBy,
		}
		if err := tx.Create(&order).Error; err != nil {
			return err
		}
		for i := range items {
			items[i].ServiceOrderID = order.ID
		}
		return tx.Create(&items).Error
	})
	if err != nil {
		return nil, err
	}
	return r.FindByID(ctx, order.ID)
}

func (r *serviceOrderRepository) FindAll(ctx context.Context, f ServiceOrderFilter, limit, offset int) ([]model.ServiceOrder, int64, error) {
	var orders []model.ServiceOrder
	var total int64

	query := r.db.WithContext(ctx).Model(&model.ServiceOrder{})
	if f.Status != "" {
		query = query.Where("status = ?", f.Status)
	}
	if f.CustomerID != 0 {
		query = query.Where("customer_id = ?", f.CustomerID)
	}
	if f.VehicleID != 0 {
		query = query.Where("vehicle_id = ?", f.VehicleID)
	}
	if f.Search != "" {
		like := "%" + f.Search + "%"
		query = query.Where(
			"order_no ILIKE ? OR vehicle_id IN (SELECT id FROM vehicles WHERE plate_number ILIKE ?)", like, like)
	}
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Unscoped: riwayat tetap menampilkan pelanggan/kendaraan yang sudah di-soft-delete.
	err := query.
		Preload("Customer", func(db *gorm.DB) *gorm.DB { return db.Unscoped() }).
		Preload("Vehicle", func(db *gorm.DB) *gorm.DB { return db.Unscoped() }).
		Preload("Items", func(db *gorm.DB) *gorm.DB { return db.Order("id ASC") }).
		Order("created_at DESC, id DESC").
		Limit(limit).Offset(offset).
		Find(&orders).Error
	return orders, total, err
}

func (r *serviceOrderRepository) FindByID(ctx context.Context, id uint) (*model.ServiceOrder, error) {
	var order model.ServiceOrder
	err := r.db.WithContext(ctx).
		Preload("Customer", func(db *gorm.DB) *gorm.DB { return db.Unscoped() }).
		Preload("Vehicle", func(db *gorm.DB) *gorm.DB { return db.Unscoped() }).
		Preload("Items", func(db *gorm.DB) *gorm.DB { return db.Order("id ASC") }).
		First(&order, id).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

func (r *serviceOrderRepository) ReplaceItems(ctx context.Context, p ReplaceServiceOrderItemsParams) (*model.ServiceOrder, error) {
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var order model.ServiceOrder
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&order, p.ID).Error; err != nil {
			return err // gorm.ErrRecordNotFound dipetakan di service
		}
		if !order.Status.Editable() {
			return ErrServiceOrderNotEditable
		}

		items, subtotal, err := buildServiceOrderItems(tx, p.Lines)
		if err != nil {
			return err
		}
		if p.Discount < 0 || p.Discount > subtotal {
			return ErrInvalidDiscount
		}

		if err := tx.Where("service_order_id = ?", order.ID).Delete(&model.ServiceOrderItem{}).Error; err != nil {
			return err
		}
		for i := range items {
			items[i].ServiceOrderID = order.ID
		}
		if err := tx.Create(&items).Error; err != nil {
			return err
		}
		return tx.Model(&order).Updates(map[string]any{
			"subtotal": subtotal,
			"discount": p.Discount,
			"total":    subtotal - p.Discount,
		}).Error
	})
	if err != nil {
		return nil, err
	}
	return r.FindByID(ctx, p.ID)
}

func (r *serviceOrderRepository) UpdateStatus(ctx context.Context, p UpdateServiceOrderStatusParams) (*model.ServiceOrder, error) {
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var order model.ServiceOrder
		// Lock order agar dua perubahan status bersamaan tidak mengurangi stok dua kali.
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&order, p.ID).Error; err != nil {
			return err
		}
		if !order.Status.CanTransitionTo(p.Status) {
			return &InvalidTransitionError{From: order.Status, To: p.Status}
		}
		if err := ensureActiveMechanic(tx, p.MechanicID); err != nil {
			return err
		}

		updates := map[string]any{"status": p.Status}
		if p.MechanicID != nil {
			updates["mechanic_id"] = *p.MechanicID
		}
		now := time.Now()
		switch p.Status {
		case model.ServiceOrderInProgress:
			updates["started_at"] = now
		case model.ServiceOrderCompleted:
			updates["completed_at"] = now
			if err := consumeServiceOrderStock(tx, order.ID, p.UserID); err != nil {
				return err
			}
		}
		return tx.Model(&order).Updates(updates).Error
	})
	if err != nil {
		return nil, err
	}
	return r.FindByID(ctx, p.ID)
}

// consumeServiceOrderStock mengurangi stok semua sparepart di order dan mencatat movement.
func consumeServiceOrderStock(tx *gorm.DB, orderID, userID uint) error {
	var items []model.ServiceOrderItem
	if err := tx.Where("service_order_id = ? AND item_type = ?", orderID, model.ServiceOrderItemSparepart).
		Find(&items).Error; err != nil {
		return err
	}

	need := map[uint]int{}
	for _, it := range items {
		if it.SparepartID == nil {
			continue
		}
		need[*it.SparepartID] += it.Qty
	}
	ids := make([]uint, 0, len(need))
	for id := range need {
		ids = append(ids, id)
	}
	// Urutan lock konsisten supaya tidak deadlock dengan transaksi lain.
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })

	for _, id := range ids {
		qty := need[id]
		var sp model.Sparepart
		// Unscoped: pekerjaan sudah dilakukan, stok tetap dipotong walau sparepart sudah di-soft-delete.
		if err := tx.Unscoped().Clauses(clause.Locking{Strength: "UPDATE"}).First(&sp, id).Error; err != nil {
			return err
		}
		if sp.Stock < qty {
			return &InsufficientStockError{ID: sp.ID, Name: sp.Name, Available: sp.Stock, Requested: qty}
		}
		after := sp.Stock - qty
		if err := tx.Unscoped().Model(&model.Sparepart{}).Where("id = ?", sp.ID).Update("stock", after).Error; err != nil {
			return err
		}
		if err := tx.Create(&model.StockMovement{
			SparepartID:   sp.ID,
			Type:          model.StockOut,
			Qty:           qty,
			StockBefore:   sp.Stock,
			StockAfter:    after,
			ReferenceType: "service_order",
			ReferenceID:   orderID,
			CreatedBy:     userID,
		}).Error; err != nil {
			return err
		}
	}
	return nil
}
