package handler

import "classroom/internal/service"

type HTTPHandler struct {
	ClassroomParticipantHandler *ClassroomParticipantHandler
	ClassroomInvitationHandler  *ClassroomInvitationHandler
	WordHandler                 *WordHandler
	ModuleHandler               *ModuleHandler
	ExerciseHandler             *ExerciseHandler
	ClassroomHandler            *ClassroomHandler
}

func NewHTTPHandler(service *service.Service) *HTTPHandler {
	return &HTTPHandler{
		WordHandler:                 NewWordHandler(service.WordService),
		ModuleHandler:               NewModuleHandler(service.ModuleService),
		ExerciseHandler:             NewExerciseHandler(service.ExerciseService),
		ClassroomInvitationHandler:  NewClassroomInvitationHandler(service.ClassroomInvitationService),
		ClassroomParticipantHandler: NewClassroomParticipantnHandler(service.ClassroomParticipantService),
		ClassroomHandler:            NewClassroomHandler(service.ClassroomService),
	}
}
