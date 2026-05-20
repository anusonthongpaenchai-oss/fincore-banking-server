package upload

import "github.com/gin-gonic/gin"

func RegisterRoutes(router *gin.RouterGroup, handler *Handler) {
	uploads := router.Group("/uploads")
	{
		uploads.POST("/image", handler.UploadImage)
	}
}
