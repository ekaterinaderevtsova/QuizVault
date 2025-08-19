package service

import (
	"context"
	"fmt"
	"time"
	"user/internal/config"
	"user/internal/domain"
	"user/pkg/auth"

	initdata "github.com/telegram-mini-apps/init-data-golang"
)

type AuthService struct {
	userRepository IUserRepository
	config         *config.Config
}

func NewAuthService(userRepository IUserRepository, config *config.Config) *AuthService {
	return &AuthService{userRepository, config}
}

// const refreshExpIn = 168 * time.Hour
const accessExpIn = 30 * time.Minute
const expIn = 24 * time.Hour

func (s *AuthService) TelegramAuth(ctx context.Context, telegramAuthData *domain.TelegramAuthData) (*domain.AuthResponse, error) {

	if err := initdata.Validate(telegramAuthData.InitData, s.config.TelegramBotToken, expIn); err != nil {
		return nil, err
	}

	user, err := s.userRepository.GetUserByTelegramID(ctx, telegramAuthData.TelegramID)
	if err != nil {
		return nil, err
	}

	if user.Name != telegramAuthData.Name {
		_, err := s.userRepository.UpdateUserName(ctx, user.UUID, telegramAuthData.Name)
		if err != nil {
			return nil, err
		}
	}

	accessToken, err := auth.GenerateToken(user.UUID, s.config.JWTAccessSecret, accessExpIn)
	if err != nil {
		return nil, err
	}

	return &domain.AuthResponse{
		AccessToken: accessToken,
	}, nil
}

const TestUserTelegramID int64 = 625034947

func (s *AuthService) LocalAuth(ctx context.Context) (*domain.AuthResponse, error) {
	var (
		user *domain.User
		err  error
	)

	user, err = s.userRepository.GetUserByTelegramID(ctx, TestUserTelegramID)
	if err != nil {
		fmt.Println(domain.GetErrorType(err))
		if domain.GetErrorType(err) == domain.NotFound {
			user, err = s.userRepository.CreateUser(ctx, TestUserTelegramID, "Test User")
			if err != nil {
				return nil, err
			}
		} else {
			return nil, err
		}
	}

	accessToken, err := auth.GenerateToken(user.UUID, s.config.JWTAccessSecret, accessExpIn)
	if err != nil {
		return nil, err
	}

	return &domain.AuthResponse{
		AccessToken: accessToken,
	}, nil
}
