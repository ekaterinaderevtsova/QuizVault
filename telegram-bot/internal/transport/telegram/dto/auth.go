package dto

type CreateUserParams struct {
	TelegramID int64  `json:"telegramId"`
	Name       string `json:"name"`
}
