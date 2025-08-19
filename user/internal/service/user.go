package service

import (
	"context"
	"user/internal/domain"

	"github.com/google/uuid"
)

type IUserRepository interface {
	CreateUser(ctx context.Context, telegramID int64, name string) (*domain.User, error)
	GetUserByUUID(ctx context.Context, uuid uuid.UUID) (*domain.User, error)
	GetUserByName(ctx context.Context, name string) (*domain.User, error)
	GetUserByTelegramID(ctx context.Context, telegramID int64) (*domain.User, error)
	UpdateUserName(ctx context.Context, userUUID uuid.UUID, newName string) (*domain.User, error)
}

type UserService struct {
	userRepository IUserRepository
}

func NewUserService(userRepository IUserRepository) *UserService {
	return &UserService{userRepository}
}

func (us *UserService) CreateUser(ctx context.Context, telegramID int64, name string) error {
	_, err := us.userRepository.CreateUser(ctx, telegramID, name)
	if err != nil {
		return err
	}
	return nil
}

func (s *UserService) GetUserByUUID(ctx context.Context, uuid uuid.UUID) (*domain.User, error) {
	user, err := s.userRepository.GetUserByUUID(ctx, uuid)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (s *UserService) GetUserByName(ctx context.Context, name string) (*domain.User, error) {
	user, err := s.userRepository.GetUserByName(ctx, name)
	if err != nil {
		return nil, err
	}
	return user, nil
}
