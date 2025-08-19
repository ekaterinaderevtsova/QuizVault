package handler

import (
	"context"
	"log/slog"
	"user/internal/converter"
	"user/internal/domain"
	custom "user/internal/transport/http/custom_error"
	"user/internal/transport/http/dto"

	"github.com/gofiber/fiber/v2"
)

type IAuthService interface {
	TelegramAuth(ctx context.Context, telegramAuthData *domain.TelegramAuthData) (*domain.AuthResponse, error)
	LocalAuth(ctx context.Context) (*domain.AuthResponse, error)
}

type IUserService interface {
	CreateUser(ctx context.Context, telegramID int64, name string) error
}

type AuthHandler struct {
	authService IAuthService
	userService IUserService
}

func NewAuthHandler(authService IAuthService, userService IUserService, jwtAccessSecret string) *AuthHandler {
	return &AuthHandler{authService: authService, userService: userService}
}

func (ah *AuthHandler) TelegramAuth(c *fiber.Ctx) error {
	ctx := c.Context()
	payload := new(dto.TelegramAuthData)
	if err := c.BodyParser(payload); err != nil {
		err = domain.WrapError(ctx, err, domain.BadRequest)
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to authenticate via Telegram", "error", err.Error())
		return custom.HandleErrorWithCtx(c, err)
	}

	authResponse, err := ah.authService.TelegramAuth(ctx, converter.ToTelegramAuthDataFromHandler(payload))
	if err != nil {
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to authenticate via Telegram", "error", err.Error())
		return custom.HandleErrorWithCtx(c, err)
	}

	return c.Status(fiber.StatusOK).JSON(converter.ToAuthResponseFromService(authResponse))
}

// func (ah *AuthHandler) RefreshAccessToken(c *fiber.Ctx) error {
// 	payload := new(dto.RefreshParams)
// 	if err := c.BodyParser(payload); err != nil {
// 		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
// 			"error": "Invalid request payload",
// 		})
// 	}

// 	refreshToken := converter.ToRefreshParamsFromHandler(payload)
// 	// refreshToken := c.Cookies("refresh_token")
// 	// fmt.Println(refreshToken)
// 	if refreshToken.RefreshToken == "" {
// 		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
// 			"error": "Refresh token not provided",
// 		})
// 	}

// 	accessToken, err := ah.authService.RefreshAccessToken(c.Context(), refreshToken.RefreshToken)
// 	if err != nil {
// 		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
// 			"error": "Failed to create access token",
// 		})
// 	}

// 	return c.Status(fiber.StatusOK).JSON(converter.ToRefreshResponseFromService(accessToken))
// }

func (ah *AuthHandler) LocalAuth(c *fiber.Ctx) error {
	authResponse, err := ah.authService.LocalAuth(c.Context())
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error":   "Authentication failed",
			"Details": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(converter.ToAuthResponseFromService(authResponse))
}
