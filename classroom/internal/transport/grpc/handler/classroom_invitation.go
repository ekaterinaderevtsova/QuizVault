package handler

import (
	"classroom/internal/domain"
	"context"
	"log/slog"

	pb "classroom/pkg/api/classroom/gen"

	"github.com/google/uuid"
)

type IClassroomInvitationService interface {
	HandleInvitationAnswer(ctx context.Context, invitationAnswer *domain.ClassroomInvitationAnswer) (string, error)
}

type ClassroomInvitationHandler struct {
	pb.UnimplementedClassroomServiceServer
	classroomInvitationService IClassroomInvitationService
}

func NewClassroomInvitationHandler(classroomInvitationService IClassroomInvitationService) *ClassroomInvitationHandler {
	return &ClassroomInvitationHandler{
		classroomInvitationService: classroomInvitationService,
	}
}

func (h *ClassroomInvitationHandler) HandleInvitationAnswer(ctx context.Context, req *pb.HandleInvitationAnswerRequest) (*pb.HandleInvitationAnswerResponse, error) {
	invitationUUID, err := uuid.Parse(req.InvitationUuid)
	if err != nil {
		return nil, err
	}
	invitationAnswer := &domain.ClassroomInvitationAnswer{
		InvitationUUID: invitationUUID,
		IsAccepted:     req.IsAccepted,
	}
	classroomName, err := h.classroomInvitationService.HandleInvitationAnswer(ctx, invitationAnswer)
	if err != nil {
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to delete classroom invitation", "error", err.Error())
		return nil, err
	}
	return &pb.HandleInvitationAnswerResponse{
		ClassroomName: classroomName,
	}, nil
}
