package service

import (
	"classroom/internal/converter"
	"classroom/internal/domain"
	"context"

	"github.com/google/uuid"
)

type IClassroomRepository interface {
	GetAllClassrooms(ctx context.Context, userUUID uuid.UUID) ([]domain.ClassroomForUser, error)
	CreateClassroom(ctx context.Context, tx domain.Tx, payload *domain.CreateClassroomPayload) (*domain.Classroom, error)
	DeleteClassroom(ctx context.Context, tx domain.Tx, classroomUUID uuid.UUID) error
	UpdateClassroom(ctx context.Context, tx domain.Tx, payload *domain.UpdateClassroomPayload) (*domain.ClassroomForUser, error)
	GetClassroomLevel(ctx context.Context, classroomUUID uuid.UUID) (domain.Level, error)
}

type ITransactionRepository interface {
	Begin(ctx context.Context) (domain.Tx, error)
}

type ClassroomService struct {
	classroomRepository            IClassroomRepository
	classroomParticipantRepository IClassroomParticipantRepository
	transactionRepository          ITransactionRepository
}

func NewClassroomService(
	classroomRepository IClassroomRepository,
	classroomParticipantRepository IClassroomParticipantRepository,
	transactionRepository ITransactionRepository,
) *ClassroomService {
	return &ClassroomService{classroomRepository, classroomParticipantRepository, transactionRepository}
}

func (s *ClassroomService) GetAllClassrooms(ctx context.Context, userUUID uuid.UUID) ([]domain.ClassroomForUser, error) {
	return s.classroomRepository.GetAllClassrooms(ctx, userUUID)
}

func (s *ClassroomService) CreateClassroom(ctx context.Context, payload *domain.CreateClassroomPayload) (*domain.ClassroomForUser, error) {
	tx, err := s.transactionRepository.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	newClassroom, err := s.classroomRepository.CreateClassroom(ctx, tx, payload)
	if err != nil {
		return nil, err
	}

	newParticipant, err := s.classroomParticipantRepository.AddParticipant(
		ctx,
		tx,
		converter.ToAddParticipantParams(newClassroom.UUID, payload.CreatorUUID, domain.Owner),
	)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, domain.WrapError(ctx, err, domain.InternalError)
	}

	return converter.ToClassroomForUser(newClassroom, newParticipant), nil
}

func (s *ClassroomService) UpdateClassroom(ctx context.Context, payload *domain.UpdateClassroomPayload) (*domain.ClassroomForUser, error) {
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

	classroomForUser, err := s.classroomRepository.UpdateClassroom(ctx, tx, payload)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, domain.WrapError(ctx, err, domain.InternalError)
	}

	return classroomForUser, nil
}

func (s *ClassroomService) DeleteClassroom(ctx context.Context, payload *domain.DeleteClassroomPayload) error {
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

	err = s.classroomRepository.DeleteClassroom(ctx, tx, payload.ClassroomUUID)
	if err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.WrapError(ctx, err, domain.InternalError)
	}

	return nil
}
