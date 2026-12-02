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

type fakeServiceItemRepo struct {
	items     map[uint]*model.ServiceItem
	nextID    uint
	createErr error
	updateErr error
}

func newFakeServiceItemRepo() *fakeServiceItemRepo {
	return &fakeServiceItemRepo{items: map[uint]*model.ServiceItem{}, nextID: 1}
}

func (f *fakeServiceItemRepo) Create(_ context.Context, s *model.ServiceItem) error {
	if f.createErr != nil {
		return f.createErr
	}
	s.ID = f.nextID
	f.nextID++
	cp := *s
	f.items[s.ID] = &cp
	return nil
}

func (f *fakeServiceItemRepo) FindAll(_ context.Context, _, _ string, _ *bool, _, _ int) ([]model.ServiceItem, int64, error) {
	out := make([]model.ServiceItem, 0, len(f.items))
	for _, v := range f.items {
		out = append(out, *v)
	}
	return out, int64(len(out)), nil
}

func (f *fakeServiceItemRepo) FindByID(_ context.Context, id uint) (*model.ServiceItem, error) {
	v, ok := f.items[id]
	if !ok {
		return nil, gorm.ErrRecordNotFound
	}
	cp := *v
	return &cp, nil
}

func (f *fakeServiceItemRepo) Update(_ context.Context, s *model.ServiceItem) error {
	if f.updateErr != nil {
		return f.updateErr
	}
	cp := *s
	f.items[s.ID] = &cp
	return nil
}

func (f *fakeServiceItemRepo) Delete(_ context.Context, id uint) error {
	delete(f.items, id)
	return nil
}

func serviceItemErrKind(t *testing.T, err error) apperror.Kind {
	t.Helper()
	var appErr *apperror.Error
	if !errors.As(err, &appErr) {
		t.Fatalf("error bukan *apperror.Error: %v", err)
	}
	return appErr.Kind
}

func svcBoolPtr(b bool) *bool { return &b }

func TestCreateServiceItemNormalizesAndDefaultsActive(t *testing.T) {
	svc := NewServiceItemService(newFakeServiceItemRepo())

	got, err := svc.CreateServiceItem(context.Background(), dto.CreateServiceItemRequest{
		Code: "  ganti  oli-1 ", Name: " Ganti Oli ", Category: "  ganti   oli ", EstimatedMinutes: 30, Price: 25000,
	})
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if got.Code != "GANTI OLI-1" {
		t.Errorf("code = %q", got.Code)
	}
	if got.Name != "Ganti Oli" {
		t.Errorf("name = %q", got.Name)
	}
	if got.Category != "Ganti Oli" {
		t.Errorf("category = %q, want Ganti Oli", got.Category)
	}
	if got.EstimatedMinutes != 30 || got.Price != 25000 {
		t.Errorf("minutes/price = %d/%d", got.EstimatedMinutes, got.Price)
	}
	if !got.Active {
		t.Errorf("active = false, want true (default)")
	}
}

func TestCreateServiceItemExplicitInactive(t *testing.T) {
	svc := NewServiceItemService(newFakeServiceItemRepo())

	got, err := svc.CreateServiceItem(context.Background(), dto.CreateServiceItemRequest{
		Code: "SRV-02", Name: "Tune Up", Category: "Mesin", Active: svcBoolPtr(false),
	})
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if got.Active {
		t.Errorf("active = true, want false")
	}
}

func TestCreateServiceItemBlankCodeRejected(t *testing.T) {
	svc := NewServiceItemService(newFakeServiceItemRepo())

	_, err := svc.CreateServiceItem(context.Background(), dto.CreateServiceItemRequest{Code: "   ", Name: "Tune Up", Category: "Mesin"})
	if err == nil || serviceItemErrKind(t, err) != apperror.KindValidation {
		t.Fatalf("err = %v, want bad request", err)
	}
}

func TestCreateServiceItemInvalidCategoryRejected(t *testing.T) {
	svc := NewServiceItemService(newFakeServiceItemRepo())

	_, err := svc.CreateServiceItem(context.Background(), dto.CreateServiceItemRequest{Code: "SRV-01", Name: "Tune Up", Category: "Cat Body"})
	if err == nil || serviceItemErrKind(t, err) != apperror.KindValidation {
		t.Fatalf("err = %v, want bad request", err)
	}
}

func TestCreateServiceItemDuplicateCodeConflict(t *testing.T) {
	repo := newFakeServiceItemRepo()
	repo.createErr = &pgconn.PgError{Code: "23505"}
	svc := NewServiceItemService(repo)

	_, err := svc.CreateServiceItem(context.Background(), dto.CreateServiceItemRequest{Code: "SRV-01", Name: "Tune Up", Category: "Mesin"})
	if err == nil || serviceItemErrKind(t, err) != apperror.KindConflict {
		t.Fatalf("err = %v, want conflict", err)
	}
}

func TestGetServiceItemNotFound(t *testing.T) {
	svc := NewServiceItemService(newFakeServiceItemRepo())

	_, err := svc.GetServiceItemByID(context.Background(), 99)
	if err == nil || serviceItemErrKind(t, err) != apperror.KindNotFound {
		t.Fatalf("err = %v, want not found", err)
	}
}

func TestUpdateServiceItem(t *testing.T) {
	svc := NewServiceItemService(newFakeServiceItemRepo())
	ctx := context.Background()

	created, err := svc.CreateServiceItem(ctx, dto.CreateServiceItemRequest{Code: "SRV-01", Name: "Tune Up", Category: "Mesin", Price: 50000})
	if err != nil {
		t.Fatal(err)
	}

	updated, err := svc.UpdateServiceItem(ctx, created.ID, dto.UpdateServiceItemRequest{
		Code: "srv-01", Name: "Tune Up Lengkap", Category: "Servis Berkala", EstimatedMinutes: 90, Price: 75000,
	})
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if updated.Code != "SRV-01" || updated.Name != "Tune Up Lengkap" || updated.Category != "Servis Berkala" ||
		updated.EstimatedMinutes != 90 || updated.Price != 75000 {
		t.Errorf("update tidak tersimpan: %+v", updated)
	}
}

func TestUpdateServiceItemKeepsActiveWhenOmitted(t *testing.T) {
	svc := NewServiceItemService(newFakeServiceItemRepo())
	ctx := context.Background()

	created, _ := svc.CreateServiceItem(ctx, dto.CreateServiceItemRequest{Code: "SRV-01", Name: "Tune Up", Category: "Mesin", Active: svcBoolPtr(false)})

	updated, err := svc.UpdateServiceItem(ctx, created.ID, dto.UpdateServiceItemRequest{Code: "SRV-01", Name: "Tune Up", Category: "Mesin"})
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if updated.Active {
		t.Errorf("active = true, want tetap false saat tidak dikirim")
	}

	updated, err = svc.UpdateServiceItem(ctx, created.ID, dto.UpdateServiceItemRequest{Code: "SRV-01", Name: "Tune Up", Category: "Mesin", Active: svcBoolPtr(true)})
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if !updated.Active {
		t.Errorf("active = false, want true setelah dikirim true")
	}
}

func TestUpdateServiceItemDuplicateCodeConflict(t *testing.T) {
	repo := newFakeServiceItemRepo()
	svc := NewServiceItemService(repo)
	ctx := context.Background()

	created, _ := svc.CreateServiceItem(ctx, dto.CreateServiceItemRequest{Code: "A-1", Name: "Jasa A", Category: "Rem"})
	repo.updateErr = &pgconn.PgError{Code: "23505"}

	_, err := svc.UpdateServiceItem(ctx, created.ID, dto.UpdateServiceItemRequest{Code: "B-1", Name: "Jasa A", Category: "Rem"})
	if err == nil || serviceItemErrKind(t, err) != apperror.KindConflict {
		t.Fatalf("err = %v, want conflict", err)
	}
}

func TestDeleteServiceItem(t *testing.T) {
	svc := NewServiceItemService(newFakeServiceItemRepo())
	ctx := context.Background()

	created, _ := svc.CreateServiceItem(ctx, dto.CreateServiceItemRequest{Code: "A-1", Name: "Jasa A", Category: "Ban"})
	if err := svc.DeleteServiceItem(ctx, created.ID); err != nil {
		t.Fatalf("err = %v", err)
	}
	if err := svc.DeleteServiceItem(ctx, created.ID); err == nil || serviceItemErrKind(t, err) != apperror.KindNotFound {
		t.Fatalf("hapus kedua kali: err = %v, want not found", err)
	}
}
