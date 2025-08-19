package domain

type TelegramAuthData struct {
	TelegramID int64
	InitData   string
	Name       string
}

type AuthResponse struct {
	AccessToken string
}
