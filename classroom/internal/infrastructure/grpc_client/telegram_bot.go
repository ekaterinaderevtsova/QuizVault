package grpcclient

import (
	"classroom/internal/domain"
	pb "classroom/pkg/api/telegrambot/gen"
	"context"
)

type TelegramBotServiceClient struct {
	client pb.TelegramBotServiceClient
}

func NewTelegramBotServiceClient(client pb.TelegramBotServiceClient) *TelegramBotServiceClient {
	return &TelegramBotServiceClient{client: client}
}

func (c *TelegramBotServiceClient) CreateClassroomInvitation(ctx context.Context, payload *domain.InvitationMessagePayload) (*domain.InvitationMessage, error) {
	req := &pb.CreateClassroomInvitationRequest{
		InvitationUuid: payload.InvitationUUID.String(),
		Sender: &pb.User{
			TelegramId: payload.Sender.TelegramID,
			Name:       payload.Sender.Name,
		},
		Receiver: &pb.User{
			TelegramId: payload.Receiver.TelegramID,
			Name:       payload.Receiver.Name,
		},
		ClassroomName: payload.ClassroomName,
	}

	// TODO: Непонятно в какой сервис идет запрос из метода
	res, err := c.client.CreateClassroomInvitation(ctx, req)
	if err != nil {
		return nil, err
	}

	return &domain.InvitationMessage{
		ChatID:    res.ChatId,
		MessageID: res.MessageId,
	}, nil
}

func (c *TelegramBotServiceClient) DeleteClassroomInvitation(ctx context.Context, payload *domain.InvitationMessage) error {
	req := &pb.DeleteClassroomInvitationRequest{
		MessageId: payload.MessageID,
		ChatId:    payload.ChatID,
	}
	// TODO: Непонятно в какой сервис идет запрос из метода
	_, err := c.client.DeleteClassroomInvitation(ctx, req)
	if err != nil {
		return err
	}
	return nil
}
