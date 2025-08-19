package domain

import "github.com/google/uuid"

type NotificationTitle string

// const CreatedClassroom NotificationTitle = "..."
// const UpdatedClassroom NotificationTitle = "..."
// const DeletedClassroom NotificationTitle = "..."

// const CreatedModule NotificationTitle = "..."
// const UpdatedModule NotificationTitle = "..."
// const DeletedModule NotificationTitle = "..."

// const CreatedWord NotificationTitle = "..."
// const UpdatedWord NotificationTitle = "..."
// const DeletedWord NotificationTitle = "..."

// const CreatedWord NotificationTitle = "..."
// const UpdatedWord NotificationTitle = "..."
// const DeletedWord NotificationTitle = "..."

type CreateNotificationPayload struct {
	Title         string      `json:"title"`
	Description   string      `json:"description"`
	Link          string      `json:"link"`
	ReceiverUUIDs []uuid.UUID `json:"receiverUuids"`
}
