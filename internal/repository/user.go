package repository

import (
	"context"
	"platform-donasi/backend/internal/domain"
)

type UserRepository interface {
	FindByEmail(ctx context.Context, email string) (*domain.User, error)
	Save(ctx context.Context, user *domain.User) error
	FindByID(ctx context.Context, id string) (*domain.User, error)
	Update(ctx context.Context, user *domain.User) error
	FindByDisplayName(ctx context.Context, displayName string) (*domain.User, error)
	FindAll(ctx context.Context) ([]domain.User, error) // <-- TAMBAHKAN INI
}
