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
	"github.com/elizi199id-cloud/andy-motor-backend/internal/pagination"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/repository"
	"gorm.io/gorm"
)

type PaymentService interface {
	CreatePayment(ctx context.Context, userID uint, req dto.CreatePaymentRequest) (*model.Payment, error)
	GetPayments(ctx context.Context, q dto.PaymentQuery, params pagination.Params) ([]model.Payment, int64, error)
	GetPaymentByID(ctx context.Context, id uint) (*model.Payment, error)
	VoidPayment(ctx context.Context, id, userID uint, req dto.VoidPaymentRequest) (*model.Payment, error)
}

type paymentService struct {
	repo repository.PaymentRepository
}

func NewPaymentService(repo repository.PaymentRepository) PaymentService {
	return &paymentService{repo: repo}
}

func (s *paymentService) CreatePayment(ctx context.Context, userID uint, req dto.CreatePaymentRequest) (*model.Payment, error) {
	payableType := model.PayableType(req.Type)
	if !payableType.Valid() {
		return nil, apperror.BadRequest("Tipe harus sale atau service_order")
	}
	method := model.PaymentMethod(req.Method)
	if !method.Valid() {
		return nil, apperror.BadRequest("Metode harus cash, transfer, qris, atau debit")
	}
	if req.Amount <= 0 {
		return nil, apperror.BadRequest("Jumlah pembayaran harus lebih dari 0")
	}

	var cashReceived *int64
	var change int64
	if method == model.PaymentMethodCash {
		received := req.Amount // tanpa cash_received dianggap uang pas
		if req.CashReceived != nil {
			received = *req.CashReceived
		}
		if received < req.Amount {
			return nil, apperror.BadRequest("Uang yang diterima kurang dari jumlah pembayaran")
		}
		cashReceived = &received
		change = received - req.Amount
	} else if req.CashReceived != nil {
		return nil, apperror.BadRequest("cash_received hanya berlaku untuk pembayaran tunai")
	}

	payment, err := s.repo.Create(ctx, repository.CreatePaymentParams{
		PaymentNo:    newPaymentNo(time.Now()),
		PayableType:  payableType,
		PayableID:    req.RefID,
		Method:       method,
		Amount:       req.Amount,
		CashReceived: cashReceived,
		ChangeAmount: change,
		Note:         strings.TrimSpace(req.Note),
		ReceivedBy:   userID,
	})
	if err != nil {
		return nil, mapPaymentError(err)
	}
	return payment, nil
}

func (s *paymentService) GetPayments(ctx context.Context, q dto.PaymentQuery, params pagination.Params) ([]model.Payment, int64, error) {
	f := repository.PaymentFilter{
		PayableType: model.PayableType(strings.ToLower(strings.TrimSpace(q.Type))),
		PayableID:   q.RefID,
		Status:      model.PaymentStatus(strings.ToLower(strings.TrimSpace(q.Status))),
		Search:      strings.TrimSpace(q.Search),
	}
	if f.PayableType != "" && !f.PayableType.Valid() {
		return nil, 0, apperror.BadRequest("Tipe harus sale atau service_order")
	}
	if f.Status != "" && !f.Status.Valid() {
		return nil, 0, apperror.BadRequest("Status harus active atau voided")
	}
	if f.PayableID != 0 && f.PayableType == "" {
		return nil, 0, apperror.BadRequest("ref_id harus disertai type")
	}

	payments, total, err := s.repo.FindAll(ctx, f, params.Limit, params.Offset())
	if err != nil {
		return nil, 0, apperror.Internal(err)
	}
	return payments, total, nil
}

func (s *paymentService) GetPaymentByID(ctx context.Context, id uint) (*model.Payment, error) {
	payment, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, mapPaymentError(err)
	}
	return payment, nil
}

func (s *paymentService) VoidPayment(ctx context.Context, id, userID uint, req dto.VoidPaymentRequest) (*model.Payment, error) {
	reason := strings.TrimSpace(req.Reason)
	if reason == "" {
		return nil, apperror.BadRequest("Alasan void wajib diisi")
	}
	payment, err := s.repo.Void(ctx, repository.VoidPaymentParams{ID: id, Reason: reason, UserID: userID})
	if err != nil {
		return nil, mapPaymentError(err)
	}
	return payment, nil
}

func mapPaymentError(err error) error {
	var appErr *apperror.Error
	if errors.As(err, &appErr) {
		return err
	}

	var missing *repository.PayableMissingError
	var notPayable *repository.PayableNotPayableError
	var over *repository.OverpaymentError

	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return apperror.NotFound("Pembayaran tidak ditemukan")
	case errors.As(err, &missing):
		return apperror.NotFound(missing.Error())
	case errors.As(err, &notPayable):
		return apperror.Conflict(notPayable.Error())
	case errors.As(err, &over):
		return apperror.Conflict(over.Error())
	case errors.Is(err, repository.ErrPaymentAlreadyVoided):
		return apperror.Conflict("Pembayaran sudah di-void")
	case apperror.IsUniqueViolation(err):
		return apperror.Conflict("Nomor pembayaran bentrok, silakan coba lagi")
	}
	return apperror.Internal(err)
}

func newPaymentNo(t time.Time) string {
	return fmt.Sprintf("PAY-%s-%04d", t.Format("20060102-150405"), rand.Intn(10000))
}
