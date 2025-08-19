package converter

import (
	"classroom/internal/domain"
	"classroom/internal/transport/http/dto"

	"github.com/google/uuid"
)

func ToClassroomForUser(classroomInfo *domain.Classroom, userInfo *domain.AddedParticipant) *domain.ClassroomForUser {
	return &domain.ClassroomForUser{
		UUID:             classroomInfo.UUID,
		Name:             classroomInfo.Name,
		Level:            classroomInfo.Level,
		UserAccessType:   userInfo.AccessType,
		ParticipantCount: userInfo.ParticipantCount,
		ModuleCount:      classroomInfo.ModuleCount,
	}
}

func ToGetAllClassroomsReponseFromService(domainClassroom []domain.ClassroomForUser) *dto.GetAllClassroomsResponse {
	classrooms := make([]dto.Classroom, 0, len(domainClassroom))
	for _, domainClassroom := range domainClassroom {
		classrooms = append(classrooms, dto.Classroom{
			UUID:             domainClassroom.UUID,
			Name:             domainClassroom.Name,
			Level:            string(domainClassroom.Level),
			UserAccessType:   string(domainClassroom.UserAccessType),
			ParticipantCount: domainClassroom.ParticipantCount,
			ModuleCount:      domainClassroom.ModuleCount,
		})
	}
	return &dto.GetAllClassroomsResponse{
		Classrooms: classrooms,
	}
}

func ToCreateClassroomPayloadFromHandler(creatorUUID uuid.UUID, payload *dto.CreateClassroomPayload) *domain.CreateClassroomPayload {
	return &domain.CreateClassroomPayload{
		ClassroomName:  payload.Name,
		ClassroomLevel: domain.Level(payload.Level),
		CreatorUUID:    creatorUUID,
		AccessType:     domain.Owner,
	}
}

func ToDeleteClassroomPayloadFromHandler(userUUID, classroomUUID uuid.UUID) *domain.DeleteClassroomPayload {
	return &domain.DeleteClassroomPayload{
		UserUUID:      userUUID,
		ClassroomUUID: classroomUUID,
	}
}

func ToUpdateClassroomPayloadFromHandler(userUUID, classroomUUID uuid.UUID, payload *dto.UpdateClassroomPayload) *domain.UpdateClassroomPayload {
	return &domain.UpdateClassroomPayload{
		UserUUID:      userUUID,
		ClassroomUUID: classroomUUID,
		Name:          payload.Name,
		Level:         (*domain.Level)(payload.Level),
	}
}

func ToClassroomFromService(payload *domain.ClassroomForUser) *dto.Classroom {
	return &dto.Classroom{
		UUID:             payload.UUID,
		Name:             payload.Name,
		Level:            string(payload.Level),
		UserAccessType:   string(payload.UserAccessType),
		ParticipantCount: payload.ParticipantCount,
		ModuleCount:      payload.ModuleCount,
	}
}
