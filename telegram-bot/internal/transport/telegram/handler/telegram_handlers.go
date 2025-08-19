package handler

import (
	"gopkg.in/telebot.v4"
)

func (th *TelegramHandler) SetHandlers(bot *telebot.Bot) {
	bot.Handle(&telebot.InlineButton{Unique: "accept_invitation"}, th.classroomInvitationHandler.AcceptInvitation)
	bot.Handle(&telebot.InlineButton{Unique: "decline_invitation"}, th.classroomInvitationHandler.DeclineInvitation)
}
