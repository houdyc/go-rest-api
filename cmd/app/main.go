package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"auth-module/internal/database"
	"auth-module/internal/modules/apiv1/account"
	"auth-module/internal/modules/apiv1/auth"
	"auth-module/internal/modules/apiv1/permission"
	"auth-module/internal/redis"
	"auth-module/pkg/config"
	"auth-module/pkg/logger"

	_ "auth-module/docs"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title Auth Module API
// @version 1.0
// @description REST API for authentication module
// @BasePath /
func main() {
	cfg := config.Load()

	lg := logger.New()
	lg.Info("Starting API server...", lg.Field("port", cfg.Port))

	if err := database.Init(cfg.DatabaseURL); err != nil {
		lg.Fatal("Failed to init postgres", lg.Field("error", err))
	}
	defer database.Close()

	if err := redis.Init(cfg.RedisURL); err != nil {
		lg.Fatal("Failed to init redis", lg.Field("error", err))
	}
	defer redis.Close()

	app := gin.Default()

	app.Use(gin.Recovery())
	app.Use(CORSMiddleware())

	app.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	app.GET("/health", healthCheckHandler)

	apiV1 := app.Group("/api/v1")
	{
		auth.AuthRouters(apiV1)
		account.AccountRouters(apiV1)
		permission.PermissionRouters(apiV1)
	}

	srv := &http.Server{
		Addr:         cfg.Port,
		Handler:      app,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	go func() {
		lg.Info("HTTP server starting", lg.Field("addr", srv.Addr))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			lg.Fatal("Server failed", lg.Field("error", err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	lg.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		lg.Fatal("Server forced to shutdown", lg.Field("error", err))
	}

	lg.Info("Server exiting gracefully")
}

// healthCheckHandler godoc
// @Summary Health check
// @Description Checks Postgres and Redis connectivity
// @Tags health
// @Produce json
// @Success 200 {object} map[string]any
// @Failure 503 {object} map[string]any
// @Router /health [get]
func healthCheckHandler(c *gin.Context) {
	ctx := c.Request.Context()

	pgErr := database.HealthCheck(ctx)
	redisErr := redis.HealthCheck(ctx)

	if pgErr != nil || redisErr != nil {
		status := gin.H{"status": "unhealthy"}
		if pgErr != nil {
			status["postgres"] = pgErr.Error()
		}
		if redisErr != nil {
			status["redis"] = redisErr.Error()
		}
		c.JSON(http.StatusServiceUnavailable, status)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":    "healthy",
		"timestamp": time.Now(),
		"postgres":  "connected",
		"redis":     "connected",
	})
}

func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		c.Next()
	}
}
