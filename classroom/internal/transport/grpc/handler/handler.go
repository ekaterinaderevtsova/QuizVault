package handler

import "classroom/internal/service"

type GRPCHandler struct {
	ClassroomInvitationHandler *ClassroomInvitationHandler
}

func NewGRPCHandler(service *service.Service) *GRPCHandler {
	return &GRPCHandler{
		ClassroomInvitationHandler: NewClassroomInvitationHandler(service.ClassroomInvitationService),
	}
}
