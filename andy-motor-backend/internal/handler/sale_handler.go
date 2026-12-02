package handler

import (
	"strconv"

	"github.com/elizi199id-cloud/andy-motor-backend/internal/apperror"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/dto"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/middleware"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/response"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/service"
	"github.com/gin-gonic/gin"
)

type SaleHandler struct {
	service service.SaleService
}

func NewSaleHandler(service service.SaleService) *SaleHandler {
	return &SaleHandler{service: service}
}

// currentUserID mengambil ID user dari principal hasil middleware.Auth.
// ok=false berarti request tidak terautentikasi dengan benar.
func currentUserID(c *gin.Context) (uint, bool) {
	p, ok := middleware.CurrentUser(c)
	if !ok || p.UserID == 0 {
		return 0, false
	}
	return p.UserID, true
}

func (h *SaleHandler) Create(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		response.Error(c, apperror.Unauthorized("Autentikasi diperlukan"))
		return
	}

	var req dto.CreateSaleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}
	sale, err := h.service.CreateSale(c.Request.Context(), userID, req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "Penjualan berhasil dibuat", sale)
}

func (h *SaleHandler) GetAll(c *gin.Context) {
	search := c.Query("search")
	status := c.Query("status")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	sales, total, err := h.service.GetSales(c.Request.Context(), search, status, page, limit)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.SuccessWithPagination(c, "Berhasil mengambil data penjualan", sales, total, page, limit)
}

func (h *SaleHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "ID penjualan tidak valid")
		return
	}
	sale, err := h.service.GetSaleByID(c.Request.Context(), uint(id))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, "Berhasil mengambil detail penjualan", sale)
}

func (h *SaleHandler) Cancel(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		response.Error(c, apperror.Unauthorized("Autentikasi diperlukan"))
		return
	}

	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "ID penjualan tidak valid")
		return
	}
	sale, err := h.service.CancelSale(c.Request.Context(), uint(id), userID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, "Penjualan berhasil dibatalkan", sale)
}
