package dto

import "github.com/google/uuid"

type GetAllParticipantsResponse struct {
	Participants []Participant `json:"participants" validate:"required"`
}

type GetAllParticipantsAndInviteesResponse struct {
	Participants []Participant `json:"participants" validate:"required"`
	Invitees     []Invitee     `json:"invitees" validate:"required"`
}

type Participant struct {
	UUID       uuid.UUID `json:"uuid" validate:"required"`
	Name       string    `json:"name" validate:"required"`
	AccessType string    `json:"accessType" validate:"required"`
}

type UpdateParticipantPayload struct {
	AccessType *string `json:"accessType" validate:"required"`
}
