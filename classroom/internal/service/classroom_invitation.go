package service

import (
	"classroom/internal/converter"
	"classroom/internal/domain"
	"classroom/pkg/logger"
	"context"

	"github.com/google/uuid"
)

// TODO: think about name of interfaces
type IUserServiceClient interface {
	GetUserByUUID(ctx context.Context, userUUID uuid.UUID) (*domain.User, error)
	GetUserByName(ctx context.Context, name string) (*domain.User, error)
}

type ITelegramBotServiceClient interface {
	CreateClassroomInvitation(ctx context.Context, payload *domain.InvitationMessagePayload) (*domain.InvitationMessage, error)
	DeleteClassroomInvitation(ctx context.Context, payload *domain.InvitationMessage) error
}

type IClassroomInvitationRepository interface {
	CreateClassroomInvitation(ctx context.Context, tx domain.Tx, payload *domain.ClassroomInvitation) (*domain.CreatedClassroomInvitation, error)
	GetInvitationByUUID(ctx context.Context, tx domain.Tx, invitationUUID uuid.UUID) (*domain.ClassroomInvitation, error)
	GetAllClassroomInvitees(ctx context.Context, classroomUUID uuid.UUID) ([]domain.GetInviteeParams, error)
	UpdateInvitation(ctx context.Context, tx domain.Tx, chatID, MessageID int64, invitationUUID uuid.UUID) error
	DeleteInvitation(ctx context.Context, tx domain.Tx, invitationUUID uuid.UUID) (*domain.InvitationMessage, error)
}

type ClassroomInvitationService struct {
	userServiceClient              IUserServiceClient
	telegramBotServiceClient       ITelegramBotServiceClient
	classroomInvitationRepository  IClassroomInvitationRepository
	classroomParticipantRepository IClassroomParticipantRepository
	transactionRepository          ITransactionRepository
}

func NewClassroomInvitationService(
	classroomInvitationRepository IClassroomInvitationRepository,
	classroomParticipantRepository IClassroomParticipantRepository,
	transactionRepository ITransactionRepository,
	userServiceClient IUserServiceClient,
	telegramBotServiceClient ITelegramBotServiceClient,
) *ClassroomInvitationService {
	return &ClassroomInvitationService{
		classroomInvitationRepository:  classroomInvitationRepository,
		classroomParticipantRepository: classroomParticipantRepository,
		transactionRepository:          transactionRepository,
		userServiceClient:              userServiceClient,
		telegramBotServiceClient:       telegramBotServiceClient,
	}
}

func (s *ClassroomInvitationService) CreateClassroomInvitation(ctx context.Context, payload *domain.CreateClassroomInvitationPayload) (*domain.Invitee, error) {
	// TODO: use gorutines
	sender, err := s.userServiceClient.GetUserByUUID(ctx, payload.SenderUUID)
	if err != nil {
		return nil, err
	}

	// TODO: use gorutines
	receiver, err := s.userServiceClient.GetUserByName(ctx, payload.ReceiverName)
	if err != nil {
		return nil, err
	}

	tx, err := s.transactionRepository.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	// TODO: move validation to a separate function
	userAccessType, err := s.classroomParticipantRepository.GetParticipantAccessType(ctx, tx, payload.ClassroomUUID, payload.SenderUUID)
	if err != nil {
		return nil, err
	}

	if userAccessType != domain.Owner {
		return nil, domain.WrapError(ctx, ErrUserNoRights, domain.Forbidden)
	}

	classroomInvitation, err := s.classroomInvitationRepository.CreateClassroomInvitation(
		ctx,
		tx,
		converter.ToClassroomInvitation(payload.ClassroomUUID, sender.UUID, receiver.UUID, payload.AccessType),
	)
	if err != nil {
		return nil, err
	}

	clientPayload := &domain.InvitationMessagePayload{
		InvitationUUID: classroomInvitation.InvitationUUID,
		Sender:         sender,
		Receiver:       receiver,
		ClassroomName:  classroomInvitation.ClassroomName,
	}

	req, err := s.telegramBotServiceClient.CreateClassroomInvitation(ctx, clientPayload)
	if err != nil {
		return nil, err
	}

	err = s.classroomInvitationRepository.UpdateInvitation(ctx, tx, req.ChatID, req.MessageID, classroomInvitation.InvitationUUID)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, domain.WrapError(ctx, err, domain.InternalError)
	}

	return converter.ToInvitee(
		classroomInvitation.ReceiverUUID,
		classroomInvitation.InvitationUUID,
		payload.ReceiverName,
		payload.AccessType,
	), nil
}

func (s *ClassroomInvitationService) HandleInvitationAnswer(ctx context.Context, invitationAnswer *domain.ClassroomInvitationAnswer) (string, error) {
	tx, err := s.transactionRepository.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)

	if invitationAnswer.IsAccepted {
		classroomInvitation, err := s.classroomInvitationRepository.GetInvitationByUUID(ctx, tx, invitationAnswer.InvitationUUID)
		if err != nil {
			return "", err
		}

		ctx = logger.WithLogClassroomUUID(ctx, classroomInvitation.ClassroomUUID)
		ctx = logger.WithLogInvitationSenderUUID(ctx, classroomInvitation.SenderUUID)
		ctx = logger.WithLogInvitationReceiverUUID(ctx, classroomInvitation.ReceiverUUID)

		payload := &domain.AddParticipantParams{
			ClassroomUUID:   classroomInvitation.ClassroomUUID,
			ParticipantUUID: classroomInvitation.ReceiverUUID,
			AccessType:      classroomInvitation.AccessType,
		}

		_, err = s.classroomParticipantRepository.AddParticipant(ctx, tx, payload)
		if err != nil {
			return "", err
		}
	}

	_, err = s.classroomInvitationRepository.DeleteInvitation(ctx, tx, invitationAnswer.InvitationUUID)
	if err != nil {
		return "", err
	}

	if err := tx.Commit(ctx); err != nil {
		return "", domain.WrapError(ctx, err, domain.InternalError)
	}

	return "test", nil
}

func (s *ClassroomInvitationService) DeleteClassroomInvitation(ctx context.Context, payload *domain.DeleteClassroomInvitationPayload) error {
	tx, err := s.transactionRepository.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	userAccessType, err := s.classroomParticipantRepository.GetParticipantAccessType(ctx, tx, payload.ClassroomUUID, payload.UserUUID)
	if err != nil {
		return err
	}

	if userAccessType != domain.Owner {
		return domain.WrapError(ctx, ErrUserNoRights, domain.Forbidden)
	}

	msg, err := s.classroomInvitationRepository.DeleteInvitation(ctx, tx, payload.InvitationUUID)
	if err != nil {
		return err
	}

	err = s.telegramBotServiceClient.DeleteClassroomInvitation(ctx, msg)
	if err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.WrapError(ctx, err, domain.InternalError)
	}

	return nil
}
