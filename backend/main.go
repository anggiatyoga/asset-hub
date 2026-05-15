package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/anggiatyoga/asset-hub/backend/config"
	_ "github.com/anggiatyoga/asset-hub/backend/docs"
	"github.com/anggiatyoga/asset-hub/backend/handlers"
	"github.com/anggiatyoga/asset-hub/backend/logger"
	"github.com/anggiatyoga/asset-hub/backend/middleware"
	"github.com/anggiatyoga/asset-hub/backend/services"
	"github.com/anggiatyoga/asset-hub/backend/workers"
	"github.com/gorilla/mux"
	"github.com/rs/cors"
	httpSwagger "github.com/swaggo/http-swagger"
)

// @title Financial Market Price Aggregator API
// @version 1.0
// @description This is a real-time price monitoring platform.
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:3001
// @BasePath /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization

func main() {
	// Load configuration
	cfg := config.LoadConfig()

	// Initialize Supabase
	config.InitSupabase(cfg.SupabaseURL, cfg.SupabaseKey)

	// Initialize Redis
	services.InitRedis(cfg.RedisURL)

	// Initialize RabbitMQ
	if err := workers.InitRabbitMQ(cfg.RabbitMQURL); err != nil {
		logger.Warn("RabbitMQ init failed, background workers will not run", map[string]interface{}{"error": err.Error()})
	} else {
		defer workers.CloseRabbitMQ()
		// Start Background Worker & Scheduler
		workers.StartPriceFetcherWorker()
		workers.StartScheduler()
	}

	// Set up router
	r := mux.NewRouter()
	r.Use(middleware.LoggingMiddleware)

	// Auth routes
	r.HandleFunc("/auth/register", handlers.RegisterHandler).Methods("POST")
	r.HandleFunc("/auth/login", handlers.LoginHandler).Methods("POST")

	// Public API routes
	api := r.PathPrefix("/api").Subrouter()
	api.HandleFunc("/assets", handlers.GetAssetsHandler).Methods("GET")
	api.HandleFunc("/assets/{id}", handlers.GetAssetHandler).Methods("GET")

	// Protected API routes
	protected := api.PathPrefix("").Subrouter()
	protected.Use(middleware.AuthMiddleware(cfg.JWTSecret))
	protected.HandleFunc("/watchlist", handlers.GetWatchlistHandler).Methods("GET")
	protected.HandleFunc("/watchlist", handlers.AddToWatchlistHandler).Methods("POST")
	protected.HandleFunc("/watchlist/{asset_id}", handlers.RemoveFromWatchlistHandler).Methods("DELETE")

	// Swagger route
	r.PathPrefix("/swagger/").Handler(httpSwagger.WrapHandler)

	// Health check endpoint
	r.HandleFunc("/health", handlers.HealthHandler).Methods("GET")

	// Apply CORS
	c := cors.New(cors.Options{
		AllowedOrigins:   []string{"*"}, // Adjust as needed for production
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Authorization", "Content-Type"},
		AllowCredentials: true,
	})

	handler := c.Handler(r)

	server := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: handler,
	}

	// Start server in a goroutine
	go func() {
		logger.Info("Server starting", map[string]interface{}{"port": cfg.Port})
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("Server failed to start", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Info("Shutdown signal received, stopping server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		logger.Fatal("Server forced to shutdown", err)
	}
	logger.Info("Server exited gracefully")
}
