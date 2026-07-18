package main

import (
	"context"
	"net/http"

	"github.com/Ujjawal881/food-order-service/internal/api"
	"github.com/Ujjawal881/food-order-service/internal/config"
	"github.com/Ujjawal881/food-order-service/internal/consumer"
	"github.com/Ujjawal881/food-order-service/internal/database"
	"github.com/Ujjawal881/food-order-service/internal/logger"
	"github.com/Ujjawal881/food-order-service/internal/queue"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func main() {

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}

	// Initialize logger
	if err := logger.Init(); err != nil {
		panic(err)
	}
	defer logger.Sync()

	logger.Log.Info("Configuration loaded")

	// Connect PostgreSQL
	if err := database.Connect(cfg); err != nil {
		logger.Log.Fatal("Failed to connect PostgreSQL", zap.Error(err))
	}

	logger.Log.Info("Connected to PostgreSQL")

	// Connect RabbitMQ
	if err := queue.Connect(cfg); err != nil {
		logger.Log.Fatal("Failed to connect RabbitMQ", zap.Error(err))
	}
	defer queue.Close()

	logger.Log.Info("Connected to RabbitMQ")

	// Start RabbitMQ Consumer
	ctx := context.Background()

	if err := consumer.Start(ctx); err != nil {
		logger.Log.Fatal("Failed to start consumer", zap.Error(err))
	}

	logger.Log.Info("RabbitMQ consumer started")

	// Create Gin router
	router := gin.Default()

	// Health Check Endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":   "healthy",
			"database": "connected",
			"rabbitmq": "connected",
		})
	})

	// Register API Routes
	api.RegisterRoutes(router)

	logger.Log.Info("Server started", zap.String("port", cfg.App.Port))

	if err := router.Run(":" + cfg.App.Port); err != nil {
		logger.Log.Fatal("Server failed", zap.Error(err))
	}
}