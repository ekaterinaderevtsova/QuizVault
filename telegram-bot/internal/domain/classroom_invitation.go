package domain

import "github.com/google/uuid"

type CreateClassroomInvitationMessage struct {
	InvitationUUID uuid.UUID `json:"invitationUuid"`
	Sender         *User     `json:"senderUuid"`
	Receiver       *User     `json:"receiverUuid"`
	ClassroomName  string    `json:"classroomName"`
}

type DeleteClassroomInvitationMessage struct {
	InvitationUUID uuid.UUID `json:"invitationUuid"`
}

type ClassroomInvitationTelegramMessage struct {
	InvitationUUID    uuid.UUID `json:"invitationUuid"`
	ClassroomName     string    `json:"classroomName"`
	TelegramChatID    int64     `json:"telegramChatId"`
	TelegramMessageID int       `json:"telegramMessageId"`
}

type ClassroomInvitationAnswer struct {
	InvitationUUID uuid.UUID `json:"invitationUuid"`
	IsAccepted     bool      `json:"isAccepted"`
}
