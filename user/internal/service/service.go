package service

import (
	"user/internal/config"
	"user/internal/infrastructure/repository"
)

type Service struct {
	AuthService *AuthService
	UserService *UserService
}

func NewService(repository *repository.Repository, config *config.Config) *Service {
	return &Service{
		AuthService: NewAuthService(repository.UserRepository, config),
		UserService: NewUserService(repository.UserRepository),
	}
}
