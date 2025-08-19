package domain

import "github.com/google/uuid"

type CreateClassroomPayload struct {
	ClassroomName  string
	ClassroomLevel Level
	CreatorUUID    uuid.UUID
	AccessType     AccessType
}

type UpdateClassroomPayload struct {
	UserUUID      uuid.UUID
	ClassroomUUID uuid.UUID
	Name          *string
	Level         *Level `json:"level" validate:"oneof=a1 a2 b1 b2 c1 c2"`
}

type DeleteClassroomPayload struct {
	UserUUID      uuid.UUID
	ClassroomUUID uuid.UUID
}

type Classroom struct {
	UUID  uuid.UUID
	Name  string
	Level Level
	//	ParticipantCount int
	ModuleCount int
}

type ClassroomForUser struct {
	UUID             uuid.UUID
	Name             string
	Level            Level
	UserAccessType   AccessType
	ParticipantCount int
	ModuleCount      int
}

// type CreatedClassroom struct {
// 	UUID             uuid.UUID
// 	Name             string
// 	Level            Level
// 	UserAccessType   AccessType
// 	ParticipantCount int
// 	ModuleCount      int
// }
