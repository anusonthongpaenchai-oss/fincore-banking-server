package health

import (
	"net/http"

	"github.com/anusonthongpaenchai-oss/fincore-banking-server/internal/config"
	"github.com/anusonthongpaenchai-oss/fincore-banking-server/internal/response"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Handler struct {
	cfg *config.Config
	db  *gorm.DB
}

// HealthCheck godoc
// @Summary      Check API health
// @Description  Check if FinCore Banking backend is running
// @Tags         Health
// @Produce      json
// @Success      200  {object}  response.APIResponse
// @Router       /health [get]
func NewHandler(cfg *config.Config, db *gorm.DB) *Handler {
	return &Handler{
		cfg: cfg,
		db:  db,
	}
}

// DatabaseHealthCheck godoc
// @Summary      Check database connection
// @Description  Check if Neon PostgreSQL connection is working
// @Tags         Health
// @Produce      json
// @Success      200  {object}  response.APIResponse
// @Failure      500  {object}  response.APIResponse
// @Router       /health/db [get]
func (h *Handler) HealthCheck(c *gin.Context) {
	response.Success(c, http.StatusOK, "FinCore Banking server is running", gin.H{
		"server": "fincore-banking",
		"env":    h.cfg.AppEnv,
	})
}

func (h *Handler) DatabaseCheck(c *gin.Context) {
	sqlDB, err := h.db.DB()
	if err != nil {
		response.Error(
			c,
			http.StatusInternalServerError,
			"Failed to get database connection",
			"DATABASE_INSTANCE_ERROR",
			err.Error(),
		)
		return
	}

	if err := sqlDB.Ping(); err != nil {
		response.Error(
			c,
			http.StatusInternalServerError,
			"Database connection error",
			"DATABASE_CONNECTION_ERROR",
			err.Error(),
		)
		return
	}

	response.Success(c, http.StatusOK, "Database connected successfully", gin.H{
		"database": "neon-postgresql",
		"status":   "connected",
	})
}

// Welcome godoc
// @Summary      Welcome API v1
// @Description  Welcome message for FinCore Banking API v1
// @Tags         Health
// @Produce      json
// @Success      200  {object}  response.APIResponse
// @Router       /v1 [get]
func (h *Handler) Welcome(c *gin.Context) {
	response.Success(c, http.StatusOK, "Welcome to FinCore Banking API v1", nil)
}
