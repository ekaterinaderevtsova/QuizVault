package handler

import (
	"classroom/internal/converter"
	"classroom/internal/domain"
	custom "classroom/internal/transport/http/custom_error"
	"classroom/pkg/logger"
	"context"
	"log/slog"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type IExerciseService interface {
	CreateExercise(ctx context.Context, payload *domain.CreateExercisePayload) (*domain.ExerciseCollection, error)
}

type ExerciseHandler struct {
	exerciseService IExerciseService
}

func NewExerciseHandler(exerciseService IExerciseService) *ExerciseHandler {
	return &ExerciseHandler{exerciseService}
}

func (ex *ExerciseHandler) CreateExercise(c *fiber.Ctx) error {
	userUUIDStr := c.Locals("userId").(string)
	userUUID, err := uuid.Parse(userUUIDStr)
	if err != nil {
		err = domain.WrapError(c.Context(), err, domain.BadRequest)
		slog.Error("Failed to generate exercise", "error", err.Error(), "userUUID", userUUIDStr)
		return custom.HandleErrorWithCtx(c, err)
	}

	ctx := logger.WithLogUserUUID(c.Context(), userUUID)

	moduleUUIDStr := c.Params("moduleId")
	moduleUUID, err := uuid.Parse(moduleUUIDStr)
	if err != nil {
		err = domain.WrapError(ctx, err, domain.BadRequest)
		slog.Error("Failed to generate exercise", "error", err.Error(), "userUUID", userUUIDStr)
		return custom.HandleErrorWithCtx(c, err)
	}

	ctx = logger.WithLogModuleUUID(ctx, moduleUUID)

	classroomUUIDStr := c.Params("classroomId")
	classroomUUID, err := uuid.Parse(classroomUUIDStr)
	if err != nil {
		err = domain.WrapError(ctx, err, domain.BadRequest)
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to generate exercise", "error", err.Error(), "classroomUUID", classroomUUIDStr)
		return custom.HandleErrorWithCtx(c, err)
	}

	ctx = logger.WithLogClassroomUUID(ctx, classroomUUID)

	newExercise, err := ex.exerciseService.CreateExercise(
		ctx,
		converter.ToCreateExercisePayloadFromHandler(userUUID, moduleUUID, classroomUUID),
	)
	if err != nil {
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to generate exercise", "error", err.Error())
		return custom.HandleErrorWithCtx(c, err)
	}

	slog.InfoContext(domain.ErrorCtx(ctx, err), "Exercise was created")
	return c.Status(fiber.StatusCreated).JSON(converter.ToCreateExerciseResponseFromService(newExercise))
}
