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

type IModuleService interface {
	GetAllModules(ctx context.Context, payload *domain.GetAllModulesPayload) ([]domain.Module, error)
	CreateModule(ctx context.Context, payload *domain.CreateModulePayload) (*domain.Module, error)
	DeleteModule(ctx context.Context, payload *domain.DeleteModulePayload) error
	UpdateModule(ctx context.Context, payload *domain.UpdateModulePayload) (*domain.Module, error)
}

type ModuleHandler struct {
	moduleService IModuleService
}

func NewModuleHandler(moduleService IModuleService) *ModuleHandler {
	return &ModuleHandler{moduleService}
}

func (mh *ModuleHandler) GetAllModules(c *fiber.Ctx) error {
	userUUIDStr := c.Locals("userId").(string)
	userUUID, err := uuid.Parse(userUUIDStr)
	if err != nil {
		err = domain.WrapError(c.Context(), err, domain.BadRequest)
		slog.Error("Failed to get all modules", "error", err.Error(), "userUUID", userUUIDStr)
		return custom.HandleErrorWithCtx(c, err)
	}

	ctx := logger.WithLogUserUUID(c.Context(), userUUID)

	classroomUUIDStr := c.Params("classroomId")
	classroomUUID, err := uuid.Parse(classroomUUIDStr)
	if err != nil {
		err = domain.WrapError(ctx, err, domain.BadRequest)
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to get all modules", "error", err.Error(), "classroomUUID", classroomUUIDStr)
		return custom.HandleErrorWithCtx(c, err)
	}

	ctx = logger.WithLogClassroomUUID(ctx, classroomUUID)

	modules, err := mh.moduleService.GetAllModules(
		ctx,
		converter.ToGetAllModulesPayload(userUUID, classroomUUID),
	)
	if err != nil {
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to get all modules", "error", err.Error())
		return custom.HandleErrorWithCtx(c, err)
	}

	return c.Status(fiber.StatusOK).JSON(converter.ToGetAllModulesReponseFromService(modules))
}

func (mh *ModuleHandler) CreateModule(c *fiber.Ctx) error {
	userUUIDStr := c.Locals("userId").(string)
	userUUID, err := uuid.Parse(userUUIDStr)
	if err != nil {
		err = domain.WrapError(c.Context(), err, domain.BadRequest)
		slog.Error("Failed to create module", "error", err.Error(), "userUUID", userUUIDStr)
		return custom.HandleErrorWithCtx(c, err)
	}

	ctx := logger.WithLogUserUUID(c.Context(), userUUID)

	classroomUUIDStr := c.Params("classroomId")
	classroomUUID, err := uuid.Parse(classroomUUIDStr)
	if err != nil {
		err = domain.WrapError(ctx, err, domain.BadRequest)
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to create module", "error", err.Error(), "classroomUUID", classroomUUIDStr)
		return custom.HandleErrorWithCtx(c, err)
	}

	ctx = logger.WithLogClassroomUUID(ctx, classroomUUID)

	moduleName := new(dto.CreateModulePayload)
	if err := c.BodyParser(moduleName); err != nil {
		err = domain.WrapError(ctx, err, domain.BadRequest)
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to create module", "error", err.Error())
		return custom.HandleErrorWithCtx(c, err)
	}

	newModule, err := mh.moduleService.CreateModule(
		ctx,
		converter.ToCreateModulePayloadFromHandler(classroomUUID, userUUID, moduleName),
	)
	if err != nil {
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to create module", "error", err.Error())
		return custom.HandleErrorWithCtx(c, err)
	}

	return c.Status(fiber.StatusCreated).JSON(converter.ToModuleResponseFromService(newModule))
}

func (mh *ModuleHandler) UpdateModule(c *fiber.Ctx) error {
	userUUIDStr := c.Locals("userId").(string)
	userUUID, err := uuid.Parse(userUUIDStr)
	if err != nil {
		err = domain.WrapError(c.Context(), err, domain.BadRequest)
		slog.Error("Failed to update module", "error", err.Error(), "userUUID", userUUIDStr)
		return custom.HandleErrorWithCtx(c, err)
	}

	ctx := logger.WithLogUserUUID(c.Context(), userUUID)

	moduleUUIDStr := c.Params("moduleId")
	moduleUUID, err := uuid.Parse(moduleUUIDStr)
	if err != nil {
		err = domain.WrapError(ctx, err, domain.BadRequest)
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to update module", "error", err.Error(), "moduleUUID", moduleUUIDStr)
		return custom.HandleErrorWithCtx(c, err)
	}

	ctx = logger.WithLogModuleUUID(ctx, moduleUUID)

	classroomUUIDStr := c.Params("classroomId")
	classroomUUID, err := uuid.Parse(classroomUUIDStr)
	if err != nil {
		err = domain.WrapError(ctx, err, domain.BadRequest)
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to update module", "error", err.Error(), "classroomUUID", classroomUUIDStr)
		return custom.HandleErrorWithCtx(c, err)
	}

	ctx = logger.WithLogClassroomUUID(ctx, classroomUUID)

	payload := new(dto.UpdateModulePayload)
	if err := c.BodyParser(payload); err != nil {
		err = domain.WrapError(ctx, err, domain.BadRequest)
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to update module", "error", err.Error())
		return custom.HandleErrorWithCtx(c, err)
	}

	if payload.Name == "" {
		err := domain.WrapError(ctx, fmt.Errorf("Empty request payload"), domain.BadRequest)
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to update module", "error", err.Error())
		return custom.HandleErrorWithCtx(c, err)
	}

	updatedModule, err := mh.moduleService.UpdateModule(
		ctx,
		converter.ToUpdateModulePayloadFromHandler(userUUID, moduleUUID, classroomUUID, payload),
	)
	if err != nil {
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to update module", "error", err.Error())
		return custom.HandleErrorWithCtx(c, err)
	}

	return c.Status(fiber.StatusCreated).JSON(converter.ToModuleResponseFromService(updatedModule))
}

func (mh *ModuleHandler) DeleteModule(c *fiber.Ctx) error {
	userUUIDStr := c.Locals("userId").(string)
	userUUID, err := uuid.Parse(userUUIDStr)
	if err != nil {
		err = domain.WrapError(c.Context(), err, domain.BadRequest)
		slog.Error("Failed to delete module", "error", err.Error(), "userUUID", userUUIDStr)
		return custom.HandleErrorWithCtx(c, err)
	}

	ctx := logger.WithLogUserUUID(c.Context(), userUUID)

	moduleUUIDStr := c.Params("moduleId")
	moduleUUID, err := uuid.Parse(moduleUUIDStr)
	if err != nil {
		err = domain.WrapError(ctx, err, domain.BadRequest)
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to delete module", "error", err.Error(), "moduleUUID", moduleUUIDStr)
		return custom.HandleErrorWithCtx(c, err)
	}

	ctx = logger.WithLogModuleUUID(ctx, moduleUUID)

	classroomUUIDStr := c.Params("classroomId")
	classroomUUID, err := uuid.Parse(classroomUUIDStr)
	if err != nil {
		err = domain.WrapError(ctx, err, domain.BadRequest)
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to delete module", "error", err.Error(), "classroomUUID", classroomUUIDStr)
		return custom.HandleErrorWithCtx(c, err)
	}

	ctx = logger.WithLogClassroomUUID(ctx, classroomUUID)

	err = mh.moduleService.DeleteModule(ctx,
		converter.ToDeleteModulePayload(userUUID, moduleUUID, classroomUUID),
	)
	if err != nil {
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to delete module", "error", err.Error())
		return custom.HandleErrorWithCtx(c, err)
	}

	return c.Status(fiber.StatusNoContent).JSON(fiber.Map{"message": "word deleted successfully"})
}
