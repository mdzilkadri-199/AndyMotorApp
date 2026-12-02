package app

import (
	"github.com/elizi199id-cloud/andy-motor-backend/internal/auth"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/config"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/handler"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/repository"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/router"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func NewRouter(cfg *config.Config, db *gorm.DB) *gin.Engine {
	// Repository
	userRepo := repository.NewUserRepository(db)
	healthRepo := repository.NewHealthRepository(db)
	customerRepo := repository.NewCustomerRepository(db)
	vehicleRepo := repository.NewVehicleRepository(db)
	sparepartRepo := repository.NewSparepartRepository(db)
	serviceItemRepo := repository.NewServiceItemRepository(db)

	tokenManager := auth.NewTokenManager(cfg.JWT.Secret, cfg.JWT.ExpiresIn)

	// Service
	authService := service.NewAuthService(userRepo, tokenManager)
	healthService := service.NewHealthService(healthRepo)
	customerService := service.NewCustomerService(customerRepo)
	vehicleService := service.NewVehicleService(vehicleRepo, customerRepo)
	sparepartService := service.NewSparepartService(sparepartRepo)
	serviceItemService := service.NewServiceItemService(serviceItemRepo)

	// Handler
	authHandler := handler.NewAuthHandler(authService)
	healthHandler := handler.NewHealthHandler(healthService)
	customerHandler := handler.NewCustomerHandler(customerService)
	vehicleHandler := handler.NewVehicleHandler(vehicleService)
	sparepartHandler := handler.NewSparepartHandler(sparepartService)
	serviceItemHandler := handler.NewServiceItemHandler(serviceItemService)

	// Sale
	saleRepo := repository.NewSaleRepository(db)
	saleService := service.NewSaleService(saleRepo, customerRepo)
	saleHandler := handler.NewSaleHandler(saleService)

	// Stock
	stockRepo := repository.NewStockRepository(db)
	stockService := service.NewStockService(stockRepo)
	stockHandler := handler.NewStockHandler(stockService)

	// Service Order
	serviceOrderRepo := repository.NewServiceOrderRepository(db)
	serviceOrderService := service.NewServiceOrderService(serviceOrderRepo, customerRepo, vehicleRepo)
	serviceOrderHandler := handler.NewServiceOrderHandler(serviceOrderService)

	// Payment
	paymentRepo := repository.NewPaymentRepository(db)
	paymentService := service.NewPaymentService(paymentRepo)
	paymentHandler := handler.NewPaymentHandler(paymentService)

	// Report
	reportRepo := repository.NewReportRepository(db)
	reportService := service.NewReportService(reportRepo)
	reportHandler := handler.NewReportHandler(reportService)

	// User management
	userService := service.NewUserService(userRepo)
	userHandler := handler.NewUserHandler(userService)

	h := router.Handlers{
		Health:        healthHandler,
		Auth:          authHandler,
		Customer:      customerHandler,
		Vehicle:       vehicleHandler,
		Sparepart:     sparepartHandler,
		ServiceItem:   serviceItemHandler,
		Sale:          saleHandler,
		Stock:         stockHandler,
		ServiceOrder:  serviceOrderHandler,
		Payment:       paymentHandler,
		Report:        reportHandler,
		User:          userHandler,
		Authenticator: authService,
	}

	return router.New(*cfg, h)
}
