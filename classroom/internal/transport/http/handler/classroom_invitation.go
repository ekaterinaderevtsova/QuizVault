package handler

import (
	"classroom/internal/converter"
	"classroom/internal/domain"
	custom "classroom/internal/transport/http/custom_error"
	"classroom/internal/transport/http/dto"
	"classroom/pkg/logger"
	"context"
	"log/slog"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type IClassroomInvitationService interface {
	CreateClassroomInvitation(ctx context.Context, payload *domain.CreateClassroomInvitationPayload) (*domain.Invitee, error)
	DeleteClassroomInvitation(ctx context.Context, payload *domain.DeleteClassroomInvitationPayload) error
}

type ClassroomInvitationHandler struct {
	classroomInvitationService IClassroomInvitationService
}

func NewClassroomInvitationHandler(classroomInvitationService IClassroomInvitationService) *ClassroomInvitationHandler {
	return &ClassroomInvitationHandler{classroomInvitationService}
}

func (cih *ClassroomInvitationHandler) CreateClassroomInvitation(c *fiber.Ctx) error {
	senderUUIDStr := c.Locals("userId").(string)
	senderUUID, err := uuid.Parse(senderUUIDStr)
	if err != nil {
		err = domain.WrapError(c.Context(), err, domain.BadRequest)
		slog.Error("Failed to create a classroom invitation", "error", err.Error(), "invitationSenderUUID", senderUUIDStr)
		return custom.HandleErrorWithCtx(c, err)
	}

	ctx := logger.WithLogInvitationSenderUUID(c.Context(), senderUUID)

	classroomUUIDStr := c.Params("classroomId")
	classroomUUID, err := uuid.Parse(classroomUUIDStr)
	if err != nil {
		err = domain.WrapError(ctx, err, domain.BadRequest)
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to create a classroom invitation", "error", err.Error(), "classroomUUID", classroomUUIDStr)
		return custom.HandleErrorWithCtx(c, err)
	}

	ctx = logger.WithLogClassroomUUID(ctx, classroomUUID)

	payload := new(dto.CreateClassroomInvitationPayload)
	if err := c.BodyParser(payload); err != nil {
		err = domain.WrapError(ctx, err, domain.BadRequest)
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to create a classroom invitation", "error", err.Error())
		return custom.HandleErrorWithCtx(c, err)
	}

	invitee, err := cih.classroomInvitationService.CreateClassroomInvitation(
		ctx,
		converter.ToCreateClassroomInvitationPayloadFromHandler(payload, senderUUID, classroomUUID))
	if err != nil {
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to create a classroom invitation", "error", err.Error())
		return custom.HandleErrorWithCtx(c, err)
	}

	return c.Status(fiber.StatusAccepted).JSON(converter.ToCreateInvitationResponseFromService(invitee))
}

func (cih *ClassroomInvitationHandler) DeleteClassroomInvitation(c *fiber.Ctx) error {
	senderUUIDStr := c.Locals("userId").(string)
	senderUUID, err := uuid.Parse(senderUUIDStr)
	if err != nil {
		err = domain.WrapError(c.Context(), err, domain.BadRequest)
		slog.Error("Failed to delete a classroom invitation", "error", err.Error(), "invitationSenderUUID", senderUUIDStr)
		return custom.HandleErrorWithCtx(c, err)
	}

	ctx := logger.WithLogInvitationSenderUUID(c.Context(), senderUUID)

	classroomUUIDStr := c.Params("classroomId")
	classroomUUID, err := uuid.Parse(classroomUUIDStr)
	if err != nil {
		err = domain.WrapError(ctx, err, domain.BadRequest)
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to delete a classroom invitation", "error", err.Error(), "classroomUUID", classroomUUIDStr)
		return custom.HandleErrorWithCtx(c, err)
	}

	ctx = logger.WithLogClassroomUUID(ctx, classroomUUID)

	invitationUUIDStr := c.Params("invitationId")
	invitationUUID, err := uuid.Parse(invitationUUIDStr)
	if err != nil {
		err = domain.WrapError(ctx, err, domain.BadRequest)
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to delete a classroom invitation", "error", err.Error(), "invitationUUID", invitationUUIDStr)
		return custom.HandleErrorWithCtx(c, err)
	}

	ctx = logger.WithLogInvitationUUID(ctx, invitationUUID)

	err = cih.classroomInvitationService.DeleteClassroomInvitation(
		ctx,
		converter.ToDeleteClassroomInvitationPayloadFromHandler(senderUUID, classroomUUID, invitationUUID))
	if err != nil {
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to delete a classroom invitation", "error", err.Error())
		return custom.HandleErrorWithCtx(c, err)
	}
	return c.Status(fiber.StatusNoContent).JSON("invitation deleted successfully")
}
