package service

import (
	"context"
	"errors"
	"testing"

	"github.com/elizi199id-cloud/andy-motor-backend/internal/apperror"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/dto"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/model"
	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
)

type fakeSparepartRepo struct {
	items     map[uint]*model.Sparepart
	nextID    uint
	createErr error
	updateErr error
}

func newFakeSparepartRepo() *fakeSparepartRepo {
	return &fakeSparepartRepo{items: map[uint]*model.Sparepart{}, nextID: 1}
}

func (f *fakeSparepartRepo) Create(_ context.Context, s *model.Sparepart) error {
	if f.createErr != nil {
		return f.createErr
	}
	s.ID = f.nextID
	f.nextID++
	cp := *s
	f.items[s.ID] = &cp
	return nil
}

func (f *fakeSparepartRepo) FindAll(_ context.Context, _, _ string, _ bool, _, _ int) ([]model.Sparepart, int64, error) {
	out := make([]model.Sparepart, 0, len(f.items))
	for _, v := range f.items {
		out = append(out, *v)
	}
	return out, int64(len(out)), nil
}

func (f *fakeSparepartRepo) FindByID(_ context.Context, id uint) (*model.Sparepart, error) {
	v, ok := f.items[id]
	if !ok {
		return nil, gorm.ErrRecordNotFound
	}
	cp := *v
	return &cp, nil
}

func (f *fakeSparepartRepo) Update(_ context.Context, s *model.Sparepart) error {
	if f.updateErr != nil {
		return f.updateErr
	}
	cp := *s
	f.items[s.ID] = &cp
	return nil
}

func (f *fakeSparepartRepo) Delete(_ context.Context, id uint) error {
	delete(f.items, id)
	return nil
}

func sparepartErrKind(t *testing.T, err error) apperror.Kind {
	t.Helper()
	var appErr *apperror.Error
	if !errors.As(err, &appErr) {
		t.Fatalf("error bukan *apperror.Error: %v", err)
	}
	return appErr.Kind
}

func TestCreateSparepartNormalizesAndDefaults(t *testing.T) {
	svc := NewSparepartService(newFakeSparepartRepo())

	got, err := svc.CreateSparepart(context.Background(), dto.CreateSparepartRequest{
		Code: "  oli  yamalube-1 ", Name: " Oli Yamalube ", SellingPrice: 55000, Stock: 10, MinStock: 3,
	})
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if got.Code != "OLI YAMALUBE-1" {
		t.Errorf("code = %q", got.Code)
	}
	if got.Name != "Oli Yamalube" {
		t.Errorf("name = %q", got.Name)
	}
	if got.Unit != "pcs" {
		t.Errorf("unit = %q, want pcs", got.Unit)
	}
	if got.Stock != 10 {
		t.Errorf("stock = %d, want 10", got.Stock)
	}
}

func TestCreateSparepartBlankCodeRejected(t *testing.T) {
	svc := NewSparepartService(newFakeSparepartRepo())

	_, err := svc.CreateSparepart(context.Background(), dto.CreateSparepartRequest{Code: "   ", Name: "Busi"})
	if err == nil || sparepartErrKind(t, err) != apperror.KindValidation {
		t.Fatalf("err = %v, want bad request", err)
	}
}

func TestCreateSparepartDuplicateCodeConflict(t *testing.T) {
	repo := newFakeSparepartRepo()
	repo.createErr = &pgconn.PgError{Code: "23505"}
	svc := NewSparepartService(repo)

	_, err := svc.CreateSparepart(context.Background(), dto.CreateSparepartRequest{Code: "BSI-01", Name: "Busi"})
	if err == nil || sparepartErrKind(t, err) != apperror.KindConflict {
		t.Fatalf("err = %v, want conflict", err)
	}
}

func TestGetSparepartNotFound(t *testing.T) {
	svc := NewSparepartService(newFakeSparepartRepo())

	_, err := svc.GetSparepartByID(context.Background(), 99)
	if err == nil || sparepartErrKind(t, err) != apperror.KindNotFound {
		t.Fatalf("err = %v, want not found", err)
	}
}

func TestUpdateSparepartDoesNotChangeStock(t *testing.T) {
	svc := NewSparepartService(newFakeSparepartRepo())
	ctx := context.Background()

	created, err := svc.CreateSparepart(ctx, dto.CreateSparepartRequest{Code: "BSI-01", Name: "Busi", Stock: 7})
	if err != nil {
		t.Fatal(err)
	}

	updated, err := svc.UpdateSparepart(ctx, created.ID, dto.UpdateSparepartRequest{
		Code: "bsi-01", Name: "Busi NGK", SellingPrice: 25000, MinStock: 2,
	})
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if updated.Stock != 7 {
		t.Errorf("stock = %d, want 7 (tidak boleh berubah lewat PUT)", updated.Stock)
	}
	if updated.Name != "Busi NGK" || updated.SellingPrice != 25000 || updated.MinStock != 2 {
		t.Errorf("update tidak tersimpan: %+v", updated)
	}
}

func TestUpdateSparepartDuplicateCodeConflict(t *testing.T) {
	repo := newFakeSparepartRepo()
	svc := NewSparepartService(repo)
	ctx := context.Background()

	created, _ := svc.CreateSparepart(ctx, dto.CreateSparepartRequest{Code: "A-1", Name: "Item A"})
	repo.updateErr = &pgconn.PgError{Code: "23505"}

	_, err := svc.UpdateSparepart(ctx, created.ID, dto.UpdateSparepartRequest{Code: "B-1", Name: "Item A"})
	if err == nil || sparepartErrKind(t, err) != apperror.KindConflict {
		t.Fatalf("err = %v, want conflict", err)
	}
}

func TestDeleteSparepart(t *testing.T) {
	svc := NewSparepartService(newFakeSparepartRepo())
	ctx := context.Background()

	created, _ := svc.CreateSparepart(ctx, dto.CreateSparepartRequest{Code: "A-1", Name: "Item A"})
	if err := svc.DeleteSparepart(ctx, created.ID); err != nil {
		t.Fatalf("err = %v", err)
	}
	if err := svc.DeleteSparepart(ctx, created.ID); err == nil || sparepartErrKind(t, err) != apperror.KindNotFound {
		t.Fatalf("hapus kedua kali: err = %v, want not found", err)
	}
}
