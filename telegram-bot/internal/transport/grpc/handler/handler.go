package handler

import "telegram-bot/internal/service"

type GRPCHandler struct {
	telegramBotHandler *ClassroomInvitationHandler
}

func NewGRPCHandler(service *service.Service) *GRPCHandler {
	return &GRPCHandler{
		telegramBotHandler: NewTelegramBotHandler(service.ClassroomInvitationService),
	}
}
