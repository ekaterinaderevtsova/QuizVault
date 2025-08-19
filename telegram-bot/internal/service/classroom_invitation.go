package service

import (
	"context"
	"log/slog"
	"telegram-bot/internal/domain"

	"github.com/google/uuid"
)

type IClassroomServiceClient interface {
	HandleInvitationAnswerRequest(ctx context.Context, invitationAnswer *domain.ClassroomInvitationAnswer) (string, error)
}

type IInvitationPublisher interface {
	SendClassroomInvitation(params *domain.CreateClassroomInvitationMessage) (*domain.InvitationMessage, error)
	DeleteMessage(chatID, messageID int64) error
}

type IClassroomInvitationRepository interface {
	CreateClassroomInvitationTelegramMessage(ctx context.Context, invitationUUID uuid.UUID, classroomName string, telegramChatID int64, telegramMessageID int) (*domain.ClassroomInvitationTelegramMessage, error)
	DeleteClassroomInvitationTelegramMessage(ctx context.Context, invitationUUID uuid.UUID) (*domain.ClassroomInvitationTelegramMessage, error)
}

type ClassroomInvitationService struct {
	invitationPublisher    IInvitationPublisher
	classroomServiceClient IClassroomServiceClient
}

func NewClassroomInvitationService(invitationSender IInvitationPublisher, classroomServiceClient IClassroomServiceClient) *ClassroomInvitationService {
	return &ClassroomInvitationService{
		invitationPublisher:    invitationSender,
		classroomServiceClient: classroomServiceClient,
	}
}

func (s *ClassroomInvitationService) SendClassroomInvitation(params *domain.CreateClassroomInvitationMessage) (*domain.InvitationMessage, error) {
	return s.invitationPublisher.SendClassroomInvitation(params)
}

func (s *ClassroomInvitationService) SendInvitationAnswer(ctx context.Context, invitationAnswer *domain.ClassroomInvitationAnswer) (string, error) {
	classroomName, err := s.classroomServiceClient.HandleInvitationAnswerRequest(ctx, invitationAnswer)
	if err != nil {
		return "", err
	}
	return classroomName, nil
}

func (s *ClassroomInvitationService) DeleteClassroomInvitation(telegramChatID, telegramMessageID int64) error {
	err := s.invitationPublisher.DeleteMessage(telegramChatID, telegramMessageID)
	if err != nil {
		slog.Info("failed to delete telegram message", "error", err, "chatID", telegramChatID, "messageID", telegramMessageID)
		return err
	}
	return nil
}
