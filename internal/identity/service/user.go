package service

import (
	"context"
	"strings"
	"time"

	"github.com/LucasLCabral/morango-bank/internal/identity/domain"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type DefaultUserService struct {
	userRepository UserRepository
}

func NewUserService(userRepository UserRepository) *DefaultUserService {
	return &DefaultUserService{userRepository: userRepository}
}

func (s *DefaultUserService) CreateUser(ctx context.Context, user domain.CreateUserInput) error {
	validator := validator.New()
	if err := validator.Struct(user); err != nil {
		return err
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	userEntity := &domain.User{
		ID:        uuid.New(),
		DocNumber: strings.TrimSpace(user.DocNumber),
		Name:      strings.TrimSpace(user.Name),
		Email:     strings.ToLower(strings.TrimSpace(user.Email)),
		Password:  string(hashedPassword),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}

	return s.userRepository.Insert(ctx, userEntity)
}

func (s *DefaultUserService) GetUserByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	if id == uuid.Nil {
		return nil, domain.ErrInvalidUserID
	}

	return s.userRepository.FindByID(ctx, id)
}

func (s *DefaultUserService) GetUserByEmail(ctx context.Context, email string) (*domain.User, error) {
	email = strings.TrimSpace(strings.ToLower(email))
	if email == "" {
		return nil, domain.ErrInvalidEmail
	}

	return s.userRepository.FindByEmail(ctx, email)
}

func (s *DefaultUserService) UpdateUser(ctx context.Context, id uuid.UUID, user domain.UpdateUserInput) error {
	if id == uuid.Nil {
		return domain.ErrInvalidUserID
	}

	validator := validator.New()
	if err := validator.Struct(user); err != nil {
		return err
	}

	existing, err := s.userRepository.FindByID(ctx, id)
	if err != nil {
		return err
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	userEntity := &domain.User{
		ID:        id,
		DocNumber: existing.DocNumber,
		Name:      strings.TrimSpace(user.Name),
		Email:     strings.ToLower(strings.TrimSpace(user.Email)),
		Password:  string(hashedPassword),
		CreatedAt: existing.CreatedAt,
		UpdatedAt: time.Now().UTC(),
	}

	return s.userRepository.Update(ctx, userEntity)
}

func (s *DefaultUserService) DeleteUser(ctx context.Context, id uuid.UUID) error {
	if id == uuid.Nil {
		return domain.ErrInvalidUserID
	}

	return s.userRepository.Delete(ctx, id)
}
