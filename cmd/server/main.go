package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"platform-donasi/backend/internal/config"
	"platform-donasi/backend/internal/database"
	httpHandler "platform-donasi/backend/internal/handler/http"
	"platform-donasi/backend/internal/payment"
	"platform-donasi/backend/internal/repository"
	gorm_repo "platform-donasi/backend/internal/repository/gorm"
	"platform-donasi/backend/internal/usecase"
	"syscall"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "platform-donasi/backend/docs" // Import generated docs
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
	// 1. Muat Konfigurasi dari .env
	cfg := config.Load()

	// 2. Koneksi ke Database PostgreSQL
	db, err := database.NewPostgresConnection(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}

	// 3. Dependency Injection (Menghubungkan semua komponen)
	// Repositories (Lapisan Akses Data)
	userRepo := gorm_repo.NewGormUserRepository(db)
	transRepo := gorm_repo.NewGormTransactionRepository(db)
	walletRepo := gorm_repo.NewGormWalletRepository(db)
	payoutRepo := gorm_repo.NewGormPayoutRepository(db)

	// Payment Gateways (Implementasi конкрет untuk setiap gateway)
	xenditGateway := payment.NewXenditGateway()
	paymentGateways := map[string]repository.Gateway{
		"xendit": xenditGateway,
		// Tambahkan gateway lain di sini nanti, misal: "midtrans": midtransGateway
	}

	// Usecases (Lapisan Logika Bisnis)
	ledgerUsecase := usecase.NewLedgerUsecase(walletRepo, payoutRepo, db)
	userUsecase := usecase.NewUserUsecase(userRepo, ledgerUsecase)
	transUsecase := usecase.NewTransactionUsecase(userRepo, transRepo, ledgerUsecase, paymentGateways)
	uploadUsecase := usecase.NewUploadUsecase()

	// Handlers (Lapisan HTTP)
	userHandler := httpHandler.NewUserHandler(userUsecase, transUsecase)
	uploadHandler := httpHandler.NewUploadHandler(uploadUsecase)
	publicHandler := httpHandler.NewPublicHandler(userUsecase, transUsecase)
	webhookHandler := httpHandler.NewWebhookHandler(transUsecase)
	adminHandler := httpHandler.NewAdminHandler(ledgerUsecase)

	// Middlewares
	authMiddleware := httpHandler.AuthMiddleware()
	adminMiddleware := httpHandler.AdminMiddleware()
	xenditMiddleware := httpHandler.XenditWebhookMiddleware()

	// 4. Setup Router (Gin)
	router := gin.Default()

	// Konfigurasi CORS
	corsConfig := cors.DefaultConfig()
	corsConfig.AllowOrigins = []string{"http://localhost:3000"}
	corsConfig.AllowMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"}
	corsConfig.AllowHeaders = []string{"Origin", "Content-Type", "Authorization"}
	router.Use(cors.New(corsConfig))

	// Rute untuk Dokumentasi Swagger
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Grouping Rute API v1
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
			creators.GET("/", publicHandler.GetAllCreators)
			creators.GET("/:displayName", publicHandler.GetCreatorProfile)
			creators.POST("/:displayName/donate", publicHandler.CreateDonation)
		}

		// Grup untuk endpoint yang memerlukan otentikasi
		api := v1.Group("/api")
		api.Use(authMiddleware)
		{
			api.GET("/profile/me", userHandler.GetMyProfile)
			api.PUT("/profile/me", userHandler.UpdateMyProfile)
			api.GET("/wallet", userHandler.GetMyWallet)
			api.GET("/transactions", userHandler.GetMyTransactions)
			api.GET("/payouts", userHandler.GetMyPayouts)
			api.POST("/payouts", userHandler.RequestPayout)
			api.POST("/uploads/request-url", uploadHandler.RequestUploadURL)
		}

		// Grup untuk webhook dari pihak ketiga
		webhooks := v1.Group("/webhooks")
		webhooks.Use(xenditMiddleware)
		{
			webhooks.POST("/xendit", webhookHandler.HandleXenditCallback)
		}

		// Grup untuk endpoint admin
		admin := v1.Group("/admin")
		admin.Use(authMiddleware, adminMiddleware)
		{
			admin.GET("/payouts/pending", adminHandler.GetPendingPayouts)
			admin.POST("/payouts/:payoutId/approve", adminHandler.ApprovePayout)
		}
	}

	// 5. Menjalankan Server dengan Graceful Shutdown
	srv := &http.Server{
		Addr:    ":" + cfg.AppPort,
		Handler: router,
	}

	go func() {
		log.Printf("Server is running on port %s", cfg.AppPort)
		log.Printf("Swagger docs available at http://localhost:%s/swagger/index.html", cfg.AppPort)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %s\n", err)
		}
	}()

	// Menunggu sinyal interrupt untuk mematikan server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	// Memberi waktu 5 detik untuk menyelesaikan request yang sedang berjalan
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	log.Println("Server exiting")
}
