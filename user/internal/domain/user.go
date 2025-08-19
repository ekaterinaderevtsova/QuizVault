package domain

import "github.com/google/uuid"

type Level string

const (
	A1 Level = "a1"
	A2 Level = "a2"
	B1 Level = "b1"
	B2 Level = "b2"
	C1 Level = "c1"
	C2 Level = "c2"
)

// type User struct {
// 	ID         uuid.UUID
// 	TelegramID int64
// 	Name       string
// 	Level      Level
// 	ImageNum   int16 // From 1 to 10
// }

type UpdateUserPayload struct {
	UUID string `json:"uuid"`
	Name string `json:"name"`
}

type User struct {
	UUID       uuid.UUID `json:"uuid"`
	TelegramID int64     `json:"telegramId"`
	Name       string    `json:"name"`
}
