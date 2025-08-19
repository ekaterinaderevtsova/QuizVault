package domain

const (
	TelegramBotInvitationCreatedQueue = "telegrambot.invitation.created"
	TelegramBotInvitationDeletedQueue = "telegrambot.invitation.deleted"
	ClassroomInvitationAnsweredQueue  = "classroom.invitation.answered"
	ClassroomUserCreatedQueue         = "classroom.user.created" // read
	ClassroomUserUpdatedQueue         = "classroom.user.updated" // read
)
