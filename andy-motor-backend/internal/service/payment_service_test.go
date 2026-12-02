package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/elizi199id-cloud/andy-motor-backend/internal/apperror"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/dto"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/model"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/pagination"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/repository"
	"gorm.io/gorm"
)

type payFakeRepo struct {
	createCalled bool
	createParams repository.CreatePaymentParams
	createErr    error

	voidCalled bool
	voidParams repository.VoidPaymentParams
	voidErr    error

	findCalled bool
	findFilter repository.PaymentFilter
	findLimit  int
	findOffset int
}

func (f *payFakeRepo) Create(_ context.Context, p repository.CreatePaymentParams) (*model.Payment, error) {
	f.createCalled = true
	f.createParams = p
	if f.createErr != nil {
		return nil, f.createErr
	}
	return &model.Payment{ID: 1, PaymentNo: p.PaymentNo, Amount: p.Amount, Status: model.PaymentActive}, nil
}

func (f *payFakeRepo) FindAll(_ context.Context, flt repository.PaymentFilter, limit, offset int) ([]model.Payment, int64, error) {
	f.findCalled = true
	f.findFilter = flt
	f.findLimit = limit
	f.findOffset = offset
	return nil, 0, nil
}

func (f *payFakeRepo) FindByID(_ context.Context, id uint) (*model.Payment, error) {
	return &model.Payment{ID: id}, nil
}

func (f *payFakeRepo) Void(_ context.Context, p repository.VoidPaymentParams) (*model.Payment, error) {
	f.voidCalled = true
	f.voidParams = p
	if f.voidErr != nil {
		return nil, f.voidErr
	}
	return &model.Payment{ID: p.ID, Status: model.PaymentVoided}, nil
}

func payKind(err error) apperror.Kind { return apperror.From(err).Kind }

func payInt64Ptr(v int64) *int64 { return &v }

func payValidRequest() dto.CreatePaymentRequest {
	return dto.CreatePaymentRequest{Type: "sale", RefID: 1, Method: "transfer", Amount: 1000}
}

func TestCreatePayment_CashWithChange(t *testing.T) {
	repo := &payFakeRepo{}
	svc := NewPaymentService(repo)

	_, err := svc.CreatePayment(context.Background(), 7, dto.CreatePaymentRequest{
		Type: "sale", RefID: 1, Method: "cash", Amount: 40000, CashReceived: payInt64Ptr(50000),
	})
	if err != nil {
		t.Fatalf("error tak terduga: %v", err)
	}
	p := repo.createParams
	if p.ChangeAmount != 10000 {
		t.Errorf("kembalian = %d, harap 10000", p.ChangeAmount)
	}
	if p.CashReceived == nil || *p.CashReceived != 50000 {
		t.Errorf("cash_received tidak diteruskan dengan benar: %v", p.CashReceived)
	}
	if p.ReceivedBy != 7 {
		t.Errorf("received_by = %d, harap 7", p.ReceivedBy)
	}
	if !strings.HasPrefix(p.PaymentNo, "PAY-") {
		t.Errorf("payment_no tidak berawalan PAY-: %q", p.PaymentNo)
	}
}

func TestCreatePayment_CashExactWhenNoCashReceived(t *testing.T) {
	repo := &payFakeRepo{}
	svc := NewPaymentService(repo)

	_, err := svc.CreatePayment(context.Background(), 1, dto.CreatePaymentRequest{
		Type: "service_order", RefID: 2, Method: "cash", Amount: 25000,
	})
	if err != nil {
		t.Fatalf("error tak terduga: %v", err)
	}
	p := repo.createParams
	if p.ChangeAmount != 0 || p.CashReceived == nil || *p.CashReceived != 25000 {
		t.Errorf("uang pas seharusnya cash_received=25000 dan kembalian 0, dapat %v / %d", p.CashReceived, p.ChangeAmount)
	}
}

func TestCreatePayment_CashReceivedTooLow(t *testing.T) {
	repo := &payFakeRepo{}
	svc := NewPaymentService(repo)

	_, err := svc.CreatePayment(context.Background(), 1, dto.CreatePaymentRequest{
		Type: "sale", RefID: 1, Method: "cash", Amount: 40000, CashReceived: payInt64Ptr(30000),
	})
	if payKind(err) != apperror.KindBadRequest {
		t.Fatalf("harap BadRequest, dapat %v", err)
	}
	if repo.createCalled {
		t.Error("repository tidak boleh dipanggil saat validasi gagal")
	}
}

func TestCreatePayment_NonCashRejectsCashReceived(t *testing.T) {
	repo := &payFakeRepo{}
	svc := NewPaymentService(repo)

	_, err := svc.CreatePayment(context.Background(), 1, dto.CreatePaymentRequest{
		Type: "sale", RefID: 1, Method: "qris", Amount: 1000, CashReceived: payInt64Ptr(1000),
	})
	if payKind(err) != apperror.KindBadRequest || repo.createCalled {
		t.Fatalf("harap BadRequest tanpa memanggil repository, dapat err=%v called=%v", err, repo.createCalled)
	}
}

func TestCreatePayment_NonCashHasNoCashFields(t *testing.T) {
	repo := &payFakeRepo{}
	svc := NewPaymentService(repo)

	if _, err := svc.CreatePayment(context.Background(), 1, payValidRequest()); err != nil {
		t.Fatalf("error tak terduga: %v", err)
	}
	if repo.createParams.CashReceived != nil || repo.createParams.ChangeAmount != 0 {
		t.Errorf("non-tunai tidak boleh punya cash_received/kembalian: %+v", repo.createParams)
	}
}

func TestCreatePayment_ErrorMapping(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want apperror.Kind
	}{
		{"bayar berlebih", &repository.OverpaymentError{Remaining: 100, Requested: 200}, apperror.KindConflict},
		{"sudah lunas", &repository.OverpaymentError{Remaining: 0, Requested: 1}, apperror.KindConflict},
		{"belum boleh dibayar", &repository.PayableNotPayableError{Type: model.PayableServiceOrder, Reason: "x"}, apperror.KindConflict},
		{"transaksi tidak ada", &repository.PayableMissingError{Type: model.PayableSale, ID: 9}, apperror.KindNotFound},
		{"error tak dikenal", errors.New("boom"), apperror.KindInternal},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc := NewPaymentService(&payFakeRepo{createErr: tc.err})
			_, err := svc.CreatePayment(context.Background(), 1, payValidRequest())
			if got := payKind(err); got != tc.want {
				t.Fatalf("kind = %v, harap %v (err=%v)", got, tc.want, err)
			}
		})
	}
}

func TestOverpaymentErrorMessage(t *testing.T) {
	if msg := (&repository.OverpaymentError{Remaining: 0, Requested: 5}).Error(); !strings.Contains(msg, "lunas") {
		t.Errorf("pesan lunas tidak sesuai: %q", msg)
	}
}

func TestVoidPayment(t *testing.T) {
	t.Run("alasan kosong atau spasi ditolak", func(t *testing.T) {
		repo := &payFakeRepo{}
		svc := NewPaymentService(repo)
		_, err := svc.VoidPayment(context.Background(), 1, 2, dto.VoidPaymentRequest{Reason: "   "})
		if payKind(err) != apperror.KindBadRequest || repo.voidCalled {
			t.Fatalf("harap BadRequest tanpa memanggil repository, dapat err=%v called=%v", err, repo.voidCalled)
		}
	})

	t.Run("alasan di-trim dan user diteruskan", func(t *testing.T) {
		repo := &payFakeRepo{}
		svc := NewPaymentService(repo)
		if _, err := svc.VoidPayment(context.Background(), 5, 9, dto.VoidPaymentRequest{Reason: "  salah input  "}); err != nil {
			t.Fatalf("error tak terduga: %v", err)
		}
		if repo.voidParams.ID != 5 || repo.voidParams.UserID != 9 || repo.voidParams.Reason != "salah input" {
			t.Errorf("param void tidak sesuai: %+v", repo.voidParams)
		}
	})

	t.Run("pemetaan error", func(t *testing.T) {
		cases := []struct {
			name string
			err  error
			want apperror.Kind
		}{
			{"sudah di-void", repository.ErrPaymentAlreadyVoided, apperror.KindConflict},
			{"payment tidak ada", gorm.ErrRecordNotFound, apperror.KindNotFound},
		}
		for _, tc := range cases {
			svc := NewPaymentService(&payFakeRepo{voidErr: tc.err})
			_, err := svc.VoidPayment(context.Background(), 1, 1, dto.VoidPaymentRequest{Reason: "x"})
			if got := payKind(err); got != tc.want {
				t.Errorf("%s: kind = %v, harap %v", tc.name, got, tc.want)
			}
		}
	})
}

func TestGetPayments_Validation(t *testing.T) {
	params := pagination.Params{Page: 1, Limit: 10}

	bad := []struct {
		name string
		q    dto.PaymentQuery
	}{
		{"tipe salah", dto.PaymentQuery{Type: "invoice"}},
		{"status salah", dto.PaymentQuery{Status: "paid"}},
		{"ref_id tanpa tipe", dto.PaymentQuery{RefID: 3}},
	}
	for _, tc := range bad {
		t.Run(tc.name, func(t *testing.T) {
			repo := &payFakeRepo{}
			_, _, err := NewPaymentService(repo).GetPayments(context.Background(), tc.q, params)
			if payKind(err) != apperror.KindBadRequest || repo.findCalled {
				t.Fatalf("harap BadRequest tanpa memanggil repository, dapat err=%v called=%v", err, repo.findCalled)
			}
		})
	}

	t.Run("filter valid diteruskan dengan limit dan offset", func(t *testing.T) {
		repo := &payFakeRepo{}
		_, _, err := NewPaymentService(repo).GetPayments(context.Background(),
			dto.PaymentQuery{Type: " SALE ", RefID: 4, Status: "Voided", Search: " PAY "},
			pagination.Params{Page: 3, Limit: 5})
		if err != nil {
			t.Fatalf("error tak terduga: %v", err)
		}
		f := repo.findFilter
		if f.PayableType != model.PayableSale || f.PayableID != 4 || f.Status != model.PaymentVoided || f.Search != "PAY" {
			t.Errorf("filter tidak sesuai: %+v", f)
		}
		if repo.findLimit != 5 || repo.findOffset != 10 {
			t.Errorf("limit/offset = %d/%d, harap 5/10", repo.findLimit, repo.findOffset)
		}
	})
}

func TestMapSaleError_HasPayments(t *testing.T) {
	if got := payKind(mapSaleError(repository.ErrSaleHasPayments)); got != apperror.KindConflict {
		t.Fatalf("kind = %v, harap Conflict", got)
	}
}
