package handler

import (
	"strconv"

	"github.com/elizi199id-cloud/andy-motor-backend/internal/apperror"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/dto"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/middleware"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/model"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/response"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/service"
	"github.com/gin-gonic/gin"
)

type ServiceOrderHandler struct {
	service service.ServiceOrderService
}

func NewServiceOrderHandler(service service.ServiceOrderService) *ServiceOrderHandler {
	return &ServiceOrderHandler{service: service}
}

// optionalUintQuery: query kosong = 0 (tanpa filter); nilai rusak langsung dijawab 400.
func optionalUintQuery(c *gin.Context, key string) (uint, bool) {
	v := c.Query(key)
	if v == "" {
		return 0, true
	}
	id, err := strconv.ParseUint(v, 10, 32)
	if err != nil {
		response.BadRequest(c, key+" tidak valid")
		return 0, false
	}
	return uint(id), true
}

func (h *ServiceOrderHandler) Create(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		response.Error(c, apperror.Unauthorized("Autentikasi diperlukan"))
		return
	}
	var req dto.CreateServiceOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}
	order, err := h.service.CreateServiceOrder(c.Request.Context(), userID, req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "Order servis berhasil dibuat", order)
}

func (h *ServiceOrderHandler) GetAll(c *gin.Context) {
	customerID, ok := optionalUintQuery(c, "customer_id")
	if !ok {
		return
	}
	vehicleID, ok := optionalUintQuery(c, "vehicle_id")
	if !ok {
		return
	}
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	orders, total, err := h.service.GetServiceOrders(c.Request.Context(),
		c.Query("search"), c.Query("status"), customerID, vehicleID, page, limit)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.SuccessWithPagination(c, "Berhasil mengambil data order servis", orders, total, page, limit)
}

func (h *ServiceOrderHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "ID order servis tidak valid")
		return
	}
	order, err := h.service.GetServiceOrderByID(c.Request.Context(), uint(id))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, "Berhasil mengambil detail order servis", order)
}

func (h *ServiceOrderHandler) ReplaceItems(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "ID order servis tidak valid")
		return
	}
	var req dto.ReplaceServiceOrderItemsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}
	order, err := h.service.ReplaceServiceOrderItems(c.Request.Context(), uint(id), req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, "Item order servis berhasil diperbarui", order)
}

func (h *ServiceOrderHandler) UpdateStatus(c *gin.Context) {
	principal, ok := middleware.CurrentUser(c)
	if !ok || principal.UserID == 0 {
		response.Error(c, apperror.Unauthorized("Autentikasi diperlukan"))
		return
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "ID order servis tidak valid")
		return
	}
	var req dto.UpdateServiceOrderStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}
	// Pembatalan hanya admin, sama seperti pembatalan penjualan.
	if model.ServiceOrderStatus(req.Status) == model.ServiceOrderCancelled && principal.Role != model.RoleAdmin {
		response.Error(c, apperror.Forbidden("Hanya admin yang dapat membatalkan order servis"))
		return
	}
	order, err := h.service.UpdateServiceOrderStatus(c.Request.Context(), uint(id), principal.UserID, req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, "Status order servis berhasil diperbarui", order)
}
