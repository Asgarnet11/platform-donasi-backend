package http

import (
	"net/http"
	"platform-donasi/backend/internal/usecase"

	"github.com/gin-gonic/gin"
)

type PublicHandler struct {
	userUsecase        *usecase.UserUsecase
	TransactionUsecase *usecase.TransactionUsecase
}

type createDonationRequest struct {
	DonorName string  `json:"donor_name" binding:"required"`
	Amount    float64 `json:"amount" binding:"required,gt=0"`
	Message   string  `json:"message"`
}

func NewPublicHandler(uc *usecase.UserUsecase, tc *usecase.TransactionUsecase) *PublicHandler {
	return &PublicHandler{
		userUsecase:        uc,
		TransactionUsecase: tc,
	}
}

// @Summary Get creator public profile
// @Description Mendapatkan profil publik seorang kreator berdasarkan display name.
// @Tags Public
// @Produce json
// @Param displayName path string true "Display Name Kreator"
// @Success 200 {object} domain.User
// @Failure 404 {object} map[string]string "Kreator tidak ditemukan"
// @Router /creators/{displayName} [get]

func (h *PublicHandler) GetCreatorProfile(c *gin.Context) {
	displayName := c.Param("displayName")

	user, err := h.userUsecase.GetCreatorProfileByDisplayName(c.Request.Context(), displayName)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, user)
}

// @Summary Create a new donation
// @Description Membuat transaksi donasi baru dan mendapatkan URL pembayaran.
// @Tags Public
// @Accept json
// @Produce json
// @Param displayName path string true "Display Name Kreator Tujuan"
// @Param donation body createDonationRequest true "Informasi Donasi"
// @Success 200 {object} map[string]string "Contoh: {\"payment_url\": \"https://invoice.xendit.co/...\"}"
// @Failure 404 {object} map[string]string "Kreator tidak ditemukan"
// @Failure 500 {object} map[string]string "Gagal membuat invoice"
// @Router /creators/{displayName}/donate [post]

func (h *PublicHandler) CreateDonation(c *gin.Context) {
	displayName := c.Param("displayName")

	var req createDonationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	input := usecase.CreateDonationInput{
		CreatorDisplayName: displayName,
		DonorName:          req.DonorName,
		Amount:             req.Amount,
		Message:            req.Message,
	}

	// PERBAIKAN: Panggil TransactionUsecase langsung dari handler 'h'
	paymentURL, err := h.TransactionUsecase.CreateDonation(c.Request.Context(), input) // <--- UBAH DI SINI
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"payment_url": paymentURL})
}

// @Summary Get all creators
// @Description Mendapatkan daftar semua kreator yang terdaftar.
// @Tags Public
// @Produce json
// @Success 200 {array} domain.User
// @Router /creators [get]
func (h *PublicHandler) GetAllCreators(c *gin.Context) {
	users, err := h.userUsecase.GetAllCreators(c.Request.Context())
	if err != nil {
		APIError(c, "Failed to get creators", http.StatusInternalServerError, err)
		return
	}
	APIResponse(c, "Creators retrieved successfully", http.StatusOK, users)
}
