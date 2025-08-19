package handler

import (
	"telegram-bot/internal/config"
	"telegram-bot/internal/service"

	"gopkg.in/telebot.v4"
)

type TelegramHandler struct {
	userHandler                *UserHandler
	classroomInvitationHandler *ClassroomInvitationHandler
}

func NewTelegramHandler(bot *telebot.Bot, services *service.Service, config *config.Config) *TelegramHandler {
	return &TelegramHandler{
		userHandler:                NewUserHandler(services.UserService, config.WebAppURL),
		classroomInvitationHandler: NewClassroomInvitationHandler(services.ClassroomInvitationService, bot),
	}
}
