package router

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/anusonthongpaenchai-oss/fincore-banking-server/internal/config"
	cloudinaryService "github.com/anusonthongpaenchai-oss/fincore-banking-server/internal/integrations/cloudinary"
	"github.com/anusonthongpaenchai-oss/fincore-banking-server/internal/middleware"
	"github.com/anusonthongpaenchai-oss/fincore-banking-server/internal/modules/health"
	"github.com/anusonthongpaenchai-oss/fincore-banking-server/internal/modules/upload"

	_ "github.com/anusonthongpaenchai-oss/fincore-banking-server/docs"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func SetupRouter(cfg *config.Config, db *gorm.DB, cloudinary *cloudinaryService.Service) *gin.Engine {
	r := gin.Default()

	if err := r.SetTrustedProxies(nil); err != nil {
		panic(err)
	}

	// Apply CORS middleware
	r.Use(middleware.CORS(cfg))

	// Swagger documentation
	r.GET("/swagger/*any", ginSwagger.WrapHandler(
		swaggerFiles.Handler,
		ginSwagger.DefaultModelsExpandDepth(-1),
	))

	// Group API routes
	api := r.Group("/api")

	// Health routes
	healthHandler := health.NewHandler(cfg, db)
	health.RegisterRoutes(api, healthHandler)

	// Upload routes
	uploadHandler := upload.NewHandler(cloudinary)
	upload.RegisterRoutes(api, uploadHandler)

	return r
}
