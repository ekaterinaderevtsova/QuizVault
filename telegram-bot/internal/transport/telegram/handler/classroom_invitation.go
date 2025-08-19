package handler

import (
	"context"
	"fmt"
	"log/slog"
	"telegram-bot/internal/domain"
	"telegram-bot/pkg/logger"

	"github.com/google/uuid"
	"gopkg.in/telebot.v4"
)

type IClassroomInvitationService interface {
	SendInvitationAnswer(ctx context.Context, invitationAnswer *domain.ClassroomInvitationAnswer) (string, error)
}

type ClassroomInvitationHandler struct {
	classroomInvitationService IClassroomInvitationService
	bot                        *telebot.Bot
}

func NewClassroomInvitationHandler(classroomInvitationService IClassroomInvitationService, bot *telebot.Bot) *ClassroomInvitationHandler {
	return &ClassroomInvitationHandler{classroomInvitationService, bot}
}

func (uh *ClassroomInvitationHandler) AcceptInvitation(c telebot.Context) error {
	invitationUUIDRaw := c.Data()

	invitationUUID, err := uuid.Parse(invitationUUIDRaw)
	if err != nil {
		slog.Error("Failed to accept classroom invitation", "error", err.Error(), "invitationUUID", invitationUUIDRaw)
		return err
	}

	ctx := logger.WithLogInvitationUUID(context.Background(), invitationUUID)
	classroomName, err := uh.classroomInvitationService.SendInvitationAnswer(ctx, &domain.ClassroomInvitationAnswer{
		InvitationUUID: invitationUUID,
		IsAccepted:     true,
	})
	if err != nil {
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to accept classroom invitation", "error", err.Error())
		return err
	}

	if err := uh.bot.Delete(c.Message()); err != nil {
		slog.Error("Failed to accept classroom invitation", "error", err.Error(), "invitationUUID", invitationUUIDRaw)
		return c.Send("Failed to delete the message.")
	}

	slog.Info("Invitation was accepted", "invitationUUID", invitationUUID, "name", c.Sender().Username, "classroomName", classroomName)
	return c.Send(fmt.Sprintf("You have accepted the invitation from %s classroom", classroomName))
}

func (uh *ClassroomInvitationHandler) DeclineInvitation(c telebot.Context) error {
	invitationUUIDRaw := c.Data()
	invitationUUID, err := uuid.Parse(invitationUUIDRaw)
	if err != nil {
		slog.Error("Failed to decline classroom invitation", "error", err.Error(), "invitationUUID", invitationUUIDRaw)
		return err
	}

	ctx := logger.WithLogInvitationUUID(context.Background(), invitationUUID)
	classroomName, err := uh.classroomInvitationService.SendInvitationAnswer(ctx, &domain.ClassroomInvitationAnswer{
		InvitationUUID: invitationUUID,
		IsAccepted:     false,
	})
	if err != nil {
		slog.ErrorContext(domain.ErrorCtx(ctx, err), "Failed to decline classroom invitation", "error", err.Error())
		return err
	}

	if err := uh.bot.Delete(c.Message()); err != nil {
		slog.Error("Failed to decline classroom invitation", "error", err.Error(), "invitationUUID", invitationUUIDRaw)
		return c.Send("Failed to delete the message.")
	}

	slog.Info("Invitation was declined", "invitationUUID", invitationUUID, "name", c.Sender().Username, "classroomName", classroomName)
	return c.Send(fmt.Sprintf("You have declined the invitation from %s classroom", classroomName))
}
