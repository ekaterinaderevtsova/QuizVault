package domain

import "github.com/google/uuid"

type GetAllModulesPayload struct {
	UserUUID      uuid.UUID
	ClassroomUUID uuid.UUID
}

type CreateModulePayload struct {
	ClassroomUUID uuid.UUID
	UserUUID      uuid.UUID
	Name          string
}

type UpdateModulePayload struct {
	ClassroomUUID uuid.UUID
	ModuleUUID    uuid.UUID
	UserUUID      uuid.UUID
	Name          string
}

type DeleteModulePayload struct {
	UserUUID      uuid.UUID
	ModuleUUID    uuid.UUID
	ClassroomUUID uuid.UUID
}

type Module struct {
	UUID          uuid.UUID
	ClassroomUUID uuid.UUID
	Name          string
	WordCount     int
}
