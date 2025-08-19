package main

import (
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/nama-anda/aset-lacak-pro-api/internal/config"
	"github.com/nama-anda/aset-lacak-pro-api/internal/handler"
	"github.com/nama-anda/aset-lacak-pro-api/internal/middleware"
	"github.com/nama-anda/aset-lacak-pro-api/internal/repository"
	"github.com/nama-anda/aset-lacak-pro-api/internal/service"
)

func main() {
	// Memuat konfigurasi dan koneksi DB
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("could not load config: %v", err)
	}
	log.Println("🎉 Successfully connected to the database!")

	// Inisialisasi semua layer repository
	userRepo := repository.NewUserRepository(cfg.DB)
	workflowRepo := repository.NewWorkflowRepository(cfg.DB)
	approvalRepo := repository.NewApprovalRepository(cfg.DB)
	requestRepo := repository.NewRequestRepository(cfg.DB)

	// Inisialisasi semua layer service
	authSvc := service.NewAuthService(userRepo, cfg.JWTSecret)
	requestSvc := service.NewRequestService(requestRepo, approvalRepo, workflowRepo)

	// Inisialisasi semua layer handler
	authHandler := handler.NewAuthHandler(authSvc)
	requestHandler := handler.NewRequestHandler(requestSvc)

	// Inisialisasi Gin router
	router := gin.Default()

	// Endpoint percobaan
	router.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "pong"})
	})

	// Kelompokkan semua API routes di bawah /api
	api := router.Group("/api")
	{
		// Rute PUBLIK - tidak perlu login
		api.POST("/register", authHandler.Register)
		api.POST("/login", authHandler.Login)

		// Grup baru untuk rute TERPROTEKSI
		protected := api.Group("/")
		protected.Use(middleware.AuthMiddleware(cfg.JWTSecret))
		{
			// Semua route di dalam blok ini sekarang diproteksi
			protected.POST("/requests", requestHandler.CreateRequest)
			protected.GET("/requests", requestHandler.GetAllRequests)
			protected.GET("/requests/:id", requestHandler.GetRequestByID)
			protected.POST("/requests/:id/approve", requestHandler.ApproveRequest)
			protected.POST("/requests/:id/reject", requestHandler.RejectRequest)
		}
	}

	// Menjalankan server
	port := os.Getenv("API_PORT")
	if port == "" {
		port = "8080" // Port default jika tidak ada di .env
	}

	log.Printf("🚀 Server starting on port %s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("failed to run server: %v", err)
	}
}
