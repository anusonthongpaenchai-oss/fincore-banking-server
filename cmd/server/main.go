package main

import (
	"log"

	"github.com/anusonthongpaenchai-oss/fincore-banking-server/internal/config"
	"github.com/anusonthongpaenchai-oss/fincore-banking-server/internal/database"
	cloudinaryService "github.com/anusonthongpaenchai-oss/fincore-banking-server/internal/integrations/cloudinary"
	"github.com/anusonthongpaenchai-oss/fincore-banking-server/internal/router"
)

// @title FinCore Banking API
// @version 1.0
// @description Backend API for FinCore Banking application.
// @termsOfService http://swagger.io/terms/

// @contact.name Anuson Thongpaenchai
// @contact.email anusonthongpaenchai@gmail.com

// @host localhost:8080
// @BasePath /api
// @schemes http
func main() {
	cfg := config.LoadConfig()

	db, err := database.ConnectPostgres(cfg)
	if err != nil {
		log.Fatal("Failed to connect to PostgreSQL: ", err)
	}

	cloudinary, err := cloudinaryService.NewService(cfg)
	if err != nil {
		log.Fatal("Failed to initialize Cloudinary: ", err)
	}

	r := router.SetupRouter(cfg, db, cloudinary)

	serverAddr := ":" + cfg.AppPort

	log.Println("FinCore Banking server is running on port", cfg.AppPort)

	if err := r.Run(serverAddr); err != nil {
		panic(err)
	}
}
