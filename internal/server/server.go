package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"my-bill-book-backend/internal/common/middleware"
	"my-bill-book-backend/internal/common/response"
	"my-bill-book-backend/internal/config"
	"my-bill-book-backend/internal/handler"
	"my-bill-book-backend/internal/service"
	"my-bill-book-backend/internal/storage"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Server struct {
	httpServer *http.Server
	config     config.Config
}

func New(cfg config.Config, db *gorm.DB) *Server {
	router := gin.New()
	registerMiddleware(router)
	registerRoutes(router, cfg, db)
	router.StaticFS(cfg.Upload.PublicURLPrefix, http.Dir(cfg.Upload.RootDirectory))

	httpServer := &http.Server{
		Addr:              fmt.Sprintf(":%s", cfg.App.Port),
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       time.Duration(cfg.App.ReadTimeoutSeconds) * time.Second,
		WriteTimeout:      time.Duration(cfg.App.WriteTimeoutSeconds) * time.Second,
	}

	return &Server{
		httpServer: httpServer,
		config:     cfg,
	}
}

func (s *Server) Run() error {
	serverErrors := make(chan error, 1)
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		serverErrors <- s.httpServer.ListenAndServe()
	}()

	select {
	case err := <-serverErrors:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-quit:
	}

	return s.Shutdown()
}

func (s *Server) Shutdown() error {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		time.Duration(s.config.App.ShutdownTimeoutSeconds)*time.Second,
	)
	defer cancel()

	return s.httpServer.Shutdown(ctx)
}

func registerRoutes(router *gin.Engine, cfg config.Config, db *gorm.DB) {
	storageService := storage.NewLocalStorageService(cfg.Upload)
	healthService := service.NewHealthService(db, cfg.App)
	healthHandler := handler.NewHealthHandler(healthService)
	authService := service.NewAuthService(db, cfg.JWT, storageService)
	authHandler := handler.NewAuthHandler(authService)
	menuService := service.NewMenuService(db, storageService)
	menuHandler := handler.NewMenuHandler(menuService)
	orderService := service.NewOrderService(db)
	orderHandler := handler.NewOrderHandler(orderService)
	dashboardService := service.NewDashboardService(db)
	dashboardHandler := handler.NewDashboardHandler(dashboardService)

	apiV1 := router.Group("/api/v1")
	{
		apiV1.GET("/health", healthHandler.GetHealth)

		authGroup := apiV1.Group("/auth")
		{
			authGroup.POST("/signup", authHandler.Signup)
			authGroup.POST("/login", authHandler.Login)
			authGroup.POST("/logout", middleware.AuthMiddleware(authService), authHandler.Logout)
		}

		businessGroup := apiV1.Group("/business")
		businessGroup.Use(middleware.AuthMiddleware(authService))
		{
			businessGroup.POST("/image", authHandler.UploadBusinessImage)
		}

		menuGroup := apiV1.Group("/menu-items")
		menuGroup.Use(middleware.AuthMiddleware(authService))
		{
			menuGroup.GET("", menuHandler.GetMenuItems)
			menuGroup.POST("", menuHandler.CreateMenuItem)
			menuGroup.GET("/:id", menuHandler.GetMenuItem)
			menuGroup.PATCH("/:id", menuHandler.UpdateMenuItem)
			menuGroup.DELETE("/:id", menuHandler.DeleteMenuItem)
			menuGroup.POST("/:id/images", menuHandler.UploadProductImages)
			menuGroup.GET("/:id/images", menuHandler.GetProductImages)
			menuGroup.PATCH("/:id/images/reorder", menuHandler.ReorderProductImages)
			menuGroup.DELETE("/:id/images/:image_id", menuHandler.DeleteProductImage)
		}

		orderGroup := apiV1.Group("/orders")
		orderGroup.Use(middleware.AuthMiddleware(authService))
		{
			orderGroup.GET("", orderHandler.GetOrders)
			orderGroup.POST("", orderHandler.CreateOrder)
			orderGroup.GET("/:id", orderHandler.GetOrder)
			orderGroup.PATCH("/:id", orderHandler.UpdateOrder)
			orderGroup.POST("/:id/bill", orderHandler.BillOrder)
		}

		dashboardGroup := apiV1.Group("/dashboard")
		dashboardGroup.Use(middleware.AuthMiddleware(authService))
		{
			dashboardGroup.GET("/analytics", dashboardHandler.GetAnalytics)
		}
	}

	router.NoRoute(func(c *gin.Context) {
		response.Error(c, http.StatusNotFound, "Route not found")
	})
}
