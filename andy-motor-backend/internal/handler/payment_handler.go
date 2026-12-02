package handler

import (
	"strconv"

	"github.com/elizi199id-cloud/andy-motor-backend/internal/apperror"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/dto"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/pagination"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/response"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/service"
	"github.com/gin-gonic/gin"
)

type PaymentHandler struct {
	service service.PaymentService
}

func NewPaymentHandler(service service.PaymentService) *PaymentHandler {
	return &PaymentHandler{service: service}
}

func (h *PaymentHandler) Create(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		response.Error(c, apperror.Unauthorized("Autentikasi diperlukan"))
		return
	}
	var req dto.CreatePaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}
	payment, err := h.service.CreatePayment(c.Request.Context(), userID, req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "Pembayaran berhasil dicatat", payment)
}

func (h *PaymentHandler) GetAll(c *gin.Context) {
	params, err := pagination.FromContext(c)
	if err != nil {
		response.Error(c, err)
		return
	}
	refID, ok := optionalUintQuery(c, "ref_id")
	if !ok {
		return
	}
	payments, total, err := h.service.GetPayments(c.Request.Context(), dto.PaymentQuery{
		Type:   c.Query("type"),
		RefID:  refID,
		Status: c.Query("status"),
		Search: c.Query("search"),
	}, params)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Paginated(c, "Berhasil mengambil data pembayaran", payments, pagination.NewMeta(params, total))
}

func (h *PaymentHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "ID pembayaran tidak valid")
		return
	}
	payment, err := h.service.GetPaymentByID(c.Request.Context(), uint(id))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, "Berhasil mengambil detail pembayaran", payment)
}

func (h *PaymentHandler) Void(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		response.Error(c, apperror.Unauthorized("Autentikasi diperlukan"))
		return
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "ID pembayaran tidak valid")
		return
	}
	var req dto.VoidPaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}
	payment, err := h.service.VoidPayment(c.Request.Context(), uint(id), userID, req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, "Pembayaran berhasil di-void", payment)
}
