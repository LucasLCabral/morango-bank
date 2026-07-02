package service

import (
	"context"

	"github.com/LucasLCabral/morango-bank/internal/identity/domain"
	"github.com/google/uuid"
)

type UserService interface {
	CreateUser(ctx context.Context, user domain.CreateUserInput) error
	GetUserByID(ctx context.Context, id uuid.UUID) (*domain.User, error)
	GetUserByEmail(ctx context.Context, email string) (*domain.User, error)
	UpdateUser(ctx context.Context, id uuid.UUID, user domain.UpdateUserInput) error
	DeleteUser(ctx context.Context, id uuid.UUID) error
}

type UserRepository interface {
	Insert(ctx context.Context, user *domain.User) error
	FindByID(ctx context.Context, id uuid.UUID) (*domain.User, error)
	FindByEmail(ctx context.Context, email string) (*domain.User, error)
	Update(ctx context.Context, user *domain.User) error
	Delete(ctx context.Context, id uuid.UUID) error
}
