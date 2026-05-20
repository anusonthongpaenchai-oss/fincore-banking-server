package health

import "github.com/gin-gonic/gin"

func RegisterRoutes(rg *gin.RouterGroup, handler *Handler) {
	rg.GET("/health", handler.HealthCheck)
	rg.GET("/health/db", handler.DatabaseCheck)
	rg.GET("/v1", handler.Welcome)
}
