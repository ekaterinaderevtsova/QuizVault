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

type IClassroomService interface {
	GetAllClassrooms(ctx context.Context, userUUID uuid.UUID) ([]domain.ClassroomForUser, error)
	CreateClassroom(ctx context.Context, payload *domain.CreateClassroomPayload) (*domain.ClassroomForUser, error)
	DeleteClassroom(ctx context.Context, payload *domain.DeleteClassroomPayload) error
	UpdateClassroom(ctx context.Context, payload *domain.UpdateClassroomPayload) (*domain.ClassroomForUser, error)
}

type ClassroomHandler struct {
	classroomService IClassroomService
}

func NewClassroomHandler(classroomService IClassroomService) *ClassroomHandler {
	return &ClassroomHandler{classroomService}
}

func (mh *ClassroomHandler) GetAllClassrooms(c *fiber.Ctx) error {
	userUUIDStr := c.Locals("userId").(string)
	userUUID, err := uuid.Parse(userUUIDStr)
	if err != nil {
		err = domain.WrapError(c.Context(), err, domain.BadRequest)
		slog.Error("Failed to get all classrooms", "error", err.Error(), "userUUID", userUUIDStr)
		return custom.HandleErrorWithCtx(c, err)
	}

	ctx := logger.WithLogUserUUID(c.Context(), userUUID)

	classrooms, err := mh.classroomService.GetAllClassrooms(ctx, userUUID)
	if err != nil {
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to get all classrooms", "error", err.Error())
		return custom.HandleErrorWithCtx(c, err)
	}

	return c.Status(fiber.StatusOK).JSON(converter.ToGetAllClassroomsReponseFromService(classrooms))
}

func (mh *ClassroomHandler) CreateClassroom(c *fiber.Ctx) error {
	userUUIDStr := c.Locals("userId").(string)
	userUUID, err := uuid.Parse(userUUIDStr)
	if err != nil {
		err = domain.WrapError(c.Context(), err, domain.BadRequest)
		slog.Error("Failed to create classroom", "error", err.Error(), "userUUID", userUUIDStr)
		return custom.HandleErrorWithCtx(c, err)
	}

	ctx := logger.WithLogUserUUID(c.Context(), userUUID)

	payload := new(dto.CreateClassroomPayload)
	if err := c.BodyParser(payload); err != nil {
		err = domain.WrapError(ctx, err, domain.BadRequest)
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to create classroom", "error", err.Error())
		return custom.HandleErrorWithCtx(c, err)
	}

	newClassroom, err := mh.classroomService.CreateClassroom(
		ctx,
		converter.ToCreateClassroomPayloadFromHandler(userUUID, payload),
	)
	if err != nil {
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to create classroom", "error", err.Error())
		return custom.HandleErrorWithCtx(c, err)
	}

	return c.Status(fiber.StatusCreated).JSON(converter.ToClassroomFromService(newClassroom))
}

func (mh *ClassroomHandler) UpdateClassroom(c *fiber.Ctx) error {
	userUUIDStr := c.Locals("userId").(string)
	userUUID, err := uuid.Parse(userUUIDStr)
	if err != nil {
		err = domain.WrapError(c.Context(), err, domain.BadRequest)
		slog.Error("Failed to update classroom", "error", err.Error(), "userUUID", userUUIDStr)
		return custom.HandleErrorWithCtx(c, err)
	}

	ctx := logger.WithLogUserUUID(c.Context(), userUUID)

	classroomUUIDStr := c.Params("classroomId")
	classroomUUID, err := uuid.Parse(classroomUUIDStr)
	if err != nil {
		err = domain.WrapError(ctx, err, domain.BadRequest)
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to update classroom", "error", err.Error(), "classroomUUID", classroomUUIDStr)
		return custom.HandleErrorWithCtx(c, err)
	}

	ctx = logger.WithLogClassroomUUID(ctx, classroomUUID)

	payload := new(dto.UpdateClassroomPayload)
	if err := c.BodyParser(payload); err != nil {
		err = domain.WrapError(ctx, err, domain.BadRequest)
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to update classroom", "error", err.Error())
		return custom.HandleErrorWithCtx(c, err)
	}

	if payload.Name == nil && payload.Level == nil {
		err := domain.WrapError(ctx, fmt.Errorf("Empty request payload"), domain.BadRequest)
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to update classroom", "error", err.Error())
		return custom.HandleErrorWithCtx(c, err)
	}

	updatedClassroom, err := mh.classroomService.UpdateClassroom(
		ctx,
		converter.ToUpdateClassroomPayloadFromHandler(userUUID, classroomUUID, payload),
	)
	if err != nil {
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to update classroom", "error", err.Error())
		return custom.HandleErrorWithCtx(c, err)
	}

	return c.Status(fiber.StatusOK).JSON(converter.ToClassroomFromService(updatedClassroom))
}

func (mh *ClassroomHandler) DeleteClassroom(c *fiber.Ctx) error {
	userUUIDStr := c.Locals("userId").(string)
	userUUID, err := uuid.Parse(userUUIDStr)
	if err != nil {
		err = domain.WrapError(c.Context(), err, domain.BadRequest)
		slog.Error("Failed to delete classroom", "error", err.Error(), "userUUID", userUUIDStr)
		return custom.HandleErrorWithCtx(c, err)
	}

	ctx := logger.WithLogUserUUID(c.Context(), userUUID)

	classroomUUIDStr := c.Params("classroomId")
	classroomUUID, err := uuid.Parse(classroomUUIDStr)
	if err != nil {
		err = domain.WrapError(ctx, err, domain.BadRequest)
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to delete classroom", "error", err.Error(), "classroomUUID", classroomUUIDStr)
		return custom.HandleErrorWithCtx(c, err)
	}

	ctx = logger.WithLogClassroomUUID(ctx, classroomUUID)

	err = mh.classroomService.DeleteClassroom(
		ctx,
		converter.ToDeleteClassroomPayloadFromHandler(userUUID, classroomUUID),
	)
	if err != nil {
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to delete classroom", "error", err.Error())
		return custom.HandleErrorWithCtx(c, err)
	}

	return c.Status(fiber.StatusNoContent).JSON("classroom deleted successfully")
}
