package service

import (
	"classroom/internal/converter"
	"classroom/internal/domain"
	"context"
	"log/slog"
)

// type IExerciseRepository interface {
// 	CreateExercise(ctx context.Context, exerciseSentences []domain.ExercisePayload) ([]domain.Exercise, error)
// }

type IExerciseClient interface {
	CreateExerciseWithAI(ctx context.Context, payload *domain.CreateExerciseParams) (*domain.ExerciseCollection, error)
}

type ExerciseService struct {
	// exerciseRepository IExerciseRepository
	exerciseAIClient               IExerciseClient
	wordRepository                 IWordRepository
	classroomParticipantRepository IClassroomParticipantRepository
	classroomRepository            IClassroomRepository
}

func NewExerciseService(wordRepository IWordRepository, exerciseAIClient IExerciseClient, classroomRepository IClassroomRepository, classroomParticipantRepository IClassroomParticipantRepository) *ExerciseService {
	return &ExerciseService{
		// exerciseRepository: exerciseRepository,
		exerciseAIClient:               exerciseAIClient,
		wordRepository:                 wordRepository,
		classroomRepository:            classroomRepository,
		classroomParticipantRepository: classroomParticipantRepository,
	}
}

func (es *ExerciseService) CreateExercise(ctx context.Context, payload *domain.CreateExercisePayload) (*domain.ExerciseCollection, error) {
	isParticipant, err := es.classroomParticipantRepository.GetIsParticipantInClassroom(ctx, payload.UserUUID, payload.ClassroomUUID)
	if err != nil {
		return nil, err
	}

	if !isParticipant {
		return nil, domain.WrapError(ctx, ErrUserNoRights, domain.Forbidden)
	}

	type classroomResult struct {
		level domain.Level
		err   error
	}
	type wordsResult struct {
		words *domain.WordsForExercise
		err   error
	}

	classroomCh := make(chan classroomResult, 1)
	wordsCh := make(chan wordsResult, 1)

	go func() {
		classroomLevel, err := es.classroomRepository.GetClassroomLevel(ctx, payload.ClassroomUUID)
		classroomCh <- classroomResult{level: classroomLevel, err: err}
	}()

	go func() {
		words, err := es.wordRepository.GetWordsForExercise(ctx, payload)
		wordsCh <- wordsResult{words: words, err: err}
	}()

	classroomRes := <-classroomCh
	wordsRes := <-wordsCh

	if classroomRes.err != nil {
		slog.Error("failed to get classroom level", "error", classroomRes.err)
		return nil, classroomRes.err
	}
	if wordsRes.err != nil {
		slog.Error("failed to get words for exercise", "error", wordsRes.err)
		return nil, wordsRes.err
	}

	exercises, err := es.exerciseAIClient.CreateExerciseWithAI(
		ctx,
		converter.ToCreateExerciseParams(payload, wordsRes.words, classroomRes.level),
	)
	if err != nil {
		return nil, err
	}
	return exercises, nil
}
