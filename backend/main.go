package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/ramanasai/health-tracker/backend/internal/config"
	"github.com/ramanasai/health-tracker/backend/internal/logger"
	"github.com/ramanasai/health-tracker/backend/internal/telemetry"
)

func main() {
	// 1. Load Config
	cfg := config.Load()

	// 2. Initialize Logger
	logger.Init(cfg.LogLevel)
	logger.Log.Info("Starting Health Tracker Backend", zap.String("port", cfg.Port))

	// 3. Initialize OTEL (if enabled)
	if cfg.EnableOTEL {
		logger.Log.Info("Enabling OpenTelemetry Tracing")
		shutdown := telemetry.InitTracer("health-tracker-backend")
		defer shutdown()
	}

	// 4. Initialize Gin
	if cfg.Port == "" {
		cfg.Port = "8080"
	}
	r := gin.New() // Use New() to avoid default logger which uses std lib
	r.Use(gin.Recovery())
	// Fix trusted proxies warning
	r.SetTrustedProxies(nil)

	// Custom Request Logger using Zap
	r.Use(func(c *gin.Context) {
		path := c.Request.URL.Path
		c.Next()
		logger.Log.Info("Request",
			zap.String("method", c.Request.Method),
			zap.String("path", path),
			zap.Int("status", c.Writer.Status()),
		)
	})

	// 5. Register Metrics (if enabled)
	if cfg.EnableMetrics {
		logger.Log.Info("Enabling Prometheus Metrics at /metrics")
		telemetry.RegisterMetrics(r)
	}

	// Basic Health Check
	r.GET("/health", func(c *gin.Context) {
		logger.Log.Debug("Health check requested")
		c.JSON(http.StatusOK, gin.H{
			"status":  "up",
			"backend": "go",
			"metrics": cfg.EnableMetrics,
			"otel":    cfg.EnableOTEL,
		})
	})

	// TODO: Initialize OpenFGA client
	// TODO: Initialize sqlc database connection

	logger.Log.Info("Server listening", zap.String("address", ":"+cfg.Port))
	if err := r.Run(":" + cfg.Port); err != nil {
		logger.Log.Fatal("Failed to start server", zap.Error(err))
	}
}
