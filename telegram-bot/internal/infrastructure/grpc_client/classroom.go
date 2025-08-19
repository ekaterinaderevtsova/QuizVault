package grpcclient

import (
	"context"
	"telegram-bot/internal/domain"
	pb "telegram-bot/pkg/api/classroom/gen"
)

type ClassroomServiceClient struct {
	client pb.ClassroomServiceClient
}

func NewClassroomServiceClient(client pb.ClassroomServiceClient) *ClassroomServiceClient {
	return &ClassroomServiceClient{client: client}
}

func (c *ClassroomServiceClient) HandleInvitationAnswerRequest(ctx context.Context, invitationAnswer *domain.ClassroomInvitationAnswer) (string, error) {
	req := &pb.HandleInvitationAnswerRequest{
		InvitationUuid: invitationAnswer.InvitationUUID.String(),
		IsAccepted:     invitationAnswer.IsAccepted,
	}
	res, err := c.client.HandleInvitationAnswer(ctx, req)
	if err != nil {
		return "", err
	}
	return res.ClassroomName, nil
}
