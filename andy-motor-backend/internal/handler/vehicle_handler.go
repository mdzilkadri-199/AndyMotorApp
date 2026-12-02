package handler

import (
	"strconv"

	"github.com/elizi199id-cloud/andy-motor-backend/internal/dto"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/response"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/service"
	"github.com/gin-gonic/gin"
)

type VehicleHandler struct {
	service service.VehicleService
}

func NewVehicleHandler(service service.VehicleService) *VehicleHandler {
	return &VehicleHandler{service: service}
}

func (h *VehicleHandler) Create(c *gin.Context) {
	var req dto.CreateVehicleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	vehicle, err := h.service.CreateVehicle(c.Request.Context(), req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, "Kendaraan berhasil ditambahkan", vehicle)
}

func (h *VehicleHandler) GetAll(c *gin.Context) {
	search := c.Query("search")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	customerID, _ := strconv.ParseUint(c.Query("customer_id"), 10, 32)

	vehicles, total, err := h.service.GetVehicles(c.Request.Context(), search, uint(customerID), page, limit)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.SuccessWithPagination(c, "Berhasil mengambil data kendaraan", vehicles, total, page, limit)
}

func (h *VehicleHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "ID kendaraan tidak valid")
		return
	}

	vehicle, err := h.service.GetVehicleByID(c.Request.Context(), uint(id))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, "Berhasil mengambil detail kendaraan", vehicle)
}

func (h *VehicleHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "ID kendaraan tidak valid")
		return
	}

	var req dto.UpdateVehicleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	vehicle, err := h.service.UpdateVehicle(c.Request.Context(), uint(id), req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, "Kendaraan berhasil diperbarui", vehicle)
}

func (h *VehicleHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "ID kendaraan tidak valid")
		return
	}

	if err := h.service.DeleteVehicle(c.Request.Context(), uint(id)); err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, "Kendaraan berhasil dihapus", nil)
}
