package grpcclient

import (
	telegramBotPB "classroom/pkg/api/telegrambot/gen"
	userPB "classroom/pkg/api/user/gen"
)

type GRPCClient struct {
	UserServiceClient        *UserServiceClient
	TelegramBotServiceClient *TelegramBotServiceClient
}

func NewGRPCClient(telegramBotClient telegramBotPB.TelegramBotServiceClient, userClient userPB.UserServiceClient) *GRPCClient {
	return &GRPCClient{
		UserServiceClient:        NewUserServiceClient(userClient),
		TelegramBotServiceClient: NewTelegramBotServiceClient(telegramBotClient),
	}
}
