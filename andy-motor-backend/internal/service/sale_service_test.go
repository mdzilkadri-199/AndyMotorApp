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

type fakeSaleRepo struct {
	gotParams repository.CreateSaleParams
	createErr error
	cancelErr error
}

func (f *fakeSaleRepo) Create(_ context.Context, p repository.CreateSaleParams) (*model.Sale, error) {
	f.gotParams = p
	if f.createErr != nil {
		return nil, f.createErr
	}
	return &model.Sale{ID: 1, InvoiceNo: p.InvoiceNo, UserID: p.UserID, Status: model.SaleStatusCompleted}, nil
}
func (f *fakeSaleRepo) FindAll(context.Context, string, string, int, int) ([]model.Sale, int64, error) {
	return nil, 0, nil
}
func (f *fakeSaleRepo) FindByID(context.Context, uint) (*model.Sale, error) {
	return nil, gorm.ErrRecordNotFound
}
func (f *fakeSaleRepo) Cancel(context.Context, uint, uint) (*model.Sale, error) {
	if f.cancelErr != nil {
		return nil, f.cancelErr
	}
	return &model.Sale{ID: 1, Status: model.SaleStatusCancelled}, nil
}

type fakeSaleCustomers struct{ exists bool }

func (f fakeSaleCustomers) FindByID(_ context.Context, id uint) (*model.Customer, error) {
	if !f.exists {
		return nil, gorm.ErrRecordNotFound
	}
	return &model.Customer{}, nil
}

func saleErrKind(t *testing.T, err error) apperror.Kind {
	t.Helper()
	var appErr *apperror.Error
	if !errors.As(err, &appErr) {
		t.Fatalf("error bukan *apperror.Error: %v", err)
	}
	return appErr.Kind
}

func uintPtr(v uint) *uint { return &v }

func TestCreateSaleMergesDuplicateItems(t *testing.T) {
	repo := &fakeSaleRepo{}
	svc := NewSaleService(repo, fakeSaleCustomers{exists: true})

	_, err := svc.CreateSale(context.Background(), 7, dto.CreateSaleRequest{
		Items: []dto.SaleItemRequest{{SparepartID: 1, Qty: 2}, {SparepartID: 2, Qty: 1}, {SparepartID: 1, Qty: 3}},
	})
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if len(repo.gotParams.Lines) != 2 || repo.gotParams.Lines[0].Qty != 5 {
		t.Errorf("lines = %+v, want sparepart 1 digabung qty 5", repo.gotParams.Lines)
	}
	if repo.gotParams.UserID != 7 {
		t.Errorf("user id = %d, want 7", repo.gotParams.UserID)
	}
	if repo.gotParams.InvoiceNo == "" {
		t.Errorf("invoice kosong")
	}
}

func TestCreateSaleEmptyItemsRejected(t *testing.T) {
	svc := NewSaleService(&fakeSaleRepo{}, fakeSaleCustomers{exists: true})
	_, err := svc.CreateSale(context.Background(), 1, dto.CreateSaleRequest{})
	if err == nil || saleErrKind(t, err) != apperror.KindBadRequest {
		t.Fatalf("err = %v, want bad request", err)
	}
}

func TestCreateSaleInvalidQtyRejected(t *testing.T) {
	svc := NewSaleService(&fakeSaleRepo{}, fakeSaleCustomers{exists: true})
	_, err := svc.CreateSale(context.Background(), 1, dto.CreateSaleRequest{
		Items: []dto.SaleItemRequest{{SparepartID: 1, Qty: 0}},
	})
	if err == nil || saleErrKind(t, err) != apperror.KindBadRequest {
		t.Fatalf("err = %v, want bad request", err)
	}
}

func TestCreateSaleCustomerNotFound(t *testing.T) {
	svc := NewSaleService(&fakeSaleRepo{}, fakeSaleCustomers{exists: false})
	_, err := svc.CreateSale(context.Background(), 1, dto.CreateSaleRequest{
		CustomerID: uintPtr(99),
		Items:      []dto.SaleItemRequest{{SparepartID: 1, Qty: 1}},
	})
	if err == nil || saleErrKind(t, err) != apperror.KindNotFound {
		t.Fatalf("err = %v, want not found", err)
	}
}

func TestCreateSaleInsufficientStockConflict(t *testing.T) {
	repo := &fakeSaleRepo{createErr: &repository.InsufficientStockError{ID: 1, Name: "Busi", Available: 1, Requested: 5}}
	svc := NewSaleService(repo, fakeSaleCustomers{exists: true})
	_, err := svc.CreateSale(context.Background(), 1, dto.CreateSaleRequest{
		Items: []dto.SaleItemRequest{{SparepartID: 1, Qty: 5}},
	})
	if err == nil || saleErrKind(t, err) != apperror.KindConflict {
		t.Fatalf("err = %v, want conflict", err)
	}
}

func TestCreateSaleInvalidDiscountBadRequest(t *testing.T) {
	repo := &fakeSaleRepo{createErr: repository.ErrInvalidDiscount}
	svc := NewSaleService(repo, fakeSaleCustomers{exists: true})
	_, err := svc.CreateSale(context.Background(), 1, dto.CreateSaleRequest{
		Discount: 999999, Items: []dto.SaleItemRequest{{SparepartID: 1, Qty: 1}},
	})
	if err == nil || saleErrKind(t, err) != apperror.KindBadRequest {
		t.Fatalf("err = %v, want bad request", err)
	}
}

func TestCancelSaleAlreadyCancelledConflict(t *testing.T) {
	svc := NewSaleService(&fakeSaleRepo{cancelErr: repository.ErrSaleAlreadyCancelled}, fakeSaleCustomers{})
	_, err := svc.CancelSale(context.Background(), 1, 1)
	if err == nil || saleErrKind(t, err) != apperror.KindConflict {
		t.Fatalf("err = %v, want conflict", err)
	}
}

func TestCancelSaleNotFound(t *testing.T) {
	svc := NewSaleService(&fakeSaleRepo{cancelErr: gorm.ErrRecordNotFound}, fakeSaleCustomers{})
	_, err := svc.CancelSale(context.Background(), 1, 1)
	if err == nil || saleErrKind(t, err) != apperror.KindNotFound {
		t.Fatalf("err = %v, want not found", err)
	}
}

func TestGetSaleByIDNotFound(t *testing.T) {
	svc := NewSaleService(&fakeSaleRepo{}, fakeSaleCustomers{})
	_, err := svc.GetSaleByID(context.Background(), 99)
	if err == nil || saleErrKind(t, err) != apperror.KindNotFound {
		t.Fatalf("err = %v, want not found", err)
	}
}
