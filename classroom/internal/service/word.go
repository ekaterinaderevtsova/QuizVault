package service

import (
	"classroom/internal/domain"
	"context"
	"fmt"

	"github.com/google/uuid"
)

type IWordRepository interface {
	GetAllWordsFromModule(ctx context.Context, moduleUUID uuid.UUID) ([]domain.Word, error)
	GetWordsForExercise(ctx context.Context, payload *domain.CreateExercisePayload) (*domain.WordsForExercise, error)
	GetWordsBySubstring(ctx context.Context, payload *domain.FindWordPayload) ([]domain.FoundWord, error)
	GetWordsCountByModuleUUID(ctx context.Context, tx domain.Tx, moduleUUID uuid.UUID) (int, error)
	CreateWord(ctx context.Context, tx domain.Tx, payload *domain.CreateWordPayload) (*domain.Word, error)
	UpdateWord(ctx context.Context, tx domain.Tx, payload *domain.UpdateWordPayload) (*domain.Word, error)
	DeleteWord(ctx context.Context, tx domain.Tx, wordUUID uuid.UUID) error
	CopyWord(ctx context.Context, tx domain.Tx, payload *domain.CopyWordPayload) error
}

type IWordClient interface {
	GenerateDefinition(ctx context.Context, payload *domain.GenerateWordDetailsPayload, level domain.Level) (*domain.GenerateDefinition, error)
	GenerateExample(ctx context.Context, payload *domain.GenerateWordDetailsPayload, level domain.Level) (*domain.GenerateExample, error)
}

type WordService struct {
	wordRepository                 IWordRepository
	wordAIClient                   IWordClient
	classroomRepository            IClassroomRepository
	classroomParticipantRepository IClassroomParticipantRepository
	transactionRepository          ITransactionRepository
}

func NewWordService(
	wordRepository IWordRepository,
	wordAIClient IWordClient,
	classroomRepository IClassroomRepository,
	classroomParticipantRepository IClassroomParticipantRepository,
	transactionRepository ITransactionRepository,
) *WordService {
	return &WordService{wordRepository, wordAIClient, classroomRepository, classroomParticipantRepository, transactionRepository}
}

func (s *WordService) CreateWord(ctx context.Context, payload *domain.CreateWordPayload) (*domain.Word, error) {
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

	wordsCount, err := s.wordRepository.GetWordsCountByModuleUUID(ctx, tx, payload.ModuleUUID)
	if err != nil {
		return nil, err
	}

	err = s.checkWordLimit(ctx, wordsCount)
	if err != nil {
		return nil, err
	}

	newWord, err := s.wordRepository.CreateWord(ctx, tx, payload)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, domain.WrapError(ctx, err, domain.InternalError)
	}

	return newWord, nil
}

func (s *WordService) GetAllWordsFromModule(ctx context.Context, payload *domain.GetAllWordsPayload) ([]domain.Word, error) {
	isParticipant, err := s.classroomParticipantRepository.GetIsParticipantInClassroom(ctx, payload.UserUUID, payload.ClassroomUUID)
	if err != nil {
		return nil, err
	}

	if !isParticipant {
		return nil, domain.WrapError(ctx, ErrUserNoRights, domain.Forbidden)
	}

	words, err := s.wordRepository.GetAllWordsFromModule(ctx, payload.ModuleUUID)
	if err != nil {
		return nil, err
	}
	return words, nil
}

func (s *WordService) DeleteWord(ctx context.Context, payload *domain.DeleteWordPayload) error {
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

	err = s.wordRepository.DeleteWord(ctx, tx, payload.WordUUID)
	if err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.WrapError(ctx, err, domain.InternalError)
	}

	return nil
}

func (s *WordService) UpdateWord(ctx context.Context, updateWordPayload *domain.UpdateWordPayload) (*domain.Word, error) {
	tx, err := s.transactionRepository.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	userAccessType, err := s.classroomParticipantRepository.GetParticipantAccessType(
		ctx,
		tx,
		updateWordPayload.ClassroomUUID,
		updateWordPayload.UserUUID,
	)
	if err != nil {
		return nil, err
	}

	if userAccessType == domain.Viewer {
		return nil, domain.WrapError(ctx, ErrUserNoRights, domain.Forbidden)
	}

	updatedWord, err := s.wordRepository.UpdateWord(ctx, tx, updateWordPayload)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, domain.WrapError(ctx, err, domain.InternalError)
	}

	return updatedWord, nil
}

func (s *WordService) CopyWord(ctx context.Context, payload *domain.CopyWordPayload) error {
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

	wordsCount, err := s.wordRepository.GetWordsCountByModuleUUID(ctx, tx, payload.ModuleUUID)
	if err != nil {
		return err
	}

	err = s.checkWordLimit(ctx, wordsCount)
	if err != nil {
		return err
	}

	err = s.wordRepository.CopyWord(ctx, tx, payload)
	if err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.WrapError(ctx, err, domain.InternalError)
	}

	return nil
}

func (s *WordService) GenerateDefinition(ctx context.Context, payload *domain.GenerateWordDetailsPayload) (*domain.GenerateDefinition, error) {
	level, err := s.classroomRepository.GetClassroomLevel(ctx, payload.ClassroomUUID)
	if err != nil {
		return nil, err
	}

	definition, err := s.wordAIClient.GenerateDefinition(ctx, payload, level)
	if err != nil {
		return nil, err
	}
	return definition, nil
}

func (s *WordService) GenerateExample(ctx context.Context, payload *domain.GenerateWordDetailsPayload) (*domain.GenerateExample, error) {
	level, err := s.classroomRepository.GetClassroomLevel(ctx, payload.ClassroomUUID)
	if err != nil {
		return nil, err
	}

	example, err := s.wordAIClient.GenerateExample(ctx, payload, level)
	if err != nil {
		return nil, err
	}
	return example, nil
}

func (s *WordService) FindWord(ctx context.Context, payload *domain.FindWordPayload) ([]domain.FoundWord, error) {
	return s.wordRepository.GetWordsBySubstring(ctx, payload)
}

func (s *WordService) checkWordLimit(ctx context.Context, wordsCount int) error {
	if wordsCount >= 20 {
		return domain.WrapError(ctx, fmt.Errorf("word limit in module exceeded"), domain.Forbidden)
	}
	return nil
}
