package domain

import (
	"github.com/google/uuid"
)

type InvitationMessage struct {
	ChatID    int64
	MessageID int64
}

// TODO: refactor name
type InvitationMessagePayload struct {
	InvitationUUID uuid.UUID
	Sender         *User
	Receiver       *User
	ClassroomName  string
}
