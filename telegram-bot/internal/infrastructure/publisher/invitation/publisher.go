package sender

import (
	"fmt"
	"telegram-bot/internal/domain"

	"gopkg.in/telebot.v4"
)

type TelegramBotPublisher struct {
	bot *telebot.Bot
}

func NewTelegramBotPublisher(bot *telebot.Bot) *TelegramBotPublisher {
	return &TelegramBotPublisher{bot}
}

func (s *TelegramBotPublisher) SendClassroomInvitation(params *domain.CreateClassroomInvitationMessage) (*domain.InvitationMessage, error) {
	receiverChat, err := s.bot.ChatByID(params.Receiver.TelegramID)
	if err != nil {
		return nil, fmt.Errorf("unable to find the student by telegram id: %d\n, error: %v", params.Receiver.TelegramID, err)
	}

	acceptBtn := telebot.InlineButton{
		Unique: "accept_invitation",
		Text:   "Accept",
		Data:   params.InvitationUUID.String(),
	}
	declineBtn := telebot.InlineButton{
		Unique: "decline_invitation",
		Text:   "Decline",
		Data:   params.InvitationUUID.String(),
	}

	markup := &telebot.ReplyMarkup{}
	markup.InlineKeyboard = [][]telebot.InlineButton{
		{acceptBtn, declineBtn},
	}

	message := fmt.Sprintf("Hello @%s, you have received an invitation to the classroom %s from @%s. Please choose an action:",
		receiverChat.Username, params.ClassroomName, params.Sender.Name)

	sentMessage, err := s.bot.Send(receiverChat, message, markup)
	if err != nil {
		return nil, fmt.Errorf("failed to send the invitation %s to @%s: %v", params.InvitationUUID.String(), receiverChat.Username, err)
	}

	return &domain.InvitationMessage{
		ChatID:    sentMessage.Chat.ID,
		MessageID: int64(sentMessage.ID),
	}, nil
}

func (s *TelegramBotPublisher) DeleteMessage(chatID, messageID int64) error {
	err := s.bot.Delete(&telebot.Message{
		Chat: &telebot.Chat{ID: chatID},
		ID:   int(messageID),
	})
	if err != nil {
		return fmt.Errorf("failed to delete message with ID %d: %v", messageID, err)
	}
	return nil
}
