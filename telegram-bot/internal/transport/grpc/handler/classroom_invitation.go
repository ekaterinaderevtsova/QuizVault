package handler

import (
	"context"
	"log/slog"

	"telegram-bot/internal/domain"
	converter "telegram-bot/internal/transport/grpc/converter"
	pb "telegram-bot/pkg/api/telegrambot/gen"

	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/emptypb"
)

type IClassroomInvitationService interface {
	SendClassroomInvitation(params *domain.CreateClassroomInvitationMessage) (*domain.InvitationMessage, error)
	DeleteClassroomInvitation(telegramChatID, telegramMessageID int64) error
}

type ClassroomInvitationHandler struct {
	pb.UnimplementedTelegramBotServiceServer
	classroomInvitationService IClassroomInvitationService
}

func NewTelegramBotHandler(classroomInvitationService IClassroomInvitationService) *ClassroomInvitationHandler {
	return &ClassroomInvitationHandler{
		classroomInvitationService: classroomInvitationService,
	}
}

// TODO: Узнать как обращаться, через геттеры или просто к полям
func (h *ClassroomInvitationHandler) CreateClassroomInvitation(ctx context.Context, req *pb.CreateClassroomInvitationRequest) (*pb.CreateClassroomInvitationResponse, error) {
	invitationUUID, err := uuid.Parse(req.InvitationUuid)
	if err != nil {
		// TODO: add log
		return nil, err
	}

	invitationMessage, err := h.classroomInvitationService.SendClassroomInvitation(converter.ToCreateClassroomInvitationMessage(invitationUUID, req))
	if err != nil {
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to create classroom invitation", "error", err.Error())
		return nil, err
	}

	return &pb.CreateClassroomInvitationResponse{
		MessageId: int64(invitationMessage.MessageID),
		ChatId:    invitationMessage.ChatID,
	}, nil
}

func (h *ClassroomInvitationHandler) DeleteClassroomInvitation(ctx context.Context, req *pb.DeleteClassroomInvitationRequest) (*emptypb.Empty, error) {
	err := h.classroomInvitationService.DeleteClassroomInvitation(req.ChatId, req.MessageId)
	if err != nil {
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to delete classroom invitation", "error", err.Error())
		return nil, err
	}
	return &emptypb.Empty{}, nil
}
