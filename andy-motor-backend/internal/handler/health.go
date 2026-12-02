package handler

import (
	"context"
	"net/http"

	"github.com/elizi199id-cloud/andy-motor-backend/internal/dto"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/service"

	"github.com/gin-gonic/gin"
)

// HealthChecker dipenuhi oleh service.HealthService.
type HealthChecker interface {
	Check(ctx context.Context) service.HealthReport
}

type HealthHandler struct {
	svc HealthChecker
}

func NewHealthHandler(svc HealthChecker) *HealthHandler {
	return &HealthHandler{svc: svc}
}

// Check mempertahankan kontrak health check dari B1 dan B3 (tanpa envelope):
// monitoring dan load balancer membutuhkan bentuk yang sederhana dan stabil.
func (h *HealthHandler) Check(c *gin.Context) {
	report := h.svc.Check(c.Request.Context())

	if !report.DatabaseUp {
		c.JSON(http.StatusServiceUnavailable, dto.HealthResponse{Status: "error", Database: "unavailable"})
		return
	}
	c.JSON(http.StatusOK, dto.HealthResponse{Status: "ok", Database: "connected"})
}
