package service

import (
	grpcclient "telegram-bot/internal/infrastructure/grpc_client"
	publisher "telegram-bot/internal/infrastructure/publisher"
)

type Service struct {
	ClassroomInvitationService *ClassroomInvitationService
	UserService                *UserService
}

func NewService(publisher *publisher.Publisher, gRPCClient *grpcclient.GRPCClient) *Service {
	return &Service{
		ClassroomInvitationService: NewClassroomInvitationService(publisher.InvitationPublisher, gRPCClient.ClassroomServiceClient),
		UserService:                NewUserService(gRPCClient.UserServiceClient),
	}
}
