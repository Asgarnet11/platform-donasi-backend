package usecase

import (
	"context"
	"errors"
	"platform-donasi/backend/internal/domain"
	"platform-donasi/backend/internal/repository"
	"time"

	"log"
	"os"
	"strconv"

	"strings"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// UserUsecase menangani semua logika bisnis terkait pengguna
type UserUsecase struct {
	userRepo      repository.UserRepository
	LedgerUsecase *LedgerUsecase
}

// NewUserUsecase membuat instance UserUsecase baru
func NewUserUsecase(ur repository.UserRepository, lu *LedgerUsecase) *UserUsecase {
	return &UserUsecase{userRepo: ur, LedgerUsecase: lu}
}

type RegisterUserInput struct {
	Email    string
	Password string
}

type LoginUserInput struct {
	Email    string
	Password string
}

type UpdateProfileInput struct {
	UserID            string
	DisplayName       *string
	Description       *string
	ProfilePictureURL *string
}

// Register adalah metode untuk mendaftarkan pengguna baru
func (uc *UserUsecase) Register(ctx context.Context, input RegisterUserInput) (*domain.User, error) {
	// 1. Validasi: Periksa apakah email sudah ada
	existingUser, _ := uc.userRepo.FindByEmail(ctx, input.Email)
	if existingUser != nil {
		return nil, errors.New("email already exists")
	}

	// 2. Keamanan: Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	// 3. Buat entitas domain
	// Buat display name default dari email
	emailParts := strings.Split(input.Email, "@")
	defaultDisplayName := emailParts[0]

	user := &domain.User{
		ID:          uuid.NewString(),
		Email:       input.Email,
		Password:    string(hashedPassword),
		Role:        "creator",
		DisplayName: &defaultDisplayName, // <-- Perbaikan ada di sini
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	// 4. Simpan ke database melalui repository
	if err := uc.userRepo.Save(ctx, user); err != nil {
		return nil, err
	}

	// BUAT WALLET UNTUK USER BARU
	if err := uc.LedgerUsecase.CreateWalletForUser(ctx, user); err != nil {
		log.Printf("Failed to create wallet for user %s: %v", user.ID, err)
	}

	return user, nil
}

// Login
func (uc *UserUsecase) Login(ctx context.Context, input LoginUserInput) (string, error) {
	// 1. Cari pengguna berdasarkan email
	user, err := uc.userRepo.FindByEmail(ctx, input.Email)
	if err != nil {
		return "", errors.New("invalid email or password")
	}

	// 2. Bandingkan password yang di-hash
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password))
	if err != nil {
		return "", errors.New("invalid email or password")
	}

	// 3. Buat token JWT
	expiryHours, _ := strconv.Atoi(os.Getenv("JWT_EXPIRY_HOURS"))
	claims := jwt.MapClaims{
		"sub":  user.ID, // Subject (user ID)
		"role": user.Role,
		"exp":  time.Now().Add(time.Hour * time.Duration(expiryHours)).Unix(), // Expiration time
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(os.Getenv("JWT_SECRET")))
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

func (uc *UserUsecase) GetProfile(ctx context.Context, userID string) (*domain.User, error) {
	return uc.userRepo.FindByID(ctx, userID)
}

// update profile user
func (uc *UserUsecase) UpdateProfile(ctx context.Context, input UpdateProfileInput) (*domain.User, error) {
	// 1. Ambil data pengguna saat ini
	user, err := uc.userRepo.FindByID(ctx, input.UserID)
	if err != nil {
		return nil, errors.New("user not found")
	}

	// 2. Update field jika ada nilai baru yang diberikan
	if input.DisplayName != nil {
		user.DisplayName = input.DisplayName
	}
	if input.Description != nil {
		user.Description = input.Description
	}

	if input.ProfilePictureURL != nil {
		user.ProfilePictureURL = input.ProfilePictureURL
	}

	user.UpdatedAt = time.Now()

	// 3. Simpan perubahan ke database
	if err := uc.userRepo.Update(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

func (uc *UserUsecase) GetCreatorProfileByDisplayName(ctx context.Context, displayName string) (*domain.User, error) {
	user, err := uc.userRepo.FindByDisplayName(ctx, displayName)
	if err != nil {
		return nil, errors.New("creator not found")
	}
	return user, nil
}

func (uc *UserUsecase) GetAllCreators(ctx context.Context) ([]domain.User, error) {
	return uc.userRepo.FindAll(ctx)
}
