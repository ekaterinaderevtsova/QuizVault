package grpcclient

import (
	classroomPB "telegram-bot/pkg/api/classroom/gen"
	userPB "telegram-bot/pkg/api/user/gen"
)

type GRPCClient struct {
	UserServiceClient      *UserServiceClient
	ClassroomServiceClient *ClassroomServiceClient
}

func NewGRPCClient(classroomClient classroomPB.ClassroomServiceClient, userClient userPB.UserServiceClient) *GRPCClient {
	return &GRPCClient{
		UserServiceClient:      NewUserServiceClient(userClient),
		ClassroomServiceClient: NewClassroomServiceClient(classroomClient),
	}
}
