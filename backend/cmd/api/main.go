package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"go.uber.org/zap"
	"mini-bank-platform/internal/config"
	"mini-bank-platform/internal/database"
	"mini-bank-platform/internal/handlers"
	"mini-bank-platform/internal/logger"
	"mini-bank-platform/internal/middleware"
	"mini-bank-platform/internal/services"
	"mini-bank-platform/internal/utils"
	_ "mini-bank-platform/docs" // Swagger docs
)

// @title           Mini Bank Platform API
// @version         1.0
// @description     A banking platform API with double-entry ledger accounting, supporting transfers and currency exchange.
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.email  support@minibank.example.com

// @license.name  MIT
// @license.url   https://opensource.org/licenses/MIT

// @host      localhost:8080
// @BasePath  /

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.

// @schemes http https

func main() {
	cfg := config.Load()

	// Initialize Zap logger
	if err := logger.InitZap(!cfg.IsProduction()); err != nil {
		panic("failed to initialize logger: " + err.Error())
	}
	defer logger.Sync()

	// Initialize validator
	utils.InitValidator()

	// Set Gin mode based on environment
	if cfg.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}

	db, err := database.ConnectX(cfg)
	if err != nil {
		logger.ZapError("Failed to connect to database", zap.Error(err))
		os.Exit(1)
	}
	defer db.Close()

	if err := database.RunMigrations(database.GetDB(db)); err != nil {
		logger.Error("Failed to run migrations", map[string]interface{}{"error": err.Error()})
		os.Exit(1)
	}

	// Initialize services
	authService := services.NewAuthService(db, cfg.JWTSecret)
	accountService := services.NewAccountService(db)
	transactionService := services.NewTransactionService(db)
	auditService := services.NewAuditService(db)

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(authService, auditService)
	accountHandler := handlers.NewAccountHandler(accountService)
	transactionHandler := handlers.NewTransactionHandler(transactionService, auditService)
	userHandler := handlers.NewUserHandler(db)

	// Initialize rate limiters
	generalLimiter := middleware.NewRateLimiter(100, time.Minute)    // 100 req/min for general endpoints
	strictLimiter := middleware.NewRateLimiter(10, time.Minute)      // 10 req/min for auth endpoints

	// Setup router
	r := gin.New()
	r.Use(gin.Recovery())

	// Security headers middleware
	r.Use(middleware.SecurityHeadersMiddleware(cfg.IsProduction()))

	// CORS middleware with proper configuration
	corsConfig := middleware.CORSConfig{
		AllowedOrigins:   cfg.AllowedOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Content-Type", "Authorization", "X-CSRF-Token"},
		AllowCredentials: true,
		MaxAge:           86400,
	}
	r.Use(middleware.CORSMiddleware(corsConfig))

	// General rate limiting
	r.Use(middleware.RateLimitMiddleware(generalLimiter))

	// Swagger documentation
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Health check endpoint (no auth required)
	// @Summary Health check
	// @Description Check if the API and database are healthy
	// @Tags system
	// @Produce json
	// @Success 200 {object} map[string]interface{} "status: healthy"
	// @Failure 503 {object} map[string]interface{} "status: unhealthy"
	// @Router /health [get]
	r.GET("/health", func(c *gin.Context) {
		// Check database connectivity
		if err := db.Ping(); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"status": "unhealthy",
				"error":  "database connection failed",
			})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"status":    "healthy",
			"timestamp": time.Now().UTC().Format(time.RFC3339),
			"version":   "1.0.0",
		})
	})

	// Auth routes with strict rate limiting
	auth := r.Group("/auth")
	auth.Use(middleware.StrictRateLimitMiddleware(strictLimiter))
	{
		auth.POST("/register", authHandler.Register)
		auth.POST("/login", authHandler.Login)
		auth.GET("/me", middleware.AuthMiddleware(cfg.JWTSecret), authHandler.GetMe)
	}

	// Protected routes
	api := r.Group("/")
	api.Use(middleware.AuthMiddleware(cfg.JWTSecret))
	{
		// Account routes
		api.GET("/accounts", accountHandler.GetAccounts)
		api.GET("/accounts/:id/balance", accountHandler.GetAccountBalance)

		// Admin-only routes
		admin := api.Group("/")
		admin.Use(middleware.AdminMiddleware())
		{
			admin.GET("/accounts/reconcile", accountHandler.ReconcileBalances)
		}

		// Transaction routes
		api.POST("/transactions/transfer", transactionHandler.Transfer)
		api.POST("/transactions/exchange", transactionHandler.Exchange)
		api.GET("/transactions", transactionHandler.GetTransactions)
		api.GET("/transactions/:id", transactionHandler.GetTransactionReceipt)
		api.GET("/exchange-rate", transactionHandler.GetExchangeRate)

		// User routes
		api.GET("/users", userHandler.GetUsers)
	}

	// Create HTTP server with timeouts
	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in goroutine
	go func() {
		logger.ZapInfo("Server starting",
			zap.String("port", cfg.Port),
			zap.String("environment", cfg.Environment),
			zap.String("swagger", "http://localhost:"+cfg.Port+"/swagger/index.html"),
		)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.ZapError("Server failed", zap.Error(err))
			os.Exit(1)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.ZapInfo("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.ZapError("Server forced to shutdown", zap.Error(err))
	}

	logger.ZapInfo("Server stopped")
}
