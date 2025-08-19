package service

import (
	"classroom/internal/domain"
	"context"

	"github.com/google/uuid"
)

type IModuleRepository interface {
	GetAllModules(ctx context.Context, classroomUUID uuid.UUID) ([]domain.Module, error)
	CreateModule(ctx context.Context, tx domain.Tx, payload *domain.CreateModulePayload) (*domain.Module, error)
	UpdateModule(ctx context.Context, tx domain.Tx, payload *domain.UpdateModulePayload) (*domain.Module, error)
	DeleteModule(ctx context.Context, tx domain.Tx, moduleUUID uuid.UUID) error
}

type ModuleService struct {
	moduleRepository               IModuleRepository
	classroomParticipantRepository IClassroomParticipantRepository
	classroomRepository            IClassroomRepository
	transactionRepository          ITransactionRepository
}

func NewModuleService(
	moduleRepository IModuleRepository,
	classroomParticipantRepository IClassroomParticipantRepository,
	classroomRepository IClassroomRepository,
	transactionRepository ITransactionRepository,
) *ModuleService {
	return &ModuleService{moduleRepository, classroomParticipantRepository, classroomRepository, transactionRepository}
}

func (s *ModuleService) GetAllModules(ctx context.Context, payload *domain.GetAllModulesPayload) ([]domain.Module, error) {
	isParticipant, err := s.classroomParticipantRepository.GetIsParticipantInClassroom(ctx, payload.UserUUID, payload.ClassroomUUID)
	if err != nil {
		return nil, err
	}

	if !isParticipant {
		return nil, domain.WrapError(ctx, ErrUserNoRights, domain.Forbidden)
	}

	modules, err := s.moduleRepository.GetAllModules(ctx, payload.ClassroomUUID)
	if err != nil {
		return nil, err
	}
	return modules, nil
}

func (s *ModuleService) CreateModule(ctx context.Context, payload *domain.CreateModulePayload) (*domain.Module, error) {
	tx, err := s.transactionRepository.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	userAccessType, err := s.classroomParticipantRepository.GetParticipantAccessType(ctx, tx, payload.ClassroomUUID, payload.UserUUID)
	if err != nil {
		return nil, err
	}
	if userAccessType == domain.Viewer {
		return nil, domain.WrapError(ctx, ErrUserNoRights, domain.Forbidden)
	}

	newModule, err := s.moduleRepository.CreateModule(ctx, tx, payload)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, domain.WrapError(ctx, err, domain.InternalError)
	}

	return newModule, nil
}

func (s *ModuleService) UpdateModule(ctx context.Context, payload *domain.UpdateModulePayload) (*domain.Module, error) {
	tx, err := s.transactionRepository.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	userAccessType, err := s.classroomParticipantRepository.GetParticipantAccessType(ctx, tx, payload.ClassroomUUID, payload.UserUUID)
	if err != nil {
		return nil, err
	}

	if userAccessType == domain.Viewer {
		return nil, domain.WrapError(ctx, ErrUserNoRights, domain.Forbidden)
	}

	updatedModule, err := s.moduleRepository.UpdateModule(ctx, tx, payload)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, domain.WrapError(ctx, err, domain.InternalError)
	}

	return updatedModule, nil
}

func (s *ModuleService) DeleteModule(ctx context.Context, payload *domain.DeleteModulePayload) error {
	tx, err := s.transactionRepository.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	userAccessType, err := s.classroomParticipantRepository.GetParticipantAccessType(ctx, tx, payload.ClassroomUUID, payload.UserUUID)
	if err != nil {
		return err
	}

	if userAccessType == domain.Viewer {
		return domain.WrapError(ctx, ErrUserNoRights, domain.Forbidden)
	}

	err = s.moduleRepository.DeleteModule(ctx, tx, payload.ModuleUUID)
	if err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.WrapError(ctx, err, domain.InternalError)
	}

	return nil
}
