package handler

import (
	"context"
	"log/slog"

	"gopkg.in/telebot.v4"
)

type IUserService interface {
	CreateUser(ctx context.Context, telegramID int64, name string) error
}

type UserHandler struct {
	userService IUserService
	webAppURL   string
}

func NewUserHandler(userService IUserService, webAppURL string) *UserHandler {
	return &UserHandler{userService, webAppURL}
}

func (uh *UserHandler) HandleStartCommand(c telebot.Context) error {
	telegramUser := c.Sender()
	if telegramUser.Username == "" {
		slog.Error("Failed to handle /start command", "telegramID", telegramUser.ID)
		return c.Send(
			"Hello! 👋\n\n" +
				"It looks like you don't have a Telegram username set up. " +
				"To register in our service, you need to create a username in your Telegram settings.\n\n" +
				"Here's how to do it:\n" +
				"1. Open Telegram Settings\n" +
				"2. Go to \"Profile\"\n" +
				"3. Tap \"@Username\"\n" +
				"4. Choose and save a unique username\n\n" +
				"Once done, just send '/start' again! 😊",
		)
	}

	err := uh.userService.CreateUser(context.Background(), telegramUser.ID, telegramUser.Username)
	if err != nil {
		slog.Error("Failed to handle /start command", "error", err.Error(), "telegramID", telegramUser.ID)
		return err
	}

	webAppButton := telebot.WebApp{URL: uh.webAppURL}
	btn := telebot.InlineButton{
		Text:   "Open the mini-app",
		WebApp: &webAppButton,
	}

	markup := &telebot.ReplyMarkup{}
	markup.InlineKeyboard = [][]telebot.InlineButton{
		{btn},
	}

	return c.Send("Welcome! Click the button below to open the mini-app.", markup)
}
