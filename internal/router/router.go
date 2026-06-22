package router

import (
	"github.com/aircase/auth-service/internal/config"
	"github.com/aircase/auth-service/internal/handler"
	"github.com/gin-gonic/gin"
	swaggerfiles "github.com/swaggo/files"
	ginswagger "github.com/swaggo/gin-swagger"
)

// New builds the Gin engine with all auth-service routes registered.
func New(cfg *config.Config, authHandler *handler.AuthHandler) *gin.Engine {
	if cfg.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())

	// Swagger UI, served at /swagger/index.html.
	r.GET("/swagger/*any", ginswagger.WrapHandler(swaggerfiles.Handler))

	// Health check.
	r.GET("/health", handler.Health)

	// Auth routes. register/login are public; introspect is the service-to-service
	// token validation endpoint called by api-service.
	auth := r.Group("/api/v1/auth")
	{
		auth.POST("/register", authHandler.Register)
		auth.POST("/login", authHandler.Login)
		auth.POST("/introspect", authHandler.Introspect)
	}

	return r
}
