package handler

import (
	"strconv"

	"github.com/elizi199id-cloud/andy-motor-backend/internal/apperror"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/dto"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/response"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/service"
	"github.com/gin-gonic/gin"
)

type StockHandler struct {
	service service.StockService
}

func NewStockHandler(service service.StockService) *StockHandler {
	return &StockHandler{service: service}
}

func (h *StockHandler) GetAll(c *gin.Context) {
	var sparepartID uint
	if v := c.Query("sparepart_id"); v != "" {
		id, err := strconv.ParseUint(v, 10, 32)
		if err != nil {
			response.BadRequest(c, "sparepart_id tidak valid")
			return
		}
		sparepartID = uint(id)
	}
	moveType := c.Query("type")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	rows, total, err := h.service.GetMovements(c.Request.Context(), sparepartID, moveType, page, limit)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.SuccessWithPagination(c, "Berhasil mengambil riwayat stok", rows, total, page, limit)
}

func (h *StockHandler) StockIn(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		response.Error(c, apperror.Unauthorized("Autentikasi diperlukan"))
		return
	}
	var req dto.StockInRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}
	mv, err := h.service.StockIn(c.Request.Context(), userID, req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "Stok berhasil ditambahkan", mv)
}

func (h *StockHandler) Adjust(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		response.Error(c, apperror.Unauthorized("Autentikasi diperlukan"))
		return
	}
	var req dto.StockAdjustRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}
	mv, err := h.service.Adjust(c.Request.Context(), userID, req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "Stok berhasil dikoreksi", mv)
}
