package handler

import (
	"strconv"

	"github.com/elizi199id-cloud/andy-motor-backend/internal/apperror"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/response"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/service"

	"github.com/gin-gonic/gin"
)

type ReportHandler struct {
	svc *service.ReportService
}

func NewReportHandler(svc *service.ReportService) *ReportHandler {
	return &ReportHandler{svc: svc}
}

func (h *ReportHandler) Dashboard(c *gin.Context) {
	data, err := h.svc.Dashboard(c.Request.Context())
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, "Ringkasan dashboard berhasil diambil", data)
}

func (h *ReportHandler) Sales(c *gin.Context) {
	data, err := h.svc.SalesReport(c.Request.Context(), c.Query("from"), c.Query("to"))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, "Laporan penjualan berhasil diambil", data)
}

func (h *ReportHandler) ServiceOrders(c *gin.Context) {
	data, err := h.svc.ServiceOrderReport(c.Request.Context(), c.Query("from"), c.Query("to"))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, "Laporan servis berhasil diambil", data)
}

func (h *ReportHandler) Payments(c *gin.Context) {
	data, err := h.svc.PaymentReport(c.Request.Context(), c.Query("from"), c.Query("to"), c.Query("method"))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, "Laporan pembayaran berhasil diambil", data)
}

func (h *ReportHandler) Stock(c *gin.Context) {
	lowOnly := false
	if v := c.Query("low_only"); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			response.Error(c, apperror.BadRequest("low_only harus true atau false"))
			return
		}
		lowOnly = b
	}
	data, err := h.svc.StockReport(c.Request.Context(), lowOnly)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, "Laporan stok berhasil diambil", data)
}
