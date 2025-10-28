package api

import (
	"wallet-service/config"
	"wallet-service/internal/api/handlers"
	"wallet-service/internal/api/middlewares"

	"github.com/gin-gonic/gin"
)

func SetupRouter(cfg *config.Config) *gin.Engine {
	r := gin.Default()
	r.Use(middlewares.LoggerMiddleware())

	r.GET("/health", handlers.HealthCheck)
	r.POST("/api/v1/portfolio", handlers.PostWalletPortfolio(cfg))


	return r
}
