package dto

type CreateClassroomInvitationPayload struct {
	ReceiverName string `json:"receiverName" validate:"required"`
	AccessType   string `json:"accessType" validate:"required"`
}

type DeleteClassroomInvitationPayload struct {
	InvitationUUID string `json:"invitationUuid" validate:"required"`
}

type Invitee struct {
	UUID           string `json:"uuid" validate:"required"`
	Name           string `json:"name" validate:"required"`
	AccessType     string `json:"accessType" validate:"required"`
	InvitationUUID string `json:"invitationUuid" validate:"required"`
}

type GetAllInviteesResponse struct {
	Invitees []Invitee `json:"participants" validate:"required"`
}
