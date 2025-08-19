package converter

import (
	"classroom/internal/domain"
	"classroom/internal/transport/http/dto"

	"github.com/google/uuid"
)

func ToCreateClassroomInvitationPayloadFromHandler(handlerPayload *dto.CreateClassroomInvitationPayload, senderUUID, classroomUUID uuid.UUID) *domain.CreateClassroomInvitationPayload {
	return &domain.CreateClassroomInvitationPayload{
		ClassroomUUID: classroomUUID,
		SenderUUID:    senderUUID,
		ReceiverName:  handlerPayload.ReceiverName,
		AccessType:    domain.AccessType(handlerPayload.AccessType),
	}
}

func ToClassroomInvitation(classroomUUID, senderUUID, receiverUUID uuid.UUID, accessType domain.AccessType) *domain.ClassroomInvitation {
	return &domain.ClassroomInvitation{
		ClassroomUUID: classroomUUID,
		SenderUUID:    senderUUID,
		ReceiverUUID:  receiverUUID,
		AccessType:    accessType,
	}
}

func ToInvitee(uuid, invitationUUID uuid.UUID, name string, accessType domain.AccessType) *domain.Invitee {
	return &domain.Invitee{
		UUID:           uuid,
		Name:           name,
		AccessType:     accessType,
		InvitationUUID: invitationUUID,
	}
}

func ToDeleteClassroomInvitationPayloadFromHandler(userUUID, classroomUUID, invitationUUID uuid.UUID) *domain.DeleteClassroomInvitationPayload {
	return &domain.DeleteClassroomInvitationPayload{
		ClassroomUUID:  classroomUUID,
		UserUUID:       userUUID,
		InvitationUUID: invitationUUID,
	}
}

func ToCreateInvitationResponseFromService(invitee *domain.Invitee) *dto.Invitee {
	return &dto.Invitee{
		UUID:           invitee.UUID.String(),
		Name:           invitee.Name,
		AccessType:     string(invitee.AccessType),
		InvitationUUID: invitee.InvitationUUID.String(),
	}
}

func ToGetAllInviteesReponseFromService(domainInvitees []domain.GetInviteeParams) *dto.GetAllInviteesResponse {
	invitees := make([]dto.Invitee, 0, len(domainInvitees))
	for _, domainInvitee := range domainInvitees {
		invitees = append(invitees, dto.Invitee{
			UUID:           domainInvitee.UUID.String(),
			Name:           domainInvitee.Name,
			AccessType:     string(domainInvitee.AccessType),
			InvitationUUID: domainInvitee.InvitationUUID.String(),
		})
	}
	return &dto.GetAllInviteesResponse{
		Invitees: invitees,
	}
}

// func ToCreatedClassroomInvitation(invitationUUID, senderUUID, receiverUUID uuid.UUID, classroomName string) *domain.CreatedClassroomInvitation {
// 	return &domain.CreatedClassroomInvitation{
// 		InvitationUUID: invitationUUID,
// 		SenderUUID:     senderUUID,
// 		ReceiverUUID:   receiverUUID,
// 		ClassroomName:  classroomName,
// 	}
// }
