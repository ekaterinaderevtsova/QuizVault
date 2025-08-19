package middleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

func ExtractParamsFromToken(c *fiber.Ctx) error {
	user := c.Locals("user").(*jwt.Token)
	if user == nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Unauthorized",
		})
	}

	claims, ok := user.Claims.(jwt.MapClaims)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Invalid token claims",
		})
	}

	// Extract userId from claims
	userID, ok := claims["userId"].(string)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "User ID not found in token",
		})
	}

	// Extract level from claims
	// levelStr, ok := claims["level"].(string)
	// if !ok {
	// 	return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
	// 		"error": "Level not found in token",
	// 	})
	// }

	// Convert level string to domain.level type
	// var level domain.Level
	// switch domain.Level(levelStr) {
	// case domain.A1, domain.A2, domain.B1, domain.B2, domain.C1, domain.C2:
	// 	level = domain.Level(levelStr)
	// default:
	// 	return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
	// 		"error": "Invalid level value in token",
	// 	})
	// }

	// Store userId and level in locals
	c.Locals("userId", userID)
	// c.Locals("level", level)

	return c.Next()
}
