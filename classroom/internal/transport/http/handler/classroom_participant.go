package handler

import (
	"classroom/internal/converter"
	"classroom/internal/domain"
	custom "classroom/internal/transport/http/custom_error"
	"classroom/internal/transport/http/dto"
	"classroom/pkg/logger"
	"context"
	"fmt"
	"log/slog"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type IClassroomParticipantService interface {
	// GetAllClassroomParticipants(ctx context.Context, payload *domain.GetClassroomParticipantsPayload) ([]domain.GetParticipantParams, error)
	GetAllClassroomParticipantsAndInvitees(ctx context.Context, payload *domain.GetClassroomParticipantsPayload) ([]domain.GetParticipantParams, []domain.GetInviteeParams, error)
	UpdateParticipant(ctx context.Context, payload *domain.UpdateParticipantParams) (*domain.Participant, error)
	DeleteParticipant(ctx context.Context, payload *domain.DeleteParticipantParams) error
	LeaveClassroom(ctx context.Context, payload *domain.LeaveClassroomParams) error
}

type ClassroomParticipantHandler struct {
	classroomParticipantService IClassroomParticipantService
}

func NewClassroomParticipantnHandler(classroomParticipantService IClassroomParticipantService) *ClassroomParticipantHandler {
	return &ClassroomParticipantHandler{classroomParticipantService}
}

func (cph *ClassroomParticipantHandler) GetAllClassroomParticipantsAndInvitees(c *fiber.Ctx) error {
	userUUIDStr := c.Locals("userId").(string)
	userUUID, err := uuid.Parse(userUUIDStr)
	if err != nil {
		err = domain.WrapError(c.Context(), err, domain.BadRequest)
		slog.Error("Failed to get all classroom participants and invitees", "error", err.Error(), "userUUID", userUUIDStr)
		return custom.HandleErrorWithCtx(c, err)
	}

	ctx := logger.WithLogUserUUID(c.Context(), userUUID)

	classroomUUIDStr := c.Params("classroomId")
	classroomUUID, err := uuid.Parse(classroomUUIDStr)
	if err != nil {
		err = domain.WrapError(ctx, err, domain.BadRequest)
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to get all classroom participants and invitees", "error", err.Error(), "classroomUUID", classroomUUIDStr)
		return custom.HandleErrorWithCtx(c, err)
	}

	ctx = logger.WithLogClassroomUUID(ctx, classroomUUID)

	participants, invitees, err := cph.classroomParticipantService.GetAllClassroomParticipantsAndInvitees(ctx, converter.ToGetClassroomParticipantsPayloadFromHandler(userUUID, classroomUUID))
	if err != nil {
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to get all classroom participants and invitees", "error", err.Error())
		return custom.HandleErrorWithCtx(c, err)
	}

	return c.Status(fiber.StatusOK).JSON(converter.ToGetAllParticipantsAndInviteesReponseFromService(participants, invitees))
}

func (cph *ClassroomParticipantHandler) UpdateParticipant(c *fiber.Ctx) error {
	userUUIDStr := c.Locals("userId").(string)
	userUUID, err := uuid.Parse(userUUIDStr)
	if err != nil {
		err = domain.WrapError(c.Context(), err, domain.BadRequest)
		slog.Error("Failed to update classroom participant", "error", err.Error(), "userUUID", userUUIDStr)
		return custom.HandleErrorWithCtx(c, err)
	}

	ctx := logger.WithLogUserUUID(c.Context(), userUUID)

	classroomUUIDStr := c.Params("classroomId")
	classroomUUID, err := uuid.Parse(classroomUUIDStr)
	if err != nil {
		err = domain.WrapError(ctx, err, domain.BadRequest)
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to update classroom participant", "error", err.Error(), "classroomUUID", classroomUUIDStr)
		return custom.HandleErrorWithCtx(c, err)
	}

	ctx = logger.WithLogClassroomUUID(ctx, classroomUUID)

	participantUUIDStr := c.Params("participantId")
	participantUUID, err := uuid.Parse(participantUUIDStr)
	if err != nil {
		err = domain.WrapError(ctx, err, domain.BadRequest)
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to update classroom participant", "error", err.Error(), "participantUUID", participantUUIDStr)
		return custom.HandleErrorWithCtx(c, err)
	}

	ctx = logger.WithLogParticipantUUID(ctx, participantUUID)

	payload := new(dto.UpdateParticipantPayload)
	if err := c.BodyParser(payload); err != nil {
		err = domain.WrapError(ctx, err, domain.BadRequest)
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to update classroom participant", "error", err.Error())
		return custom.HandleErrorWithCtx(c, err)
	}

	if payload.AccessType == nil {
		err := domain.WrapError(ctx, fmt.Errorf("Empty request payload"), domain.BadRequest)
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to update classroom participant", "error", err.Error())
		return custom.HandleErrorWithCtx(c, err)
	}

	updatedParticipant, err := cph.classroomParticipantService.UpdateParticipant(
		ctx,
		converter.ToUpdateParticipantPayloadFromHandler(payload, userUUID, participantUUID, classroomUUID),
	)
	if err != nil {
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to update classroom participant", "error", err.Error())
		return custom.HandleErrorWithCtx(c, err)
	}

	return c.Status(fiber.StatusOK).JSON(converter.ToUpdateParticipantResponseFromService(updatedParticipant))
}

func (cph *ClassroomParticipantHandler) DeleteParticipant(c *fiber.Ctx) error {
	userUUIDStr := c.Locals("userId").(string)
	userUUID, err := uuid.Parse(userUUIDStr)
	if err != nil {
		err = domain.WrapError(c.Context(), err, domain.BadRequest)
		slog.Error("Failed to delete classroom participant", "error", err.Error(), "userUUID", userUUIDStr)
		return custom.HandleErrorWithCtx(c, err)
	}

	ctx := logger.WithLogUserUUID(c.Context(), userUUID)

	classroomUUIDStr := c.Params("classroomId")
	classroomUUID, err := uuid.Parse(classroomUUIDStr)
	if err != nil {
		err = domain.WrapError(ctx, err, domain.BadRequest)
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to delete classroom participant", "error", err.Error(), "classroomUUID", classroomUUIDStr)
		return custom.HandleErrorWithCtx(c, err)
	}

	ctx = logger.WithLogClassroomUUID(ctx, classroomUUID)

	participantUUIDStr := c.Params("participantId")
	participantUUID, err := uuid.Parse(participantUUIDStr)
	if err != nil {
		err = domain.WrapError(ctx, err, domain.BadRequest)
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to delete classroom participant", "error", err.Error(), "participantUUID", participantUUIDStr)
		return custom.HandleErrorWithCtx(c, err)
	}

	ctx = logger.WithLogParticipantUUID(ctx, participantUUID)

	err = cph.classroomParticipantService.DeleteParticipant(ctx,
		converter.ToDeleteParticipantPayloadFromHandler(userUUID, participantUUID, classroomUUID),
	)
	if err != nil {
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to delete classroom participant", "error", err.Error())
		return custom.HandleErrorWithCtx(c, err)
	}

	return c.Status(fiber.StatusNoContent).JSON("participant deleted successfully")
}

func (cph *ClassroomParticipantHandler) LeaveClassroom(c *fiber.Ctx) error {
	userUUIDStr := c.Locals("userId").(string)
	userUUID, err := uuid.Parse(userUUIDStr)
	if err != nil {
		err = domain.WrapError(c.Context(), err, domain.BadRequest)
		slog.Error("Failed to leave the classroom", "error", err.Error(), "userUUID", userUUIDStr)
		return custom.HandleErrorWithCtx(c, err)
	}

	ctx := logger.WithLogUserUUID(c.Context(), userUUID)

	classroomUUIDStr := c.Params("classroomId")
	classroomUUID, err := uuid.Parse(classroomUUIDStr)
	if err != nil {
		err = domain.WrapError(ctx, err, domain.BadRequest)
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to leave the classroom", "error", err.Error(), "classroomUUID", classroomUUIDStr)
		return custom.HandleErrorWithCtx(c, err)
	}

	ctx = logger.WithLogClassroomUUID(ctx, classroomUUID)

	err = cph.classroomParticipantService.LeaveClassroom(
		ctx,
		converter.ToLeaveClassroomPayloadFromHandler(userUUID, classroomUUID),
	)
	if err != nil {
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to leave the classroom", "error", err.Error())
		return custom.HandleErrorWithCtx(c, err)
	}

	return c.Status(fiber.StatusNoContent).JSON("participant deleted successfully")
}
