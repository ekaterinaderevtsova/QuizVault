package dto

import "github.com/google/uuid"

type Classroom struct {
	UUID             uuid.UUID `json:"uuid"`
	Name             string    `json:"name"`
	Level            string    `json:"level"`
	UserAccessType   string    `json:"userAccessType"`
	ParticipantCount int       `json:"participantCount"`
	ModuleCount      int       `json:"moduleCount"`
}

type GetAllClassroomsResponse struct {
	Classrooms []Classroom `json:"classrooms" validate:"required"`
}

type CreateClassroomPayload struct {
	Name  string `json:"name"`
	Level string `json:"level"`
}

type UpdateClassroomPayload struct {
	Name  *string `json:"name"`
	Level *string `json:"level"`
}
