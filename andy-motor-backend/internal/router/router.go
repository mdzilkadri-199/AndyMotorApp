package router

import (
	"github.com/elizi199id-cloud/andy-motor-backend/internal/apperror"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/config"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/handler"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/middleware"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/model"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/response"

	"github.com/gin-gonic/gin"
)

// Handlers mengumpulkan semua handler yang didaftarkan di router.
// Setiap modul baru menambahkan satu field di sini.
type Handlers struct {
	Health        *handler.HealthHandler
	Auth          *handler.AuthHandler
	Customer      *handler.CustomerHandler
	Vehicle       *handler.VehicleHandler
	Sparepart     *handler.SparepartHandler
	ServiceItem   *handler.ServiceItemHandler
	Sale          *handler.SaleHandler
	Stock         *handler.StockHandler
	ServiceOrder  *handler.ServiceOrderHandler
	Payment       *handler.PaymentHandler
	Report        *handler.ReportHandler
	User          *handler.UserHandler
	Authenticator middleware.Authenticator
}

// New membangun Gin engine: middleware global, 404 standar, dan route di /api/v1.
func New(cfg config.Config, h Handlers) *gin.Engine {
	if cfg.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	// Tidak ada reverse proxy di depan server pada tahap ini.
	_ = r.SetTrustedProxies(nil)

	r.Use(
		middleware.RequestID(),
		middleware.Logger(),
		middleware.Recovery(),
		middleware.CORS(cfg.CORS.Origins),
	)

	r.NoRoute(func(c *gin.Context) {
		response.Error(c, apperror.NotFound("Endpoint tidak ditemukan"))
	})

	api := r.Group("/api/v1")
	api.GET("/health", h.Health.Check)

	if h.Auth != nil {
		authGroup := api.Group("/auth")
		authGroup.POST("/login", h.Auth.Login)
		authGroup.GET("/me", middleware.Auth(h.Authenticator), h.Auth.Me)
	}

	// Semua route di bawah ini wajib login.
	if h.Authenticator != nil {
		protected := api.Group("", middleware.Auth(h.Authenticator))

		if h.Customer != nil {
			g := protected.Group("/customers")
			g.POST("", h.Customer.Create)
			g.GET("", h.Customer.GetAll)
			g.GET("/:id", h.Customer.GetByID)
			g.PUT("/:id", h.Customer.Update)
			g.DELETE("/:id", h.Customer.Delete)
		}

		if h.Vehicle != nil {
			g := protected.Group("/vehicles")
			g.POST("", h.Vehicle.Create)
			g.GET("", h.Vehicle.GetAll)
			g.GET("/:id", h.Vehicle.GetByID)
			g.PUT("/:id", h.Vehicle.Update)
			g.DELETE("/:id", h.Vehicle.Delete)
		}

		if h.Sparepart != nil {
			g := protected.Group("/spareparts")
			g.POST("", h.Sparepart.Create)
			g.GET("", h.Sparepart.GetAll)
			g.GET("/:id", h.Sparepart.GetByID)
			g.PUT("/:id", h.Sparepart.Update)
			g.DELETE("/:id", h.Sparepart.Delete)
		}

		if h.ServiceItem != nil {
			g := protected.Group("/service-items")
			g.POST("", h.ServiceItem.Create)
			g.GET("", h.ServiceItem.GetAll)
			g.GET("/:id", h.ServiceItem.GetByID)
			g.PUT("/:id", h.ServiceItem.Update)
			g.DELETE("/:id", h.ServiceItem.Delete)
		}

		if h.Sale != nil {
			g := protected.Group("/sales")
			g.POST("", h.Sale.Create)
			g.GET("", h.Sale.GetAll)
			g.GET("/:id", h.Sale.GetByID)
			g.POST("/:id/cancel", middleware.RequireRole(model.RoleAdmin), h.Sale.Cancel)
		}

		if h.Stock != nil {
			g := protected.Group("/stock-movements", middleware.RequireRole(model.RoleAdmin))
			g.GET("", h.Stock.GetAll)
			g.POST("/in", h.Stock.StockIn)
			g.POST("/adjust", h.Stock.Adjust)
		}

		if h.ServiceOrder != nil {
			g := protected.Group("/service-orders")
			g.POST("", middleware.RequireRole(model.RoleAdmin, model.RoleKasir), h.ServiceOrder.Create)
			g.GET("", h.ServiceOrder.GetAll)
			g.GET("/:id", h.ServiceOrder.GetByID)
			g.PUT("/:id/items", middleware.RequireRole(model.RoleAdmin, model.RoleKasir), h.ServiceOrder.ReplaceItems)
			g.PATCH("/:id/status", h.ServiceOrder.UpdateStatus)
		}

		if h.Payment != nil {
			g := protected.Group("/payments", middleware.RequireRole(model.RoleAdmin, model.RoleKasir))
			g.POST("", h.Payment.Create)
			g.GET("", h.Payment.GetAll)
			g.GET("/:id", h.Payment.GetByID)
			g.POST("/:id/void", middleware.RequireRole(model.RoleAdmin), h.Payment.Void)
		}

		if h.Report != nil {
			// Dashboard: admin dan kasir. Laporan: hanya admin.
			protected.GET("/dashboard/summary",
				middleware.RequireRole(model.RoleAdmin, model.RoleKasir), h.Report.Dashboard)

			g := protected.Group("/reports", middleware.RequireRole(model.RoleAdmin))
			g.GET("/sales", h.Report.Sales)
			g.GET("/service-orders", h.Report.ServiceOrders)
			g.GET("/payments", h.Report.Payments)
			g.GET("/stock", h.Report.Stock)
		}

		if h.User != nil {
			// Semua role yang sudah login boleh mengganti password sendiri.
			protected.POST("/auth/change-password", h.User.ChangePassword)

			g := protected.Group("/users", middleware.RequireRole(model.RoleAdmin))
			g.POST("", h.User.Create)
			g.GET("", h.User.GetAll)
			g.GET("/:id", h.User.GetByID)
			g.PUT("/:id", h.User.Update)
			g.PATCH("/:id/status", h.User.SetStatus)
			g.PATCH("/:id/password", h.User.ResetPassword)
		}
	}

	return r
}
