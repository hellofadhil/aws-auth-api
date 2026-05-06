package server

import (
	"log"

	"auth-api/internal/config"
	"auth-api/internal/handlers"
	"auth-api/internal/middleware"
	"auth-api/internal/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func NewRouter(db *gorm.DB, cfg config.Config) *gin.Engine {
	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	authService, err := services.NewAuthService(db, cfg.JWTSecret, cfg.JWTExpiresIn)
	if err != nil {
		log.Fatalf("invalid auth configuration: %v", err)
	}

	authHandler := handlers.NewAuthHandler(authService)

	router := gin.Default()
	router.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "auth-api is running"})
	})
	router.GET("/health", handlers.HealthCheck)

	api := router.Group("/api/v1")
	auth := api.Group("/auth")
	auth.POST("/register", authHandler.Register)
	auth.POST("/login", authHandler.Login)
	auth.GET("/me", middleware.AuthRequired(authService), authHandler.Me)

	return router
}
