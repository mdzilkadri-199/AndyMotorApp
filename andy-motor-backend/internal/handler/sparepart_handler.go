package handler

import (
	"strconv"

	"github.com/elizi199id-cloud/andy-motor-backend/internal/dto"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/response"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/service"
	"github.com/gin-gonic/gin"
)

type SparepartHandler struct {
	service service.SparepartService
}

func NewSparepartHandler(service service.SparepartService) *SparepartHandler {
	return &SparepartHandler{service: service}
}

func (h *SparepartHandler) Create(c *gin.Context) {
	var req dto.CreateSparepartRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	sparepart, err := h.service.CreateSparepart(c.Request.Context(), req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "Sparepart berhasil ditambahkan", sparepart)
}

func (h *SparepartHandler) GetAll(c *gin.Context) {
	search := c.Query("search")
	category := c.Query("category")
	lowStock, _ := strconv.ParseBool(c.Query("low_stock"))
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	spareparts, total, err := h.service.GetSpareparts(c.Request.Context(), search, category, lowStock, page, limit)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.SuccessWithPagination(c, "Berhasil mengambil data sparepart", spareparts, total, page, limit)
}

func (h *SparepartHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "ID sparepart tidak valid")
		return
	}

	sparepart, err := h.service.GetSparepartByID(c.Request.Context(), uint(id))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, "Berhasil mengambil detail sparepart", sparepart)
}

func (h *SparepartHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "ID sparepart tidak valid")
		return
	}

	var req dto.UpdateSparepartRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	sparepart, err := h.service.UpdateSparepart(c.Request.Context(), uint(id), req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, "Sparepart berhasil diperbarui", sparepart)
}

func (h *SparepartHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "ID sparepart tidak valid")
		return
	}

	if err := h.service.DeleteSparepart(c.Request.Context(), uint(id)); err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, "Sparepart berhasil dihapus", nil)
}
