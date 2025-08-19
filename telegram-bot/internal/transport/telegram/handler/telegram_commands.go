package handler

import "gopkg.in/telebot.v4"

func (th *TelegramHandler) SetCommands(bot *telebot.Bot) {
	bot.Handle("/start", th.userHandler.HandleStartCommand)
}
