package handler

import (
	"user/internal/config"
	"user/internal/transport/http/middleware"

	jwtware "github.com/gofiber/contrib/jwt"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	fiberLogger "github.com/gofiber/fiber/v2/middleware/logger"
)

func (h *HTTPHandler) InitRouter(cfg *config.Config) *fiber.App {
	app := fiber.New()
	app.Use(fiberLogger.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins:     cfg.AllowOrigins,
		AllowMethods:     "GET,POST,PUT,DELETE,PATCH,OPTIONS",
		AllowHeaders:     "Origin,Content-Type,Accept,Authorization",
		AllowCredentials: true,
	}))

	app.Options("/*", func(c *fiber.Ctx) error {
		return c.SendStatus(fiber.StatusNoContent)
	})

	auth := app.Group("/user")

	h.SetAuthRoutes(auth)

	if config.EnvType(cfg.EnvType) == config.Dev {
		h.SetDevRoutes(auth)
	}

	app.Use(jwtware.New(jwtware.Config{
		SigningKey: jwtware.SigningKey{Key: []byte(cfg.JWTAccessSecret)},
	}))

	app.Use(middleware.ExtractParamsFromToken)

	return app
}

func (h *HTTPHandler) SetAuthRoutes(router fiber.Router) {
	router.Get("/health", h.HealthHandler.Health)
	router.Post("/telegram", h.AuthHandler.TelegramAuth)
}

func (h *HTTPHandler) SetDevRoutes(router fiber.Router) {
	router.Get("/local-auth", h.AuthHandler.LocalAuth)
}
