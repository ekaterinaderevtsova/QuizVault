package logger

import (
	"context"
	"io"
	"log"
	"log/slog"
	"os"

	"github.com/google/uuid"
)

func InitLogger() {
	logFile, err := os.OpenFile("/var/log/auth/auth.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		log.Fatal("Failed to open log file:", err)
	}
	multiWriter := io.MultiWriter(os.Stdout, logFile)
	jsonHandler := slog.NewJSONHandler(multiWriter, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	})
	wrappedHandler := NewHandlerMiddleware(jsonHandler)
	slog.SetDefault(slog.New(wrappedHandler))
}

type HandlerMiddlware struct {
	next slog.Handler
}

func NewHandlerMiddleware(next slog.Handler) *HandlerMiddlware {
	return &HandlerMiddlware{next: next}
}

func (h *HandlerMiddlware) Enabled(ctx context.Context, rec slog.Level) bool {
	return h.next.Enabled(ctx, rec)
}

func (h *HandlerMiddlware) Handle(ctx context.Context, rec slog.Record) error {
	if c, ok := ctx.Value(Key).(LogCtx); ok {
		if c.UserUUID != "" {
			rec.Add("userUUID", c.UserUUID)
		}
		if c.ClassroomUUID != "" {
			rec.Add("classroomUUID", c.ClassroomUUID)
		}
		if c.ModuleUUID != "" {
			rec.Add("moduleUUID", c.ModuleUUID)
		}
		if c.WordUUID != "" {
			rec.Add("wordUUID", c.WordUUID)
		}
		if c.InvitationUUID != "" {
			rec.Add("invitationUUID", c.InvitationUUID)
		}
		if c.InvitationSenderUUID != "" {
			rec.Add("invitationSenderUUID", c.InvitationSenderUUID)
		}
		if c.InvitationReceiverUUID != "" {
			rec.Add("invitationReceiverUUID", c.InvitationReceiverUUID)
		}
		if c.ParticipantUUID != "" {
			rec.Add("participantUUID", c.ParticipantUUID)
		}
		if c.Path != "" {
			rec.Add("path", c.Path)
		}
	}
	return h.next.Handle(ctx, rec)
}

func (h *HandlerMiddlware) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &HandlerMiddlware{next: h.next.WithAttrs(attrs)} // не забыть обернуть, но осторожно
}

func (h *HandlerMiddlware) WithGroup(name string) slog.Handler {
	return &HandlerMiddlware{next: h.next.WithGroup(name)} // не забыть обернуть, но осторожно
}

type LogCtx struct {
	UserUUID               string
	ClassroomUUID          string
	WordUUID               string
	ModuleUUID             string
	InvitationUUID         string
	InvitationSenderUUID   string
	InvitationReceiverUUID string
	ParticipantUUID        string
	Path                   string
}

type KeyType int

const Key = KeyType(0)

func WithLogUserUUID(ctx context.Context, userUUID uuid.UUID) context.Context {
	return context.WithValue(ctx, Key, LogCtx{UserUUID: userUUID.String()})
}

func WithLogWordUUID(ctx context.Context, classroomUUID uuid.UUID) context.Context {
	if c, ok := ctx.Value(Key).(LogCtx); ok {
		c.ClassroomUUID = classroomUUID.String()
		return context.WithValue(ctx, Key, c)
	}
	return context.WithValue(ctx, Key, LogCtx{ClassroomUUID: classroomUUID.String()})
}

func WithLogClassroomUUID(ctx context.Context, classroomUUID uuid.UUID) context.Context {
	if c, ok := ctx.Value(Key).(LogCtx); ok {
		c.ClassroomUUID = classroomUUID.String()
		return context.WithValue(ctx, Key, c)
	}
	return context.WithValue(ctx, Key, LogCtx{ClassroomUUID: classroomUUID.String()})
}

func WithLogModuleUUID(ctx context.Context, moduleUUID uuid.UUID) context.Context {
	if c, ok := ctx.Value(Key).(LogCtx); ok {
		c.ModuleUUID = moduleUUID.String()
		return context.WithValue(ctx, Key, c)
	}
	return context.WithValue(ctx, Key, LogCtx{ModuleUUID: moduleUUID.String()})
}

func WithLogInvitationUUID(ctx context.Context, invitationUUID uuid.UUID) context.Context {
	if c, ok := ctx.Value(Key).(LogCtx); ok {
		c.InvitationUUID = invitationUUID.String()
		return context.WithValue(ctx, Key, c)
	}
	return context.WithValue(ctx, Key, LogCtx{InvitationUUID: invitationUUID.String()})
}

func WithLogInvitationReceiverUUID(ctx context.Context, invitationReceiverUUID uuid.UUID) context.Context {
	if c, ok := ctx.Value(Key).(LogCtx); ok {
		c.InvitationReceiverUUID = invitationReceiverUUID.String()
		return context.WithValue(ctx, Key, c)
	}
	return context.WithValue(ctx, Key, LogCtx{InvitationReceiverUUID: invitationReceiverUUID.String()})
}

func WithLogInvitationSenderUUID(ctx context.Context, invitationSenderUUID uuid.UUID) context.Context {
	if c, ok := ctx.Value(Key).(LogCtx); ok {
		c.InvitationSenderUUID = invitationSenderUUID.String()
		return context.WithValue(ctx, Key, c)
	}
	return context.WithValue(ctx, Key, LogCtx{InvitationSenderUUID: invitationSenderUUID.String()})
}

func WithLogParticipantUUID(ctx context.Context, participantUUID uuid.UUID) context.Context {
	if c, ok := ctx.Value(Key).(LogCtx); ok {
		c.ParticipantUUID = participantUUID.String()
		return context.WithValue(ctx, Key, c)
	}
	return context.WithValue(ctx, Key, LogCtx{ParticipantUUID: participantUUID.String()})
}
