package converter

import (
	"classroom/internal/domain"
	"classroom/internal/transport/http/dto"

	"github.com/google/uuid"
)

func ToGetAllModulesPayload(userUUID, classroomUUID uuid.UUID) *domain.GetAllModulesPayload {
	return &domain.GetAllModulesPayload{
		UserUUID:      userUUID,
		ClassroomUUID: classroomUUID,
	}
}

func ToGetAllModulesReponseFromService(modules []domain.Module) *dto.GetAllModulesResponse {
	moduleCollection := make([]dto.ModuleResponse, 0, len(modules))
	for _, domainModule := range modules {
		moduleCollection = append(moduleCollection, dto.ModuleResponse{
			UUID:          domainModule.UUID.String(),
			ClassroomUUID: domainModule.ClassroomUUID.String(),
			Name:          domainModule.Name,
			WordCount:     domainModule.WordCount,
		})
	}
	return &dto.GetAllModulesResponse{
		Modules: moduleCollection,
	}
}

func ToModuleResponseFromService(module *domain.Module) *dto.ModuleResponse {
	wordResponse := dto.ModuleResponse{
		UUID:          module.UUID.String(),
		ClassroomUUID: module.ClassroomUUID.String(),
		Name:          module.Name,
		WordCount:     module.WordCount,
	}
	return &wordResponse
}

func ToUpdateModulePayloadFromHandler(userUUID, moduleUUID, classroomUUID uuid.UUID, module *dto.UpdateModulePayload) *domain.UpdateModulePayload {
	return &domain.UpdateModulePayload{
		ClassroomUUID: classroomUUID,
		ModuleUUID:    moduleUUID,
		UserUUID:      userUUID,
		Name:          module.Name,
	}
}

func ToDeleteModulePayload(userUUID, moduleUUID, classroomUUID uuid.UUID) *domain.DeleteModulePayload {
	return &domain.DeleteModulePayload{
		UserUUID:      userUUID,
		ModuleUUID:    moduleUUID,
		ClassroomUUID: classroomUUID,
	}
}

func ToCreateModulePayloadFromHandler(classroomUUID, userUUID uuid.UUID, module *dto.CreateModulePayload) *domain.CreateModulePayload {
	return &domain.CreateModulePayload{
		ClassroomUUID: classroomUUID,
		UserUUID:      userUUID,
		Name:          module.Name,
	}
}
