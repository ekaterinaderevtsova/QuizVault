package converter

import (
	"classroom/internal/domain"
	"classroom/internal/transport/http/dto"

	"github.com/google/uuid"
)

func ToCreateExercisePayloadFromHandler(userUUID, moduleUUID, classroomUUID uuid.UUID) *domain.CreateExercisePayload {
	return &domain.CreateExercisePayload{
		UserUUID:      userUUID,
		ModuleUUID:    moduleUUID,
		ClassroomUUID: classroomUUID,
	}
}

func ToCreateExerciseParams(exerciseInfo *domain.CreateExercisePayload, words *domain.WordsForExercise, level domain.Level) *domain.CreateExerciseParams {
	return &domain.CreateExerciseParams{
		ExerciseInfo: exerciseInfo,
		Words:        words,
		Level:        level,
	}
}

func ToCreateExerciseResponseFromService(exercises *domain.ExerciseCollection) *dto.ExerciseCollection {
	exerciseCollection := make([]dto.Exercise, 0, len(exercises.Exercises))
	for _, domainExercise := range exercises.Exercises {
		exerciseCollection = append(exerciseCollection, dto.Exercise{
			UUID:     domainExercise.UUID.String(),
			Sentence: domainExercise.Sentence,
			Answer:   domainExercise.Answer,
		})
	}
	return &dto.ExerciseCollection{
		Exercises: exerciseCollection,
		Words:     exercises.Words,
	}
}

func ToExerciseWithWordsCollection(exercises *domain.ExerciseCollection, words *domain.WordsForExercise) *domain.ExerciseWithWordsCollection {
	wordsStr := make([]string, 0, len(words.Words))
	for _, word := range words.Words {
		wordsStr = append(wordsStr, word.Word)
	}

	return &domain.ExerciseWithWordsCollection{
		Exercises: *exercises,
		Words:     wordsStr,
	}

}

// func ToCreateExerciseServiceFromCLient(exercises []domain.ExercisePayload) []domain.Exercise {
// 	exerciseCollection := make([]domain.Exercise, 0, len(exercises))
// 	for _, domainExercise := range exercises {

// 	}
// }
