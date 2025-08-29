package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"jee-doubt-solver-backend/internal/interfaces/api"
	"jee-doubt-solver-backend/pkg/logger"
)

func main() {
	// Initialize logger
	appLogger := logger.NewFromEnv()
	
	// Create router
	r := api.NewRouter()

	// Create server
	server := &http.Server{
		Addr:         ":8080",
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in a goroutine
	go func() {
		appLogger.Info(context.Background(), "Starting server",
			logger.String("port", "8080"),
			logger.String("address", ":8080"),
		)
		
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			appLogger.Error(context.Background(), "Server failed to start",
				logger.String("error", err.Error()),
			)
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	appLogger.Info(context.Background(), "Shutting down server...")

	// Create a deadline for server shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Attempt graceful shutdown
	if err := server.Shutdown(ctx); err != nil {
		appLogger.Error(context.Background(), "Server forced to shutdown",
			logger.String("error", err.Error()),
		)
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	appLogger.Info(context.Background(), "Server exited gracefully")
}
