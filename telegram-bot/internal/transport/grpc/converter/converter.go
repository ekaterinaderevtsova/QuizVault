package converter

import (
	"telegram-bot/internal/domain"
	pb "telegram-bot/pkg/api/telegrambot/gen"

	"github.com/google/uuid"
)

func ToCreateClassroomInvitationMessage(invitationUUID uuid.UUID, req *pb.CreateClassroomInvitationRequest) *domain.CreateClassroomInvitationMessage {
	receiver := &domain.User{
		TelegramID: req.Receiver.TelegramId,
		Name:       req.Receiver.Name,
	}
	sender := &domain.User{
		TelegramID: req.Sender.TelegramId,
		Name:       req.Sender.Name,
	}
	return &domain.CreateClassroomInvitationMessage{
		InvitationUUID: invitationUUID,
		Sender:         sender,
		Receiver:       receiver,
		ClassroomName:  req.ClassroomName,
	}
}
