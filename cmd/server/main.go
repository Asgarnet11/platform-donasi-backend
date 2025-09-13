package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"platform-donasi/backend/internal/config"
	"platform-donasi/backend/internal/database"
	httpHandler "platform-donasi/backend/internal/handler/http"
	gorm_repo "platform-donasi/backend/internal/repository/gorm"
	"platform-donasi/backend/internal/usecase"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "platform-donasi/backend/docs"
)

// @title           Platform Donasi API
// @version         1.0
// @description     API Service untuk platform donasi global. Backend ini mengelola semua logika bisnis dari pengguna, donasi, hingga payout.
// @contact.name   API Support
// @contact.email  support@example.com
// @license.name  MIT
// @license.url   https://opensource.org/licenses/MIT

// @host      localhost:8080
// @BasePath  /v1

// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name Authorization
// @description Masukkan token JWT dengan format 'Bearer {token}'
func main() {
	// 1. Muat Konfigurasi
	cfg := config.Load()

	// 2. Koneksi Database
	db, err := database.NewPostgresConnection(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}

	// 3. Dependency Injection (Wiring)
	// Repositories
	userRepo := gorm_repo.NewGormUserRepository(db)
	transRepo := gorm_repo.NewGormTransactionRepository(db)
	walletRepo := gorm_repo.NewGormWalletRepository(db)
	payoutRepo := gorm_repo.NewGormPayoutRepository(db)

	// Usecases
	ledgerUsecase := usecase.NewLedgerUsecase(walletRepo, payoutRepo, db)
	userUsecase := usecase.NewUserUsecase(userRepo, ledgerUsecase)
	transUsecase := usecase.NewTransactionUsecase(userRepo, transRepo, ledgerUsecase)
	uploadUsecase := usecase.NewUploadUsecase()

	// Handlers
	userHandler := httpHandler.NewUserHandler(userUsecase)
	uploadHandler := httpHandler.NewUploadHandler(uploadUsecase)
	publicHandler := httpHandler.NewPublicHandler(userUsecase, transUsecase)
	webhookHandler := httpHandler.NewWebhookHandler(transUsecase)

	// Middleware
	authMiddleware := httpHandler.AuthMiddleware()
	xenditMiddleware := httpHandler.XenditWebhookMiddleware()

	// 4. Setup Router
	router := gin.Default()
	v1 := router.Group("/v1")
	{
		// Grup untuk otentikasi (publik)
		auth := v1.Group("/auth")
		{
			auth.POST("/register", userHandler.Register)
			auth.POST("/login", userHandler.Login)
		}

		// Grup untuk endpoint publik lainnya
		creators := v1.Group("/creators")
		{
			creators.GET("/:displayName", publicHandler.GetCreatorProfile)
			creators.POST("/:displayName/donate", publicHandler.CreateDonation)
		}

		// Grup untuk endpoint yang memerlukan otentikasi
		api := v1.Group("/api")
		api.Use(authMiddleware)
		{
			// Profile
			api.GET("/profile/me", userHandler.GetMyProfile)
			api.PUT("/profile/me", userHandler.UpdateMyProfile)

			// Uploads
			api.POST("/uploads/request-url", uploadHandler.RequestUploadURL)

			// Payouts
			api.POST("/payouts", userHandler.RequestPayout)
		}

		// Grup untuk webhook dari pihak ketiga
		webhooks := v1.Group("/webhooks")
		webhooks.Use(xenditMiddleware)
		{
			webhooks.POST("/xendit", webhookHandler.HandleXenditCallback)
		}
	}

	// Rute untuk Swagger UI
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// 5. Graceful Shutdown
	srv := &http.Server{
		Addr:    ":" + cfg.AppPort,
		Handler: router,
	}

	go func() {
		log.Printf("Server is running on port %s", cfg.AppPort)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %s\n", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	log.Println("Server exiting")
}
