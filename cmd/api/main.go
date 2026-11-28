// @title           RoomOS API
// @version         1.0
// @description     API quản lý nhà trọ RoomOS
// @host            localhost:8080
// @BasePath        /
// @securityDefinitions.apikey BearerAuth
// @in              header
// @name            Authorization
// @description     Nhập "Bearer {access_token}"

package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"go.uber.org/zap"

	"github.com/roomos/api/config"
	_ "github.com/roomos/api/docs"
	"github.com/roomos/api/internal/auth"
	"github.com/roomos/api/internal/billing_period"
	"github.com/roomos/api/internal/contract"
	"github.com/roomos/api/internal/invoice"
	"github.com/roomos/api/internal/meter_reading"
	"github.com/roomos/api/internal/payment"
	"github.com/roomos/api/internal/person"
	"github.com/roomos/api/internal/property"
	"github.com/roomos/api/internal/room"
	"github.com/roomos/api/internal/service_item"
	"github.com/roomos/api/pkg/middleware"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	logger, err := zap.NewProduction()
	if err != nil {
		log.Fatalf("zap: %v", err)
	}
	defer logger.Sync() //nolint:errcheck

	pool, err := pgxpool.New(context.Background(), cfg.PostgresDSN)
	if err != nil {
		logger.Fatal("db connect", zap.Error(err))
	}
	defer pool.Close()

	if err := pool.Ping(context.Background()); err != nil {
		logger.Fatal("db ping", zap.Error(err))
	}
	logger.Info("database connected")

	router := setupRouter(cfg, pool, logger)

	srv := &http.Server{
		Addr:    fmt.Sprintf(":%s", cfg.Port),
		Handler: router,
	}

	go func() {
		logger.Info("server starting", zap.String("port", cfg.Port))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("listen", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Fatal("server forced to shutdown", zap.Error(err))
	}
	logger.Info("server exited")
}

func setupRouter(cfg *config.Config, pool *pgxpool.Pool, logger *zap.Logger) *gin.Engine {
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(middleware.Logger(logger))

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// public group — no auth required
	public := router.Group("/api/public")

	// authenticated API group
	api := router.Group("/api")
	api.Use(middleware.Auth(cfg.JWTSecret))

	// Auth (no auth middleware for login/register/refresh/logout)
	authH := auth.NewHandler(auth.NewService(auth.NewRepository(pool), cfg))
	authH.RegisterRoutes(router.Group("/api"))

	// Property
	propRepo := property.NewRepository(pool)
	propH := property.NewHandler(property.NewService(propRepo))
	propH.RegisterRoutes(api)

	// Room
	roomRepo := room.NewRepository(pool)
	roomH := room.NewHandler(room.NewService(roomRepo))
	roomH.RegisterRoutes(api)

	// Person
	personRepo := person.NewRepository(pool)
	personH := person.NewHandler(person.NewService(personRepo))
	personH.RegisterRoutes(api)

	// ServiceItem
	siRepo := service_item.NewRepository(pool)
	siH := service_item.NewHandler(service_item.NewService(siRepo))
	siH.RegisterRoutes(api)

	// Invoice (ưu tiên khởi tạo trước BillingPeriod vì BulkGenerate cần invoiceRepo)
	invoiceRepo := invoice.NewRepository(pool)
	invoiceH := invoice.NewHandler(invoice.NewService(invoiceRepo))
	invoiceH.RegisterRoutes(api)

	// BillingPeriod
	bpRepo := billing_period.NewRepository(pool)
	bpH := billing_period.NewHandler(billing_period.NewService(bpRepo, invoiceRepo))
	bpH.RegisterRoutes(api)

	// MeterReading
	mrRepo := meter_reading.NewRepository(pool)
	mrH := meter_reading.NewHandler(meter_reading.NewService(mrRepo))
	mrH.RegisterRoutes(api)

	// Contract
	contractRepo := contract.NewRepository(pool)
	contractH := contract.NewHandler(contract.NewService(contractRepo))
	contractH.RegisterRoutes(api)

	// Payment (cần publicRg cho GET /api/public/invoices/:token)
	paymentRepo := payment.NewRepository(pool)
	paymentH := payment.NewHandler(payment.NewService(paymentRepo))
	paymentH.RegisterRoutes(api, public)

	return router
}
