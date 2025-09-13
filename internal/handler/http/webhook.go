package http

import (
	"log"
	"net/http"
	"platform-donasi/backend/internal/usecase"

	"github.com/gin-gonic/gin"
)

// @Summary Xendit webhook handler
// @Description Endpoint untuk menerima callback/webhook dari Xendit setelah pembayaran berhasil.
// @Tags Webhooks
// @Accept json
// @Produce json
// @Param x-callback-token header string true "Xendit Callback Verification Token"
// @Param payload body usecase.XenditCallbackPayload true "Payload dari Xendit"
// @Success 200 {object} map[string]string "{\"status\": \"ok\"}"
// @Failure 401 {object} map[string]string "Token verifikasi tidak valid"
// @Router /webhooks/xendit [post]

type WebhookHandler struct {
	transUsecase *usecase.TransactionUsecase
}

func NewWebhookHandler(tc *usecase.TransactionUsecase) *WebhookHandler {
	return &WebhookHandler{transUsecase: tc}
}

func (h *WebhookHandler) HandleXenditCallback(c *gin.Context) {
	var payload usecase.XenditCallbackPayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		log.Printf("Webhook Error: Failed to bind JSON: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid payload"})
		return
	}

	err := h.transUsecase.ProcessPaymentCallback(c.Request.Context(), payload)
	if err != nil {
		log.Printf("Webhook Error: Failed to process callback: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process callback"})
		return
	}

	// Kirim 200 OK ke Xendit untuk memberitahu bahwa callback sudah diterima
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
