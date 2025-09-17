package http

import (
	"net/http"
	"platform-donasi/backend/internal/usecase"

	"github.com/gin-gonic/gin"
)

// AdminHandler menangani semua request yang terkait dengan admin
type AdminHandler struct {
	ledgerUsecase *usecase.LedgerUsecase
}

// NewAdminHandler membuat instance AdminHandler baru
func NewAdminHandler(lu *usecase.LedgerUsecase) *AdminHandler {
	return &AdminHandler{ledgerUsecase: lu}
}

// @Summary Get pending payouts
// @Description Mendapatkan daftar semua permintaan payout yang menunggu persetujuan.
// @Tags Admin
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {array} domain.Payout
// @Router /admin/payouts/pending [get]
func (h *AdminHandler) GetPendingPayouts(c *gin.Context) {
	payouts, err := h.ledgerUsecase.GetAllPendingPayouts(c.Request.Context())
	if err != nil {
		APIError(c, "Failed to get pending payouts", http.StatusInternalServerError, err)
		return
	}
	APIResponse(c, "Pending payouts retrieved successfully", http.StatusOK, payouts)
}

// @Summary Approve a payout
// @Description Menyetujui permintaan payout dan memproses pengiriman dana.
// @Tags Admin
// @Produce json
// @Security ApiKeyAuth
// @Param payoutId path string true "Payout ID"
// @Success 200 {object} domain.Payout
// @Router /admin/payouts/{payoutId}/approve [post]
func (h *AdminHandler) ApprovePayout(c *gin.Context) {
	payoutID := c.Param("payoutId")
	if payoutID == "" {
		APIError(c, "Payout ID is required", http.StatusBadRequest, nil)
		return
	}

	payout, err := h.ledgerUsecase.ApproveAndProcessPayout(c.Request.Context(), payoutID)
	if err != nil {
		APIError(c, "Failed to approve payout", http.StatusInternalServerError, err)
		return
	}
	APIResponse(c, "Payout processed successfully", http.StatusOK, payout)
}
