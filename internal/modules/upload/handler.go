package upload

import (
	"net/http"
	"path/filepath"
	"strings"
	"time"

	cloudinaryService "github.com/anusonthongpaenchai-oss/fincore-banking-server/internal/integrations/cloudinary"
	"github.com/anusonthongpaenchai-oss/fincore-banking-server/internal/response"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	cloudinary *cloudinaryService.Service
}

func NewHandler(cloudinary *cloudinaryService.Service) *Handler {
	return &Handler{
		cloudinary: cloudinary,
	}
}

// UploadImage godoc
// @Summary      Upload image
// @Description  Upload image file to Cloudinary and return secure URL
// @Tags         Upload
// @Accept       multipart/form-data
// @Produce      json
// @Param        file  formData  file  true  "Image file"
// @Success      200   {object}  response.APIResponse
// @Failure      400   {object}  response.APIResponse
// @Failure      500   {object}  response.APIResponse
// @Router       /uploads/image [post]
func (h *Handler) UploadImage(c *gin.Context) {
	fileHeader, err := c.FormFile("file")
	if err != nil {
		response.Error(
			c,
			http.StatusBadRequest,
			"Failed is required",
			"FILE_REQUIRED_ERROR",
			err.Error(),
		)
		return
	}

	file, err := fileHeader.Open()
	if err != nil {
		response.Error(
			c,
			http.StatusInternalServerError,
			"Failed to open file",
			"FILE_OPEN_ERROR",
			err.Error(),
		)
		return
	}

	defer file.Close()

	ext := filepath.Ext(fileHeader.Filename)
	fileNameWithoutExt := strings.TrimSuffix(fileHeader.Filename, ext)
	publicID := fileNameWithoutExt + "-" + time.Now().Format("20060102150405")

	imageURL, err := h.cloudinary.UploadImage(c.Request.Context(), file, publicID)
	if err != nil {
		response.Error(
			c,
			http.StatusInternalServerError,
			"Failed to upload image",
			"IMAGE_UPLOAD_ERROR",
			err.Error(),
		)
		return
	}

	response.Success(c, http.StatusOK, "Image uploaded successfully", gin.H{
		"url": imageURL,
	})
}
