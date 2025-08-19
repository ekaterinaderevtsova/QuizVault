package repository

import (
	"classroom/internal/domain"
	customerror "classroom/internal/infrastructure/repository/custom_error"
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type ExerciseRepository struct {
	db *pgxpool.Pool
}

func NewExerciseRepository(db *pgxpool.Pool) *ExerciseRepository {
	return &ExerciseRepository{db: db}
}

func (er *ExerciseRepository) CreateExercise(ctx context.Context, payload []domain.ExercisePayload) ([]domain.Exercise, error) {
	newExercises := make([]domain.Exercise, len(payload))

	for i, exerciseSentence := range payload {
		err := er.db.QueryRow(ctx, `
    		INSERT INTO exercises (sentence, answer)
     		VALUES ($1, $2)
      		RETURNING uuid, sentence, answer;
       		`, exerciseSentence.Sentence, exerciseSentence.Answer).
			Scan(&newExercises[i].UUID, &newExercises[i].Sentence, &newExercises[i].Answer)
		if err != nil {
			return nil, customerror.HandleErrorWithContext(ctx, err)
		}
	}

	return newExercises, nil
}
