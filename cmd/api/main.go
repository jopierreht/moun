package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"moun/internal/cache"
	"moun/internal/common"
	"moun/internal/config"
	"moun/internal/database"
	"moun/internal/server"

	// Import i18n language packages to register translations
	_ "moun/internal/i18n/en"
	_ "moun/internal/i18n/es"
	_ "moun/internal/i18n/ht"
)

func main() {
	// Initialize logger
	common.InitLogger()
	common.LogInfo("Starting Moun API server...")

	// Load configuration
	cfg := config.Load()

	// Connect to database
	if err := database.Connect(&cfg.Database); err != nil {
		common.LogError(err, "Failed to connect to database")
		os.Exit(1)
	}
	defer database.Close()

	// Run migrations
	if err := database.Migrate(); err != nil {
		common.LogError(err, "Failed to run migrations")
		os.Exit(1)
	}

	// Connect to Redis (non-fatal if unavailable)
	if err := cache.Connect(&cfg.Redis); err != nil {
		common.LogWarn("Failed to connect to Redis: %v (continuing without cache)", err)
	} else {
		defer cache.Close()
	}

	// Create server and app context
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Create server
	srv, app := server.NewServer(cfg)

	// Start WebSocket hub
	app.StartHub(ctx)

	// Start HTTP server
	go func() {
		common.Log.Info().Str("addr", srv.Addr).Msg("Server starting")
		if err := srv.ListenAndServe(); err != nil {
			common.Log.Info().Err(err).Msg("Server stopped")
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	common.LogInfo("Shutting down server...")

	// Cancel context to stop WebSocket hub
	cancel()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		common.LogError(err, "Server forced to shutdown")
	}

	common.LogInfo("Server exited")
}
