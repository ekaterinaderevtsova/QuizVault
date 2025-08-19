package dto

type CreateModulePayload struct {
	Name string `json:"name" validate:"required"`
}

type ModuleResponse struct {
	UUID          string `json:"uuid" validate:"required"`
	ClassroomUUID string `json:"classroomUuid" validate:"required"`
	Name          string `json:"name" validate:"required"`
	WordCount     int    `json:"wordCount" validate:"required"`
}

type UpdateModulePayload struct {
	Name string `json:"name" validate:"required"`
}

type GetAllModulesResponse struct {
	Modules []ModuleResponse `json:"modules" validate:"required"`
}
