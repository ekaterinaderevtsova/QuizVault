package domain

import (
	"github.com/google/uuid"
)

type ClassroomInvitation struct {
	ClassroomUUID     uuid.UUID
	SenderUUID        uuid.UUID
	ReceiverUUID      uuid.UUID
	AccessType        AccessType
	TelegramChatID    int64 `json:"telegramChatId"`
	TelegramMessageID int64 `json:"telegramMessageId"`
}

type CreateClassroomInvitationPayload struct {
	ClassroomUUID uuid.UUID
	SenderUUID    uuid.UUID
	ReceiverName  string
	AccessType    AccessType
}

type CreatedClassroomInvitation struct {
	InvitationUUID uuid.UUID `json:"invitationUuid"`
	SenderUUID     uuid.UUID `json:"senderUuid"`
	ReceiverUUID   uuid.UUID `json:"receiverUuid"`
	ClassroomName  string    `json:"classroomName"`
}

type Invitee struct {
	UUID           uuid.UUID
	Name           string
	AccessType     AccessType
	InvitationUUID uuid.UUID
}

type ClassroomInvitationAnswer struct {
	InvitationUUID uuid.UUID `json:"invitationUuid"`
	IsAccepted     bool      `json:"isAccepted"`
}

type DeleteClassroomInvitationPayload struct {
	UserUUID       uuid.UUID
	ClassroomUUID  uuid.UUID
	InvitationUUID uuid.UUID
}

type DeletedClassroomInvitation struct {
	InvitationUUID uuid.UUID `json:"invitationUuid"`
}
