package customerror

import (
	"classroom/internal/domain"

	"github.com/gofiber/fiber/v2"
)

func HandleErrorWithCtx(ctx *fiber.Ctx, err error) error {
	switch domain.GetErrorType(err) {
	case domain.NotFound:
		return ctx.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
	case domain.Forbidden:
		return ctx.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": err.Error()})
	case domain.BadRequest:
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	default:
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
}
