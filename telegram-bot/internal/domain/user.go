package domain

import "github.com/google/uuid"

type User struct {
	UUID       uuid.UUID `json:"uuid"`
	TelegramID int64     `json:"telegramId"`
	Name       string    `json:"name"`
}
