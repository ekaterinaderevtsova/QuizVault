package handler

import (
	"user/internal/config"
	"user/internal/service"
)

type HTTPHandler struct {
	AuthHandler   *AuthHandler
	HealthHandler *HealthHandler
}

func NewHTTPHandler(service *service.Service, config *config.Config) *HTTPHandler {
	return &HTTPHandler{
		AuthHandler:   NewAuthHandler(service.AuthService, service.UserService, config.JWTAccessSecret),
		HealthHandler: NewHealthHandler(),
	}
}
