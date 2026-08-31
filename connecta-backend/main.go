package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"connecta-backend/config"
	"connecta-backend/database"
	"connecta-backend/routes"
	"connecta-backend/websocket"
)

func main() {
	// Load application configuration
	cfg := config.Load()

	log.Println("⚡ Starting Connecta High-Performance Backend...")

	// Connect to MySQL with resilient pool configuration
	if err := database.ConnectMySQL(cfg); err != nil {
		log.Printf("⚠️ MySQL initial notice: %v. Watchdog will auto-reconnect in background.", err)
	}
	defer func() {
		_ = database.CloseMySQL()
	}()

	// Connect to Redis with in-memory fallback
	if err := database.ConnectRedis(cfg); err != nil {
		log.Printf("⚠️ Redis initial notice: %v. Using in-memory caching fallback.", err)
	}
	defer func() {
		_ = database.CloseRedis()
	}()

	// Initialize Real-time WebSocket Hub
	hub := websocket.NewHub()
	go hub.Run()

	// Setup routes and security layers
	router := routes.Setup(cfg, hub)

	// Start server in non-blocking goroutine
	go func() {
		log.Printf("🚀 Connecta API Server running on port %s (Environment: %s)", cfg.App.Port, cfg.App.Env)
		if err := router.Run(":" + cfg.App.Port); err != nil {
			log.Fatalf("❌ Failed to start server: %v", err)
		}
	}()

	// Graceful shutdown handling
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("🛑 Gracefully shutting down Connecta backend services...")
}
