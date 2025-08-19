package handler

import "user/internal/service"

type GRPCHandler struct {
	userHandler *UserHandler
}

func NewGRPCHandler(service *service.Service) *GRPCHandler {
	return &GRPCHandler{
		userHandler: NewUserHandler(service.UserService),
	}
}
