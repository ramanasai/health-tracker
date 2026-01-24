package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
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

	// 3. Initialize Redis
	rdb := redis.NewClient(&redis.Options{
		Addr: cfg.RedisHost + ":" + cfg.RedisPort,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := rdb.Ping(ctx).Err(); err != nil {
		logger.Log.Fatal("Failed to connect to Redis", zap.Error(err))
	}
	logger.Log.Info("Connected to Redis", zap.String("addr", cfg.RedisHost+":"+cfg.RedisPort))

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

	// Set Gin to Release Mode if LogLevel is not DEBUG
	if cfg.LogLevel != "DEBUG" && cfg.LogLevel != "debug" {
		gin.SetMode(gin.ReleaseMode)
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

	// 6. Start Server with Graceful Shutdown
	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: r,
	}

	go func() {
		logger.Log.Info("Server listening", zap.String("address", srv.Addr))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Log.Fatal("Failed to start server", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Log.Info("Shutting down server...")

	ctxShutdown, cancelShutdown := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelShutdown()

	if err := srv.Shutdown(ctxShutdown); err != nil {
		logger.Log.Fatal("Server forced to shutdown", zap.Error(err))
	}

	if err := rdb.Close(); err != nil {
		logger.Log.Error("Failed to close Redis connection", zap.Error(err))
	} else {
		logger.Log.Info("Redis connection closed")
	}

	logger.Log.Info("Server exiting")
}
