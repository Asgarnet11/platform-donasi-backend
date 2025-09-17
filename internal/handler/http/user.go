package http

import (
	"errors"
	"net/http"
	"platform-donasi/backend/internal/usecase"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	userUsecase  *usecase.UserUsecase
	transUsecase *usecase.TransactionUsecase
}

func NewUserHandler(uc *usecase.UserUsecase, tc *usecase.TransactionUsecase) *UserHandler { // <-- Update signature
	return &UserHandler{
		userUsecase:  uc,
		transUsecase: tc,
	}
}

// Struct untuk request body
type registerRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
}

type loginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type updateProfileRequest struct {
	DisplayName       *string `json:"display_name"`
	Description       *string `json:"description"`
	ProfilePictureURL *string `json:"profile_picture_url"`
}

type requestPayoutRequest struct {
	Amount                       float64 `json:"amount" binding:"required,gt=0"`
	DestinationBankCode          string  `json:"bank_code" binding:"required"`
	DestinationAccountNumber     string  `json:"account_number" binding:"required"`
	DestinationAccountHolderName string  `json:"account_name" binding:"required"`
}

// @Summary Register a new user
// @Description Membuat akun pengguna baru untuk seorang kreator.
// @Tags Auth
// @Accept json
// @Produce json
// @Param user body registerRequest true "Informasi Registrasi Pengguna"
// @Success 201 {object} domain.User
// @Failure 400 {object} map[string]string "Input tidak valid"
// @Failure 500 {object} map[string]string "Error Internal Server"
// @Router /auth/register [post]
func (h *UserHandler) Register(c *gin.Context) {
	var req registerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		APIError(c, "Invalid input", http.StatusBadRequest, err)
		return
	}

	input := usecase.RegisterUserInput{
		Email:    req.Email,
		Password: req.Password,
	}

	user, err := h.userUsecase.Register(c.Request.Context(), input)
	if err != nil {
		APIError(c, "Failed to register user", http.StatusInternalServerError, err)
		return
	}

	APIResponse(c, "User registered successfully", http.StatusCreated, user)
}

// @Summary Login user
// @Description Login untuk mendapatkan token JWT.
// @Tags Auth
// @Accept json
// @Produce json
// @Param credentials body loginRequest true "Kredensial Login"
// @Success 200 {object} map[string]string "Contoh: {\"token\": \"jwt.token.string\"}"
// @Failure 401 {object} map[string]string "Email atau password salah"
// @Router /auth/login [post]
func (h *UserHandler) Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		APIError(c, "Invalid input", http.StatusBadRequest, err)
		return
	}

	input := usecase.LoginUserInput{
		Email:    req.Email,
		Password: req.Password,
	}

	token, err := h.userUsecase.Login(c.Request.Context(), input)
	if err != nil {
		APIError(c, "Invalid email or password", http.StatusUnauthorized, err)
		return
	}

	APIResponse(c, "Login successful", http.StatusOK, gin.H{"token": token})
}

// @Summary Get my profile
// @Description Mendapatkan detail profil dari pengguna yang sedang login.
// @Tags Profile
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {object} domain.User
// @Failure 401 {object} map[string]string "Unauthorized"
// @Router /api/profile/me [get]
func (h *UserHandler) GetMyProfile(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		APIError(c, "Unauthorized", http.StatusUnauthorized, nil)
		return
	}

	user, err := h.userUsecase.GetProfile(c.Request.Context(), userID.(string))
	if err != nil {
		APIError(c, "User not found", http.StatusNotFound, err)
		return
	}

	APIResponse(c, "Profile retrieved successfully", http.StatusOK, user)
}

// @Summary Update my profile
// @Description Memperbarui detail profil (nama, deskripsi) dari pengguna yang sedang login.
// @Tags Profile
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param profile body updateProfileRequest true "Informasi Profil yang Diupdate"
// @Success 200 {object} domain.User
// @Failure 400 {object} map[string]string "Input tidak valid"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Router /api/profile/me [put]
func (h *UserHandler) UpdateMyProfile(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		APIError(c, "Unauthorized", http.StatusUnauthorized, nil)
		return
	}

	var req updateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		APIError(c, "Invalid input", http.StatusBadRequest, err)
		return
	}

	input := usecase.UpdateProfileInput{
		UserID:            userID.(string),
		DisplayName:       req.DisplayName,
		Description:       req.Description,
		ProfilePictureURL: req.ProfilePictureURL,
	}

	updatedUser, err := h.userUsecase.UpdateProfile(c.Request.Context(), input)
	if err != nil {
		APIError(c, "Failed to update profile", http.StatusInternalServerError, err)
		return
	}

	APIResponse(c, "Profile updated successfully", http.StatusOK, updatedUser)
}

// @Summary Request a payout
// @Description Memungkinkan kreator yang login untuk meminta penarikan dana dari dompet mereka.
// @Tags Payouts
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param payout body requestPayoutRequest true "Detail Permintaan Payout"
// @Success 201 {object} domain.Payout
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 422 {object} map[string]string "Gagal diproses (misal: saldo tidak cukup)"
// @Router /api/payouts [post]
func (h *UserHandler) RequestPayout(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		APIError(c, "Unauthorized", http.StatusUnauthorized, nil)
		return
	}

	var req requestPayoutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		APIError(c, "Invalid input", http.StatusBadRequest, err)
		return
	}

	input := usecase.RequestPayoutInput{
		UserID:                       userID.(string),
		Amount:                       req.Amount,
		DestinationBankCode:          req.DestinationBankCode,
		DestinationAccountNumber:     req.DestinationAccountNumber,
		DestinationAccountHolderName: req.DestinationAccountHolderName,
	}

	payout, err := h.userUsecase.LedgerUsecase.RequestPayout(c.Request.Context(), input)
	if err != nil {
		APIError(c, "Failed to process payout request", http.StatusUnprocessableEntity, err)
		return
	}

	APIResponse(c, "Payout request created successfully", http.StatusCreated, payout)
}

// @Summary Get my wallet
// @Description Mendapatkan detail dompet dan saldo dari pengguna yang sedang login.
// @Tags Wallet
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {object} domain.Wallet
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 404 {object} map[string]string "Wallet not found"
// @Router /api/wallet [get]
func (h *UserHandler) GetMyWallet(c *gin.Context) {
	userID, _ := c.Get("userID")

	wallet, err := h.userUsecase.LedgerUsecase.GetWalletByUserID(c.Request.Context(), userID.(string))
	if err != nil {
		APIError(c, "Wallet not found", http.StatusNotFound, err)
		return
	}

	APIResponse(c, "Wallet retrieved successfully", http.StatusOK, wallet)
}

// @Summary Get my transactions
// @Description Mendapatkan riwayat donasi yang diterima oleh pengguna yang sedang login.
// @Tags Transactions
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {array} domain.Transaction
// @Failure 401 {object} map[string]string "Unauthorized"
// @Router /api/transactions [get]
func (h *UserHandler) GetMyTransactions(c *gin.Context) {
	userID, _ := c.Get("userID")

	// Pemanggilan ini sekarang sudah benar
	transactions, err := h.transUsecase.GetDonationsForCreator(c.Request.Context(), userID.(string))
	if err != nil {
		APIError(c, "Failed to retrieve transactions", http.StatusInternalServerError, err)
		return
	}
	APIResponse(c, "Transactions retrieved successfully", http.StatusOK, transactions)
}

// @Summary Get my payout history
// @Description Mendapatkan riwayat permintaan payout dari pengguna yang sedang login.
// @Tags Payouts
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {array} domain.Payout
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 500 {object} map[string]string "Internal Server Error"
// @Router /api/payouts [get]
func (h *UserHandler) GetMyPayouts(c *gin.Context) {
	// 1. Ambil userID dari context yang di-set oleh middleware otentikasi
	userID, exists := c.Get("userID")
	if !exists {
		APIError(c, "Unauthorized", http.StatusUnauthorized, errors.New("user ID not found in context"))
		return
	}

	// 2. Panggil usecase untuk mengambil data riwayat payout
	// Asumsi: UserUsecase memiliki akses ke LedgerUsecase
	payouts, err := h.userUsecase.LedgerUsecase.GetPayoutHistoryForUser(c.Request.Context(), userID.(string))
	if err != nil {
		APIError(c, "Failed to retrieve payout history", http.StatusInternalServerError, err)
		return
	}

	// 3. Kirim respons sukses dengan data riwayat payout
	APIResponse(c, "Payout history retrieved successfully", http.StatusOK, payouts)
}
