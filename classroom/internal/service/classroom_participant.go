package service

import (
	"classroom/internal/domain"
	"context"

	"github.com/google/uuid"
)

type IClassroomParticipantRepository interface {
	GetParticipantAccessType(ctx context.Context, tx domain.Tx, classroomUUID, participantUUID uuid.UUID) (domain.AccessType, error)
	GetIsParticipantInClassroom(ctx context.Context, participantUUID, classroomUUID uuid.UUID) (bool, error)
	AddParticipant(ctx context.Context, tx domain.Tx, payload *domain.AddParticipantParams) (*domain.AddedParticipant, error)
	GetAllClassroomParticipants(ctx context.Context, classroomUUID uuid.UUID) ([]domain.GetParticipantParams, error)
	UpdateParticipant(ctx context.Context, tx domain.Tx, payload *domain.UpdateParticipantParams) (*domain.Participant, error)
	DeleteParticipant(ctx context.Context, tx domain.Tx, payload *domain.DeleteParticipantParams) error
	LeaveClassroom(ctx context.Context, tx domain.Tx, payload *domain.LeaveClassroomParams) error
}

type ClassroomParticipantService struct {
	userServiceClient              IUserServiceClient
	classroomParticipantRepository IClassroomParticipantRepository
	classroomInvitationRepository  IClassroomInvitationRepository
	transactionRepository          ITransactionRepository
}

func NewClassroomParticipantService(
	userServiceClient IUserServiceClient,
	classroomParticipantRepository IClassroomParticipantRepository,
	classroomInvitationRepository IClassroomInvitationRepository,
	transactionRepository ITransactionRepository,
) *ClassroomParticipantService {
	return &ClassroomParticipantService{
		userServiceClient,
		classroomParticipantRepository,
		classroomInvitationRepository,
		transactionRepository,
	}
}

func (s *ClassroomParticipantService) GetAllClassroomParticipantsAndInvitees(ctx context.Context, payload *domain.GetClassroomParticipantsPayload) ([]domain.GetParticipantParams, []domain.GetInviteeParams, error) {
	isParticipant, err := s.classroomParticipantRepository.GetIsParticipantInClassroom(ctx, payload.UserUUID, payload.ClassroomUUID)
	if err != nil {
		return nil, nil, err
	}

	if !isParticipant {
		return nil, nil, domain.WrapError(ctx, ErrUserNoRights, domain.Forbidden)
	}

	classroomParticipants, err := s.classroomParticipantRepository.GetAllClassroomParticipants(ctx, payload.ClassroomUUID)
	if err != nil {
		return nil, nil, err
	}

	// TODO: Make 1 request for all users!!!
	for i := range classroomParticipants {
		user, err := s.userServiceClient.GetUserByUUID(ctx, classroomParticipants[i].UUID)
		if err != nil {
			return nil, nil, err
		}
		classroomParticipants[i].Name = user.Name
	}

	classroomInvitees, err := s.classroomInvitationRepository.GetAllClassroomInvitees(ctx, payload.ClassroomUUID)
	if err != nil {
		return nil, nil, err
	}

	// TODO: Make 1 request for all users!!!
	for i := range classroomInvitees {
		user, err := s.userServiceClient.GetUserByUUID(ctx, classroomInvitees[i].UUID)
		if err != nil {
			return nil, nil, err
		}
		classroomInvitees[i].Name = user.Name
	}

	return classroomParticipants, classroomInvitees, nil
}

func (s *ClassroomParticipantService) UpdateParticipant(ctx context.Context, payload *domain.UpdateParticipantParams) (*domain.Participant, error) {
	tx, err := s.transactionRepository.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	userAccessType, err := s.classroomParticipantRepository.GetParticipantAccessType(ctx, tx, payload.ClassroomUUID, payload.UserUUID)
	if err != nil {
		return nil, err
	}

	if userAccessType != domain.Owner {
		return nil, domain.WrapError(ctx, ErrUserNoRights, domain.Forbidden)
	}

	participantAccessType, err := s.classroomParticipantRepository.GetParticipantAccessType(ctx, tx, payload.ClassroomUUID, payload.ParticipantUUID)
	if err != nil {
		return nil, err
	}

	if participantAccessType == domain.Owner {
		return nil, domain.WrapError(ctx, ErrUserNoRights, domain.Forbidden)
	}

	updatedParticipant, err := s.classroomParticipantRepository.UpdateParticipant(ctx, tx, payload)
	if err != nil {
		return nil, err
	}

	user, err := s.userServiceClient.GetUserByUUID(ctx, updatedParticipant.UUID)
	if err != nil {
		return nil, err
	}
	updatedParticipant.Name = user.Name

	if err := tx.Commit(ctx); err != nil {
		return nil, domain.WrapError(ctx, err, domain.InternalError)
	}

	return updatedParticipant, nil
}

func (s *ClassroomParticipantService) DeleteParticipant(ctx context.Context, payload *domain.DeleteParticipantParams) error {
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

	participantAccessType, err := s.classroomParticipantRepository.GetParticipantAccessType(ctx, tx, payload.ClassroomUUID, payload.ParticipantUUID)
	if err != nil {
		return err
	}

	if participantAccessType == domain.Owner {
		return domain.WrapError(ctx, ErrUserNoRights, domain.Forbidden)
	}

	err = s.classroomParticipantRepository.DeleteParticipant(ctx, tx, payload)
	if err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.WrapError(ctx, err, domain.InternalError)
	}

	return nil
}

func (s *ClassroomParticipantService) LeaveClassroom(ctx context.Context, payload *domain.LeaveClassroomParams) error {
	tx, err := s.transactionRepository.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	userAccessType, err := s.classroomParticipantRepository.GetParticipantAccessType(ctx, tx, payload.ClassroomUUID, payload.UserUUID)
	if err != nil {
		return err
	}

	if userAccessType == domain.Owner {
		return domain.WrapError(ctx, ErrUserNoRights, domain.Forbidden)
	}

	err = s.classroomParticipantRepository.LeaveClassroom(ctx, tx, payload)
	if err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.WrapError(ctx, err, domain.InternalError)
	}

	return nil
}
