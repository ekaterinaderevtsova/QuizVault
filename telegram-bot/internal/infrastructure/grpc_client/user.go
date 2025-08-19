package grpcclient

import (
	"context"
	"telegram-bot/internal/domain"
	pb "telegram-bot/pkg/api/user/gen"

	"github.com/google/uuid"
)

type UserServiceClient struct {
	client pb.UserServiceClient
}

func NewUserServiceClient(client pb.UserServiceClient) *UserServiceClient {
	return &UserServiceClient{client: client}
}

func (c *UserServiceClient) CreateUser(ctx context.Context, telegramID int64, name string) error {
	in := &pb.CreateUserRequest{
		Name:       name,
		TelegramId: telegramID,
	}
	_, err := c.client.CreateUser(ctx, in)
	if err != nil {
		return err
	}
	return nil
}

func (c *UserServiceClient) GetUserByUUID(ctx context.Context, userUUID uuid.UUID) (*domain.User, error) {
	in := &pb.GetUserByUUIDRequest{
		Uuid: userUUID.String(),
	}

	res, err := c.client.GetUserByUUID(ctx, in)
	if err != nil {
		return nil, err
	}

	parsedUUID, err := uuid.Parse(res.Uuid)
	if err != nil {
		return nil, err
	}

	user := &domain.User{
		UUID:       parsedUUID,
		Name:       res.Name,
		TelegramID: res.TelegramId,
	}

	return user, nil
}

func (c *UserServiceClient) GetUserByName(ctx context.Context, name string) (*domain.User, error) {
	in := &pb.GetUserByNameRequest{
		Name: name,
	}

	res, err := c.client.GetUserByName(ctx, in)
	if err != nil {
		return nil, err
	}

	parsedUUID, err := uuid.Parse(res.Uuid)
	if err != nil {
		return nil, err
	}

	user := &domain.User{
		UUID:       parsedUUID,
		Name:       res.Name,
		TelegramID: res.TelegramId,
	}

	return user, nil
}
