package sender

import (
	invitation "telegram-bot/internal/infrastructure/publisher/invitation"

	"gopkg.in/telebot.v4"
)

type Publisher struct {
	InvitationPublisher *invitation.TelegramBotPublisher
}

func NewTelegramPublisher(bot *telebot.Bot) *Publisher {
	return &Publisher{
		InvitationPublisher: invitation.NewTelegramBotPublisher(bot),
	}
}
