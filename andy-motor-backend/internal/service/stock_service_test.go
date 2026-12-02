package service

import (
	"context"
	"testing"

	"github.com/elizi199id-cloud/andy-motor-backend/internal/apperror"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/dto"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/model"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/repository"
)

type fakeStockRepo struct {
	gotIn     repository.StockInParams
	gotAdjust repository.StockAdjustParams
	gotType   string
	err       error
}

func (f *fakeStockRepo) FindAll(_ context.Context, _ uint, t string, _, _ int) ([]repository.StockMovementRow, int64, error) {
	f.gotType = t
	return nil, 0, f.err
}
func (f *fakeStockRepo) StockIn(_ context.Context, p repository.StockInParams) (*model.StockMovement, error) {
	f.gotIn = p
	if f.err != nil {
		return nil, f.err
	}
	return &model.StockMovement{ID: 1, Type: model.StockIn}, nil
}
func (f *fakeStockRepo) Adjust(_ context.Context, p repository.StockAdjustParams) (*model.StockMovement, error) {
	f.gotAdjust = p
	if f.err != nil {
		return nil, f.err
	}
	return &model.StockMovement{ID: 1, Type: model.StockAdjustment}, nil
}

func stockIntPtr(v int) *int { return &v }

func TestStockInTrimsNoteAndPassesUser(t *testing.T) {
	repo := &fakeStockRepo{}
	svc := NewStockService(repo)

	_, err := svc.StockIn(context.Background(), 2, dto.StockInRequest{SparepartID: 1, Qty: 5, Note: "  dari supplier  "})
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if repo.gotIn.Note != "dari supplier" || repo.gotIn.UserID != 2 || repo.gotIn.Qty != 5 {
		t.Errorf("params = %+v", repo.gotIn)
	}
}

func TestStockInInvalidQtyRejected(t *testing.T) {
	svc := NewStockService(&fakeStockRepo{})
	_, err := svc.StockIn(context.Background(), 1, dto.StockInRequest{SparepartID: 1, Qty: 0})
	if err == nil || saleErrKind(t, err) != apperror.KindBadRequest {
		t.Fatalf("err = %v, want bad request", err)
	}
}

func TestStockInSparepartMissingNotFound(t *testing.T) {
	svc := NewStockService(&fakeStockRepo{err: &repository.SparepartMissingError{ID: 9}})
	_, err := svc.StockIn(context.Background(), 1, dto.StockInRequest{SparepartID: 9, Qty: 1})
	if err == nil || saleErrKind(t, err) != apperror.KindNotFound {
		t.Fatalf("err = %v, want not found", err)
	}
}

func TestAdjustAllowsZeroStock(t *testing.T) {
	repo := &fakeStockRepo{}
	svc := NewStockService(repo)
	_, err := svc.Adjust(context.Background(), 1, dto.StockAdjustRequest{SparepartID: 1, NewStock: stockIntPtr(0), Note: "barang rusak"})
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if repo.gotAdjust.NewStock != 0 {
		t.Errorf("new stock = %d, want 0", repo.gotAdjust.NewStock)
	}
}

func TestAdjustBlankNoteRejected(t *testing.T) {
	svc := NewStockService(&fakeStockRepo{})
	_, err := svc.Adjust(context.Background(), 1, dto.StockAdjustRequest{SparepartID: 1, NewStock: stockIntPtr(3), Note: "   "})
	if err == nil || saleErrKind(t, err) != apperror.KindBadRequest {
		t.Fatalf("err = %v, want bad request", err)
	}
}

func TestAdjustNoChangeBadRequest(t *testing.T) {
	svc := NewStockService(&fakeStockRepo{err: repository.ErrNoStockChange})
	_, err := svc.Adjust(context.Background(), 1, dto.StockAdjustRequest{SparepartID: 1, NewStock: stockIntPtr(3), Note: "opname"})
	if err == nil || saleErrKind(t, err) != apperror.KindBadRequest {
		t.Fatalf("err = %v, want bad request", err)
	}
}

func TestGetMovementsInvalidTypeRejected(t *testing.T) {
	svc := NewStockService(&fakeStockRepo{})
	_, _, err := svc.GetMovements(context.Background(), 0, "keluar", 1, 10)
	if err == nil || saleErrKind(t, err) != apperror.KindBadRequest {
		t.Fatalf("err = %v, want bad request", err)
	}
}

func TestGetMovementsNormalizesType(t *testing.T) {
	repo := &fakeStockRepo{}
	svc := NewStockService(repo)
	if _, _, err := svc.GetMovements(context.Background(), 0, " OUT ", 1, 10); err != nil {
		t.Fatalf("err = %v", err)
	}
	if repo.gotType != "out" {
		t.Errorf("type = %q, want out", repo.gotType)
	}
}
