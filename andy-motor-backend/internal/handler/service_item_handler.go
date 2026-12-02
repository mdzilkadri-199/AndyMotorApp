package handler

import (
	"strconv"

	"github.com/elizi199id-cloud/andy-motor-backend/internal/dto"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/response"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/service"
	"github.com/gin-gonic/gin"
)

type ServiceItemHandler struct {
	service service.ServiceItemService
}

func NewServiceItemHandler(service service.ServiceItemService) *ServiceItemHandler {
	return &ServiceItemHandler{service: service}
}

func (h *ServiceItemHandler) Create(c *gin.Context) {
	var req dto.CreateServiceItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	item, err := h.service.CreateServiceItem(c.Request.Context(), req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "Jasa servis berhasil ditambahkan", item)
}

func (h *ServiceItemHandler) GetAll(c *gin.Context) {
	search := c.Query("search")
	category := c.Query("category")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	var active *bool
	if raw := c.Query("active"); raw != "" {
		parsed, err := strconv.ParseBool(raw)
		if err != nil {
			response.BadRequest(c, "Parameter active harus true atau false")
			return
		}
		active = &parsed
	}

	items, total, err := h.service.GetServiceItems(c.Request.Context(), search, category, active, page, limit)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.SuccessWithPagination(c, "Berhasil mengambil data jasa servis", items, total, page, limit)
}

func (h *ServiceItemHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "ID jasa servis tidak valid")
		return
	}

	item, err := h.service.GetServiceItemByID(c.Request.Context(), uint(id))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, "Berhasil mengambil detail jasa servis", item)
}

func (h *ServiceItemHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "ID jasa servis tidak valid")
		return
	}

	var req dto.UpdateServiceItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	item, err := h.service.UpdateServiceItem(c.Request.Context(), uint(id), req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, "Jasa servis berhasil diperbarui", item)
}

func (h *ServiceItemHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "ID jasa servis tidak valid")
		return
	}

	if err := h.service.DeleteServiceItem(c.Request.Context(), uint(id)); err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, "Jasa servis berhasil dihapus", nil)
}
