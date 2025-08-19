package handler

import (
	"classroom/internal/converter"
	"classroom/internal/domain"
	"classroom/internal/transport/http/dto"
	"classroom/pkg/logger"
	"context"
	"fmt"
	"log/slog"

	custom "classroom/internal/transport/http/custom_error"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type IWordService interface {
	GetAllWordsFromModule(ctx context.Context, payload *domain.GetAllWordsPayload) ([]domain.Word, error)
	CreateWord(ctx context.Context, payload *domain.CreateWordPayload) (*domain.Word, error)
	DeleteWord(ctx context.Context, payload *domain.DeleteWordPayload) error
	UpdateWord(ctx context.Context, payload *domain.UpdateWordPayload) (*domain.Word, error)
	CopyWord(ctx context.Context, payload *domain.CopyWordPayload) error
	GenerateDefinition(ctx context.Context, payload *domain.GenerateWordDetailsPayload) (*domain.GenerateDefinition, error)
	GenerateExample(ctx context.Context, payload *domain.GenerateWordDetailsPayload) (*domain.GenerateExample, error)
	FindWord(ctx context.Context, payload *domain.FindWordPayload) ([]domain.FoundWord, error)
}

type WordHandler struct {
	wordService IWordService
}

func NewWordHandler(wordService IWordService) *WordHandler {
	return &WordHandler{wordService}
}

func (wh *WordHandler) GetAllWordsFromModule(c *fiber.Ctx) error {
	userUUIDStr := c.Locals("userId").(string)
	userUUID, err := uuid.Parse(userUUIDStr)
	if err != nil {
		err = domain.WrapError(c.Context(), err, domain.BadRequest)
		slog.Error("Failed to get words from module", "error", err.Error(), "userUUID", userUUIDStr)
		return custom.HandleErrorWithCtx(c, err)
	}

	ctx := logger.WithLogUserUUID(c.Context(), userUUID)

	moduleUUIDStr := c.Params("moduleId")
	moduleUUID, err := uuid.Parse(moduleUUIDStr)
	if err != nil {
		err = domain.WrapError(ctx, err, domain.BadRequest)
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to get words from module", "error", err.Error(), "moduleUUID", moduleUUIDStr)
		return custom.HandleErrorWithCtx(c, err)
	}

	ctx = logger.WithLogModuleUUID(ctx, moduleUUID)

	classroomUUIDStr := c.Params("classroomId")
	classroomUUID, err := uuid.Parse(classroomUUIDStr)
	if err != nil {
		err = domain.WrapError(ctx, err, domain.BadRequest)
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to get words from module", "error", err.Error(), "classroomUUID", classroomUUIDStr)
		return custom.HandleErrorWithCtx(c, err)
	}

	ctx = logger.WithLogClassroomUUID(ctx, classroomUUID)

	words, err := wh.wordService.GetAllWordsFromModule(
		ctx,
		converter.ToGetAllWordsPayload(userUUID, moduleUUID, classroomUUID))
	if err != nil {
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to get words from module", "error", err.Error())
		return custom.HandleErrorWithCtx(c, err)
	}

	return c.Status(fiber.StatusOK).JSON(converter.ToGetAllWordsReponseFromService(words))
}

func (wh *WordHandler) CreateWord(c *fiber.Ctx) error {
	userUUIDStr := c.Locals("userId").(string)
	userUUID, err := uuid.Parse(userUUIDStr)
	if err != nil {
		err = domain.WrapError(c.Context(), err, domain.BadRequest)
		slog.Error("Failed to create word", "error", err.Error(), "userUUID", userUUIDStr)
		return custom.HandleErrorWithCtx(c, err)
	}

	ctx := logger.WithLogUserUUID(c.Context(), userUUID)

	moduleUUIDStr := c.Params("moduleId")
	moduleUUID, err := uuid.Parse(moduleUUIDStr)
	if err != nil {
		err = domain.WrapError(ctx, err, domain.BadRequest)
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to create word", "error", err.Error(), "moduleUUID", moduleUUIDStr)
		return custom.HandleErrorWithCtx(c, err)
	}

	ctx = logger.WithLogModuleUUID(ctx, moduleUUID)

	classroomUUIDStr := c.Params("classroomId")
	classroomUUID, err := uuid.Parse(classroomUUIDStr)
	if err != nil {
		err = domain.WrapError(ctx, err, domain.BadRequest)
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to create word", "error", err.Error(), "classroomUUID", classroomUUIDStr)
		return custom.HandleErrorWithCtx(c, err)
	}

	ctx = logger.WithLogClassroomUUID(ctx, classroomUUID)

	wordInfo := new(dto.CreateWordPayload)
	if err := c.BodyParser(wordInfo); err != nil {
		err = domain.WrapError(ctx, err, domain.BadRequest)
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to create word", "error", err.Error())
		return custom.HandleErrorWithCtx(c, err)
	}

	newWord, err := wh.wordService.CreateWord(
		ctx,
		converter.ToCreateWordPayloadFromHandler(userUUID, moduleUUID, classroomUUID, wordInfo),
	)
	if err != nil {
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to create word", "error", err.Error())
		return custom.HandleErrorWithCtx(c, err)
	}

	return c.Status(fiber.StatusCreated).JSON(converter.ToWordResponseFromService(*newWord))
}

func (wh *WordHandler) DeleteWord(c *fiber.Ctx) error {
	userUUIDStr := c.Locals("userId").(string)
	userUUID, err := uuid.Parse(userUUIDStr)
	if err != nil {
		err = domain.WrapError(c.Context(), err, domain.BadRequest)
		slog.Error("Failed to delete word", "error", err.Error(), "userUUID", userUUIDStr)
		return custom.HandleErrorWithCtx(c, err)
	}

	ctx := logger.WithLogUserUUID(c.Context(), userUUID)

	wordUUIDStr := c.Params("wordId")
	wordUUID, err := uuid.Parse(wordUUIDStr)
	if err != nil {
		err = domain.WrapError(ctx, err, domain.BadRequest)
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to delete word", "error", err.Error(), "wordUUID", wordUUIDStr)
		return custom.HandleErrorWithCtx(c, err)
	}

	ctx = logger.WithLogWordUUID(ctx, wordUUID)

	classroomUUIDStr := c.Params("classroomId")
	classroomUUID, err := uuid.Parse(classroomUUIDStr)
	if err != nil {
		err = domain.WrapError(ctx, err, domain.BadRequest)
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to delete word", "error", err.Error(), "classroomUUID", classroomUUIDStr)
		return custom.HandleErrorWithCtx(c, err)
	}

	ctx = logger.WithLogClassroomUUID(ctx, classroomUUID)

	err = wh.wordService.DeleteWord(
		ctx,
		converter.ToDeleteWordPayload(wordUUID, userUUID, classroomUUID),
	)
	if err != nil {
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to delete word", "error", err.Error())
		return custom.HandleErrorWithCtx(c, err)
	}

	// TODO: change return
	return c.Status(fiber.StatusNoContent).JSON(fiber.Map{"message": "word deleted successfully"})
}

func (wh *WordHandler) UpdateWord(c *fiber.Ctx) error {
	userUUIDStr := c.Locals("userId").(string)
	userUUID, err := uuid.Parse(userUUIDStr)
	if err != nil {
		err = domain.WrapError(c.Context(), err, domain.BadRequest)
		slog.Error("Failed to update word", "error", err.Error(), "userUUID", userUUIDStr)
		return custom.HandleErrorWithCtx(c, err)
	}

	ctx := logger.WithLogUserUUID(c.Context(), userUUID)

	wordUUIDStr := c.Params("wordId")
	wordUUID, err := uuid.Parse(wordUUIDStr)
	if err != nil {
		err = domain.WrapError(ctx, err, domain.BadRequest)
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to update word", "error", err.Error(), "wordUUID", wordUUIDStr)
		return custom.HandleErrorWithCtx(c, err)
	}

	ctx = logger.WithLogWordUUID(ctx, wordUUID)

	classroomUUIDStr := c.Params("classroomId")
	classroomUUID, err := uuid.Parse(classroomUUIDStr)
	if err != nil {
		err = domain.WrapError(ctx, err, domain.BadRequest)
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to update word", "error", err.Error(), "classroomUUID", classroomUUIDStr)
		return custom.HandleErrorWithCtx(c, err)
	}

	ctx = logger.WithLogClassroomUUID(ctx, classroomUUID)

	payload := new(dto.UpdateWordPayload)
	if err := c.BodyParser(payload); err != nil {
		err = domain.WrapError(ctx, err, domain.BadRequest)
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to update word", "error", err.Error())
		return custom.HandleErrorWithCtx(c, err)
	}

	if payload.Word == nil && payload.Example == nil && payload.Definition == nil && payload.Type == nil {
		err := domain.WrapError(ctx, fmt.Errorf("Empty request payload"), domain.BadRequest)
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to update word", "error", err.Error())
		return custom.HandleErrorWithCtx(c, err)
	}

	updatedWord, err := wh.wordService.UpdateWord(
		ctx,
		converter.ToUpdateWordPayloadFromHandler(wordUUID, userUUID, classroomUUID, payload),
	)
	if err != nil {
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to update word", "error", err.Error())
		return custom.HandleErrorWithCtx(c, err)
	}

	return c.Status(fiber.StatusCreated).JSON(converter.ToWordResponseFromService(*updatedWord))
}

func (wh *WordHandler) CopyWord(c *fiber.Ctx) error {
	userUUIDStr := c.Locals("userId").(string)
	userUUID, err := uuid.Parse(userUUIDStr)
	if err != nil {
		err = domain.WrapError(c.Context(), err, domain.BadRequest)
		slog.Error("Failed to copy word", "error", err.Error(), "userUUID", userUUIDStr)
		return custom.HandleErrorWithCtx(c, err)
	}

	ctx := logger.WithLogUserUUID(c.Context(), userUUID)

	wordUUIDStr := c.Params("wordId")
	wordUUID, err := uuid.Parse(wordUUIDStr)
	if err != nil {
		err = domain.WrapError(ctx, err, domain.BadRequest)
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to copy word", "error", err.Error(), "wordUUID", wordUUIDStr)
		return custom.HandleErrorWithCtx(c, err)
	}

	ctx = logger.WithLogWordUUID(ctx, wordUUID)

	payload := new(dto.WordDestinationPayload)
	if err := c.BodyParser(payload); err != nil {
		err = domain.WrapError(ctx, err, domain.BadRequest)
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to copy word", "error", err.Error())
		return custom.HandleErrorWithCtx(c, err)
	}

	moduleUUID, err := uuid.Parse(payload.ModuleUUID)
	if err != nil {
		err = domain.WrapError(ctx, err, domain.BadRequest)
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to copy word", "error", err.Error(), "moduleUUID", payload.ModuleUUID)
		return custom.HandleErrorWithCtx(c, err)
	}
	ctx = logger.WithLogModuleUUID(ctx, moduleUUID)

	classroomUUID, err := uuid.Parse(payload.ClassroomUUID)
	if err != nil {
		err = domain.WrapError(ctx, err, domain.BadRequest)
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to copy word", "error", err.Error(), "classroomUUID", payload.ClassroomUUID)
		return custom.HandleErrorWithCtx(c, err)
	}
	ctx = logger.WithLogClassroomUUID(ctx, classroomUUID)

	err = wh.wordService.CopyWord(ctx, converter.ToCopyWordPayload(wordUUID, userUUID, moduleUUID, classroomUUID))
	if err != nil {
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to copy word", "error", err.Error())
		return custom.HandleErrorWithCtx(c, err)
	}

	// TODO: change return
	return c.Status(fiber.StatusNoContent).JSON(fiber.Map{"message": "word copied successfully"})
}

func (wh *WordHandler) GenerateDefinition(c *fiber.Ctx) error {
	userUUIDStr := c.Locals("userId").(string)
	userUUID, err := uuid.Parse(userUUIDStr)
	if err != nil {
		err = domain.WrapError(c.Context(), err, domain.BadRequest)
		slog.Error("Failed to generate definition", "error", err.Error(), "userUUID", userUUIDStr)
		return custom.HandleErrorWithCtx(c, err)
	}

	ctx := logger.WithLogUserUUID(c.Context(), userUUID)

	classroomUUIDStr := c.Params("classroomId")
	classroomUUID, err := uuid.Parse(classroomUUIDStr)
	if err != nil {
		err = domain.WrapError(ctx, err, domain.BadRequest)
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to generate definition", "error", err.Error(), "classroomUUID", classroomUUIDStr)
		return custom.HandleErrorWithCtx(c, err)
	}

	ctx = logger.WithLogClassroomUUID(ctx, classroomUUID)

	payload := new(dto.GenerateWordDetailsPayload)
	if err := c.BodyParser(payload); err != nil {
		err = domain.WrapError(ctx, err, domain.BadRequest)
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to generate definition", "error", err.Error())
		return custom.HandleErrorWithCtx(c, err)
	}

	if payload.Word == "" || payload.Type == "" {

		err := domain.WrapError(ctx, fmt.Errorf("Empty request payload"), domain.BadRequest)
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to generate definition", "error", err.Error())
		return custom.HandleErrorWithCtx(c, err)
	}

	definition, err := wh.wordService.GenerateDefinition(
		ctx,
		converter.ToGenerateWordDetailsPayload(payload, classroomUUID),
	)
	if err != nil {
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to generate definition", "error", err.Error())
		return custom.HandleErrorWithCtx(c, err)
	}

	return c.Status(fiber.StatusCreated).JSON(converter.ToGenerateDefinitionResponseFromService(definition))
}

func (wh *WordHandler) GenerateExample(c *fiber.Ctx) error {
	userUUIDStr := c.Locals("userId").(string)
	userUUID, err := uuid.Parse(userUUIDStr)
	if err != nil {
		err = domain.WrapError(c.Context(), err, domain.BadRequest)
		slog.Error("Failed to generate example", "error", err.Error(), "userUUID", userUUIDStr)
		return custom.HandleErrorWithCtx(c, err)
	}

	ctx := logger.WithLogUserUUID(c.Context(), userUUID)

	classroomUUIDStr := c.Params("classroomId")
	classroomUUID, err := uuid.Parse(classroomUUIDStr)
	if err != nil {
		err = domain.WrapError(ctx, err, domain.BadRequest)
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to generate example", "error", err.Error(), "classroomUUID", classroomUUIDStr)
		return custom.HandleErrorWithCtx(c, err)
	}

	ctx = logger.WithLogClassroomUUID(ctx, classroomUUID)

	payload := new(dto.GenerateWordDetailsPayload)
	if err := c.BodyParser(payload); err != nil {
		err = domain.WrapError(ctx, err, domain.BadRequest)
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to generate example", "error", err.Error())
		return custom.HandleErrorWithCtx(c, err)
	}

	if payload.Word == "" || payload.Type == "" {
		err := domain.WrapError(ctx, fmt.Errorf("Empty request payload"), domain.BadRequest)
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to generate example", "error", err.Error())
		return custom.HandleErrorWithCtx(c, err)
	}

	example, err := wh.wordService.GenerateExample(
		ctx,
		converter.ToGenerateWordDetailsPayload(payload, classroomUUID),
	)
	if err != nil {
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to generate example", "error", err.Error())
		return custom.HandleErrorWithCtx(c, err)
	}

	return c.Status(fiber.StatusCreated).JSON(converter.ToGenerateExampleResponseFromService(example))
}

func (wh *WordHandler) FindWord(c *fiber.Ctx) error {
	userUUIDStr := c.Locals("userId").(string)
	userUUID, err := uuid.Parse(userUUIDStr)
	if err != nil {
		err = domain.WrapError(c.Context(), err, domain.BadRequest)
		slog.Error("Failed to copy word", "error", err.Error(), "userUUID", userUUIDStr)
		return custom.HandleErrorWithCtx(c, err)
	}

	ctx := logger.WithLogUserUUID(c.Context(), userUUID)

	word := c.Query("word")
	if word == "" {
		err = domain.WrapError(ctx, fmt.Errorf("Empty word"), domain.BadRequest)
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to copy word", "error", err.Error())
		return custom.HandleErrorWithCtx(c, err)
	}

	foundWords, err := wh.wordService.FindWord(ctx, converter.ToFindWordPayload(userUUID, word))
	if err != nil {
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to copy word", "error", err.Error())
		return custom.HandleErrorWithCtx(c, err)
	}

	return c.Status(fiber.StatusOK).JSON(converter.ToFoundWordsCollectionFromService(foundWords))
}
