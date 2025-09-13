package http

import (
	"net/http"
	"platform-donasi/backend/internal/usecase"

	"github.com/gin-gonic/gin"
)

type UploadHandler struct {
	uploadUsecase *usecase.UploadUsecase
}

func NewUploadHandler(uc *usecase.UploadUsecase) *UploadHandler {
	return &UploadHandler{uploadUsecase: uc}
}

type requestUploadURLRequest struct {
	Filename    string `json:"filename" binding:"required"`
	ContentType string `json:"contentType" binding:"required"`
}

// @Summary Request upload URL
// @Description Meminta URL pre-signed yang aman untuk meng-upload file ke cloud storage.
// @Tags Uploads
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param fileInfo body requestUploadURLRequest true "Informasi File"
// @Success 200 {object} usecase.GenerateUploadURLOutput
// @Failure 401 {object} map[string]string "Unauthorized"
// @Router /api/uploads/request-url [post]

func (h *UploadHandler) RequestUploadURL(c *gin.Context) {
	var req requestUploadURLRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID not found in context. Middleware issue."})
		return
	}

	userIDStr, ok := userID.(string)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "User ID in context is not of expected type"})
		return
	}

	input := usecase.GenerateUploadURLInput{
		Filename:    req.Filename,
		ContentType: req.ContentType,
		UserID:      userIDStr,
	}

	// input := usecase.GenerateUploadURLInput{
	// 	Filename:    req.Filename,
	// 	ContentType: req.ContentType,
	// 	UserID:      userID.(string),
	// }

	output, err := h.uploadUsecase.GenerateUploadURL(c.Request.Context(), input)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create upload URL"})
		return
	}

	c.JSON(http.StatusOK, output)
}
