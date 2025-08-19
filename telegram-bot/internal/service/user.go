package service

import (
	"context"
	"telegram-bot/internal/domain"
)

type IUserServiceClient interface {
	CreateUser(ctx context.Context, telegramID int64, name string) error
	GetUserByName(ctx context.Context, name string) (*domain.User, error)
}

type UserService struct {
	userServiceClient IUserServiceClient
}

func NewUserService(userServiceClient IUserServiceClient) *UserService {
	return &UserService{userServiceClient: userServiceClient}
}

func (s *UserService) CreateUser(ctx context.Context, telegramID int64, name string) error {
	return s.userServiceClient.CreateUser(ctx, telegramID, name)
}
