package service

import (
	"context"
	"errors"
	"testing"

	"github.com/elizi199id-cloud/andy-motor-backend/internal/apperror"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/dto"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/model"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/repository"
	"gorm.io/gorm"
)

type fakeServiceOrderRepo struct {
	gotCreate repository.CreateServiceOrderParams
	gotStatus repository.UpdateServiceOrderStatusParams
	gotFilter repository.ServiceOrderFilter
	err       error
}

func (f *fakeServiceOrderRepo) Create(_ context.Context, p repository.CreateServiceOrderParams) (*model.ServiceOrder, error) {
	f.gotCreate = p
	if f.err != nil {
		return nil, f.err
	}
	return &model.ServiceOrder{ID: 1, OrderNo: p.OrderNo, Status: model.ServiceOrderPending}, nil
}
func (f *fakeServiceOrderRepo) FindAll(_ context.Context, fl repository.ServiceOrderFilter, _, _ int) ([]model.ServiceOrder, int64, error) {
	f.gotFilter = fl
	return nil, 0, f.err
}
func (f *fakeServiceOrderRepo) FindByID(_ context.Context, id uint) (*model.ServiceOrder, error) {
	if f.err != nil {
		return nil, f.err
	}
	return &model.ServiceOrder{ID: id}, nil
}
func (f *fakeServiceOrderRepo) ReplaceItems(_ context.Context, p repository.ReplaceServiceOrderItemsParams) (*model.ServiceOrder, error) {
	if f.err != nil {
		return nil, f.err
	}
	return &model.ServiceOrder{ID: p.ID}, nil
}
func (f *fakeServiceOrderRepo) UpdateStatus(_ context.Context, p repository.UpdateServiceOrderStatusParams) (*model.ServiceOrder, error) {
	f.gotStatus = p
	if f.err != nil {
		return nil, f.err
	}
	return &model.ServiceOrder{ID: p.ID, Status: p.Status}, nil
}

type fakeOrderVehicles struct{ vehicle *model.Vehicle }

func (f fakeOrderVehicles) FindByID(_ context.Context, _ uint) (*model.Vehicle, error) {
	if f.vehicle == nil {
		return nil, gorm.ErrRecordNotFound
	}
	return f.vehicle, nil
}

func validOrderReq() dto.CreateServiceOrderRequest {
	return dto.CreateServiceOrderRequest{
		CustomerID: 1, VehicleID: 1, Complaint: "  Mesin kasar  ",
		Items: []dto.ServiceOrderItemRequest{
			{Type: "service", ItemID: 1, Qty: 1},
			{Type: "sparepart", ItemID: 1, Qty: 2},
			{Type: "sparepart", ItemID: 1, Qty: 1},
		},
	}
}

func TestCreateServiceOrderMergesLinesAndTrims(t *testing.T) {
	repo := &fakeServiceOrderRepo{}
	svc := NewServiceOrderService(repo, fakeSaleCustomers{exists: true}, fakeOrderVehicles{vehicle: &model.Vehicle{CustomerID: 1}})

	if _, err := svc.CreateServiceOrder(context.Background(), 7, validOrderReq()); err != nil {
		t.Fatalf("err = %v", err)
	}
	p := repo.gotCreate
	if len(p.Lines) != 2 || p.Lines[1].Qty != 3 {
		t.Errorf("lines = %+v, want sparepart 1 digabung qty 3", p.Lines)
	}
	if p.Complaint != "Mesin kasar" || p.CreatedBy != 7 || p.OrderNo == "" {
		t.Errorf("params = %+v", p)
	}
}

func TestCreateServiceOrderCustomerNotFound(t *testing.T) {
	svc := NewServiceOrderService(&fakeServiceOrderRepo{}, fakeSaleCustomers{exists: false}, fakeOrderVehicles{vehicle: &model.Vehicle{CustomerID: 1}})
	_, err := svc.CreateServiceOrder(context.Background(), 1, validOrderReq())
	if err == nil || saleErrKind(t, err) != apperror.KindNotFound {
		t.Fatalf("err = %v, want not found", err)
	}
}

func TestCreateServiceOrderVehicleNotFound(t *testing.T) {
	svc := NewServiceOrderService(&fakeServiceOrderRepo{}, fakeSaleCustomers{exists: true}, fakeOrderVehicles{})
	_, err := svc.CreateServiceOrder(context.Background(), 1, validOrderReq())
	if err == nil || saleErrKind(t, err) != apperror.KindNotFound {
		t.Fatalf("err = %v, want not found", err)
	}
}

func TestCreateServiceOrderVehicleOfAnotherCustomerRejected(t *testing.T) {
	svc := NewServiceOrderService(&fakeServiceOrderRepo{}, fakeSaleCustomers{exists: true}, fakeOrderVehicles{vehicle: &model.Vehicle{CustomerID: 99}})
	_, err := svc.CreateServiceOrder(context.Background(), 1, validOrderReq())
	if err == nil || saleErrKind(t, err) != apperror.KindBadRequest {
		t.Fatalf("err = %v, want bad request", err)
	}
}

func TestCreateServiceOrderInvalidItemTypeRejected(t *testing.T) {
	svc := NewServiceOrderService(&fakeServiceOrderRepo{}, fakeSaleCustomers{exists: true}, fakeOrderVehicles{vehicle: &model.Vehicle{CustomerID: 1}})
	req := validOrderReq()
	req.Items = []dto.ServiceOrderItemRequest{{Type: "lainnya", ItemID: 1, Qty: 1}}
	_, err := svc.CreateServiceOrder(context.Background(), 1, req)
	if err == nil || saleErrKind(t, err) != apperror.KindBadRequest {
		t.Fatalf("err = %v, want bad request", err)
	}
}

func TestServiceOrderRepoErrorsAreMapped(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want apperror.Kind
	}{
		{"order tidak ada", gorm.ErrRecordNotFound, apperror.KindNotFound},
		{"item tidak ada", &repository.ServiceOrderItemMissingError{Type: model.ServiceOrderItemSparepart, ID: 9}, apperror.KindNotFound},
		{"jasa nonaktif", &repository.ServiceItemInactiveError{ID: 1, Name: "Tune Up"}, apperror.KindBadRequest},
		{"diskon", repository.ErrInvalidDiscount, apperror.KindBadRequest},
		{"mekanik", repository.ErrMechanicInvalid, apperror.KindBadRequest},
		{"stok kurang", &repository.InsufficientStockError{Name: "Busi", Available: 1, Requested: 5}, apperror.KindConflict},
		{"transisi", &repository.InvalidTransitionError{From: model.ServiceOrderPending, To: model.ServiceOrderCompleted}, apperror.KindConflict},
		{"tidak bisa diedit", repository.ErrServiceOrderNotEditable, apperror.KindConflict},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			svc := NewServiceOrderService(&fakeServiceOrderRepo{err: c.err}, fakeSaleCustomers{exists: true}, fakeOrderVehicles{})
			_, err := svc.UpdateServiceOrderStatus(context.Background(), 1, 1, dto.UpdateServiceOrderStatusRequest{Status: "in_progress"})
			if err == nil || saleErrKind(t, err) != c.want {
				t.Fatalf("err = %v, want kind %v", err, c.want)
			}
		})
	}
}

func TestUpdateServiceOrderStatusRejectsPendingAndUnknown(t *testing.T) {
	svc := NewServiceOrderService(&fakeServiceOrderRepo{}, fakeSaleCustomers{}, fakeOrderVehicles{})
	for _, s := range []string{"pending", "selesai", ""} {
		_, err := svc.UpdateServiceOrderStatus(context.Background(), 1, 1, dto.UpdateServiceOrderStatusRequest{Status: s})
		if err == nil || saleErrKind(t, err) != apperror.KindBadRequest {
			t.Errorf("status %q: err = %v, want bad request", s, err)
		}
	}
}

func TestUpdateServiceOrderStatusPassesUserAndMechanic(t *testing.T) {
	repo := &fakeServiceOrderRepo{}
	svc := NewServiceOrderService(repo, fakeSaleCustomers{}, fakeOrderVehicles{})
	_, err := svc.UpdateServiceOrderStatus(context.Background(), 5, 2, dto.UpdateServiceOrderStatusRequest{Status: " In_Progress ", MechanicID: uintPtr(3)})
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	g := repo.gotStatus
	if g.ID != 5 || g.UserID != 2 || g.Status != model.ServiceOrderInProgress || g.MechanicID == nil || *g.MechanicID != 3 {
		t.Errorf("params = %+v", g)
	}
}

func TestGetServiceOrdersInvalidStatusRejected(t *testing.T) {
	svc := NewServiceOrderService(&fakeServiceOrderRepo{}, fakeSaleCustomers{}, fakeOrderVehicles{})
	_, _, err := svc.GetServiceOrders(context.Background(), "", "selesai", 0, 0, 1, 10)
	if err == nil || saleErrKind(t, err) != apperror.KindBadRequest {
		t.Fatalf("err = %v, want bad request", err)
	}
}

func TestGetServiceOrdersNormalizesFilter(t *testing.T) {
	repo := &fakeServiceOrderRepo{}
	svc := NewServiceOrderService(repo, fakeSaleCustomers{}, fakeOrderVehicles{})
	if _, _, err := svc.GetServiceOrders(context.Background(), " bk 12 ", " COMPLETED ", 2, 3, 1, 10); err != nil {
		t.Fatalf("err = %v", err)
	}
	f := repo.gotFilter
	if f.Search != "bk 12" || f.Status != "completed" || f.CustomerID != 2 || f.VehicleID != 3 {
		t.Errorf("filter = %+v", f)
	}
}

func TestGetServiceOrderByIDUnknownErrorBecomesInternal(t *testing.T) {
	svc := NewServiceOrderService(&fakeServiceOrderRepo{err: errors.New("koneksi putus")}, fakeSaleCustomers{}, fakeOrderVehicles{})
	_, err := svc.GetServiceOrderByID(context.Background(), 1)
	if err == nil || saleErrKind(t, err) != apperror.KindInternal {
		t.Fatalf("err = %v, want internal", err)
	}
}
