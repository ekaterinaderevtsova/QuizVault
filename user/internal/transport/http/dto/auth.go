package dto

type TelegramAuthData struct {
	TelegramID int64  `json:"telegramId" validate:"required"`
	Name       string `json:"name"`
	InitData   string `json:"initData" validate:"required"`
}

type RefreshParams struct {
	RefreshToken string `json:"refreshToken" validate:"required"`
}

type AuthResponse struct {
	AccessToken string `json:"accessToken" validate:"required"`
	// RefreshToken string `json:"refreshToken" validate:"required"`
}

// type RefreshAccessTokenResponse struct {
// 	AccessToken string `json:"accessToken" validate:"required"`
// }
