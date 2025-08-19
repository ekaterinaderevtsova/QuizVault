package domain

import "github.com/google/uuid"

type AccessType string

const (
	Owner  AccessType = "owner"
	Editor AccessType = "editor"
	Viewer AccessType = "viewer"
)

type Participant struct {
	//	ClassroomUUID uuid.UUID
	UUID       uuid.UUID
	Name       string
	AccessType AccessType
}

type AddParticipantParams struct {
	ClassroomUUID   uuid.UUID
	ParticipantUUID uuid.UUID
	AccessType      AccessType
}

type AddedParticipant struct {
	ClassroomUUID    uuid.UUID
	ParticipantUUID  uuid.UUID
	AccessType       AccessType
	ParticipantCount int
}

type GetClassroomParticipantsPayload struct {
	UserUUID      uuid.UUID
	ClassroomUUID uuid.UUID
}

type GetParticipantParams struct {
	UUID       uuid.UUID
	Name       string
	AccessType AccessType
}

type GetInviteeParams struct {
	UUID           uuid.UUID
	Name           string
	AccessType     AccessType
	InvitationUUID uuid.UUID
}

type UpdateParticipantParams struct {
	UserUUID        uuid.UUID
	ClassroomUUID   uuid.UUID
	ParticipantUUID uuid.UUID
	AccessType      AccessType
}

type DeleteParticipantParams struct {
	UserUUID        uuid.UUID
	ClassroomUUID   uuid.UUID
	ParticipantUUID uuid.UUID
}

type LeaveClassroomParams struct {
	UserUUID      uuid.UUID
	ClassroomUUID uuid.UUID
}
