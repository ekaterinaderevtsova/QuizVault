package converter

import (
	"classroom/internal/domain"
	"classroom/internal/transport/http/dto"

	"github.com/google/uuid"
)

func ToGetClassroomParticipantsPayloadFromHandler(userUUID, classroomUUID uuid.UUID) *domain.GetClassroomParticipantsPayload {
	return &domain.GetClassroomParticipantsPayload{
		ClassroomUUID: classroomUUID,
		UserUUID:      userUUID,
	}
}

func ToGetAllParticipantsReponseFromService(domainParticipants []domain.GetParticipantParams) *dto.GetAllParticipantsResponse {
	participants := make([]dto.Participant, 0, len(domainParticipants))
	for _, domainParticipant := range domainParticipants {
		participants = append(participants, dto.Participant{
			UUID:       domainParticipant.UUID,
			Name:       domainParticipant.Name,
			AccessType: string(domainParticipant.AccessType),
		})
	}
	return &dto.GetAllParticipantsResponse{
		Participants: participants,
	}
}

func ToGetAllParticipantsAndInviteesReponseFromService(domainParticipants []domain.GetParticipantParams, domainInvitees []domain.GetInviteeParams) *dto.GetAllParticipantsAndInviteesResponse {
	participants := make([]dto.Participant, 0, len(domainParticipants))
	for _, domainParticipant := range domainParticipants {
		participants = append(participants, dto.Participant{
			UUID:       domainParticipant.UUID,
			Name:       domainParticipant.Name,
			AccessType: string(domainParticipant.AccessType),
		})
	}

	invitees := make([]dto.Invitee, 0, len(domainInvitees))
	for _, domainInvitee := range domainInvitees {
		invitees = append(invitees, dto.Invitee{
			UUID:           domainInvitee.UUID.String(),
			Name:           domainInvitee.Name,
			AccessType:     string(domainInvitee.AccessType),
			InvitationUUID: domainInvitee.InvitationUUID.String(),
		})
	}

	response := dto.GetAllParticipantsAndInviteesResponse{
		Participants: participants,
		Invitees:     invitees,
	}

	return &response
}

func ToUpdateParticipantResponseFromService(payload *domain.Participant) *dto.Participant {
	return &dto.Participant{
		UUID:       payload.UUID,
		Name:       payload.Name,
		AccessType: string(payload.AccessType),
	}
}

func ToAddParticipantParams(classroomUUID, participantUUID uuid.UUID, accessType domain.AccessType) *domain.AddParticipantParams {
	return &domain.AddParticipantParams{
		ClassroomUUID:   classroomUUID,
		ParticipantUUID: participantUUID,
		AccessType:      accessType,
	}
}

func ToUpdateParticipantPayloadFromHandler(payload *dto.UpdateParticipantPayload, userUUID, participantUUID, classroomUUID uuid.UUID) *domain.UpdateParticipantParams {
	return &domain.UpdateParticipantParams{
		UserUUID:        userUUID,
		ClassroomUUID:   classroomUUID,
		ParticipantUUID: participantUUID,
		AccessType:      domain.AccessType(*payload.AccessType),
	}
}

func ToDeleteParticipantPayloadFromHandler(userUUID, participantUUID, classroomUUID uuid.UUID) *domain.DeleteParticipantParams {
	return &domain.DeleteParticipantParams{
		UserUUID:        userUUID,
		ClassroomUUID:   classroomUUID,
		ParticipantUUID: participantUUID,
	}
}

func ToLeaveClassroomPayloadFromHandler(userUUID, classroomUUID uuid.UUID) *domain.LeaveClassroomParams {
	return &domain.LeaveClassroomParams{
		UserUUID:      userUUID,
		ClassroomUUID: classroomUUID,
	}
}
