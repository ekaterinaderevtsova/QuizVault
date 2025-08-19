package repository

import (
	"classroom/internal/domain"
	customerror "classroom/internal/infrastructure/repository/custom_error"
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type WordRepository struct {
	db *pgxpool.Pool
}

func NewWordRepository(db *pgxpool.Pool) *WordRepository {
	return &WordRepository{db: db}
}

func (r *WordRepository) CreateWord(ctx context.Context, tx domain.Tx, payload *domain.CreateWordPayload) (*domain.Word, error) {
	pgxTx, ok := tx.(pgx.Tx)
	if !ok {
		return nil, domain.WrapError(ctx, fmt.Errorf("Invalid transaction type"), domain.InternalError)
	}
	var newWord domain.Word
	err := pgxTx.QueryRow(
		ctx,
		`
    	INSERT INTO words (
     		module_uuid,
       		word,
         	example,
         	definition,
           	type)
        VALUES ($1, $2, $3, $4, $5)
        RETURNING
        	uuid,
         	module_uuid,
          	word,
           	example,
            definition,
            type;
       	`,
		payload.ModuleUUID,
		payload.Word,
		payload.Example,
		payload.Definition,
		payload.Type,
	).Scan(
		&newWord.UUID,
		&newWord.ModuleUUID,
		&newWord.Word,
		&newWord.Example,
		&newWord.Definition,
		&newWord.Type,
	)
	if err != nil {
		return nil, customerror.HandleErrorWithContext(ctx, err)
	}
	return &newWord, nil
}

func (r *WordRepository) GetAllWordsFromModule(ctx context.Context, moduleUUID uuid.UUID) ([]domain.Word, error) {
	rows, err := r.db.Query(ctx, `
		SELECT
			uuid,
	 		module_uuid,
			word,
			example,
			definition,
			type
		FROM words
		WHERE module_uuid = $1
		ORDER BY created_at DESC;
		`, moduleUUID.String())
	if err != nil {
		return nil, customerror.HandleErrorWithContext(ctx, err)
	}
	defer rows.Close()

	words := []domain.Word{}
	for rows.Next() {
		var word domain.Word
		err := rows.Scan(&word.UUID, &word.ModuleUUID, &word.Word, &word.Example, &word.Definition, &word.Type)
		if err != nil {
			return nil, customerror.HandleErrorWithContext(ctx, err)
		}
		words = append(words, word)
	}

	if err := rows.Err(); err != nil {
		return nil, customerror.HandleErrorWithContext(ctx, err)
	}
	return words, nil
}

func (r *WordRepository) DeleteWord(ctx context.Context, tx domain.Tx, wordUUID uuid.UUID) error {
	pgxTx, ok := tx.(pgx.Tx)
	if !ok {
		return domain.WrapError(ctx, fmt.Errorf("Invalid transaction type"), domain.InternalError)
	}
	_, err := pgxTx.Exec(ctx, `
		DELETE FROM words
		WHERE uuid = $1;
		`, wordUUID)
	if err != nil {
		return customerror.HandleErrorWithContext(ctx, err)
	}
	return nil
}

func (r *WordRepository) UpdateWord(ctx context.Context, tx domain.Tx, payload *domain.UpdateWordPayload) (*domain.Word, error) {
	pgxTx, ok := tx.(pgx.Tx)
	if !ok {
		return nil, domain.WrapError(ctx, fmt.Errorf("Invalid transaction type"), domain.InternalError)
	}
	var updatedWord domain.Word
	err := pgxTx.QueryRow(ctx, `
		UPDATE words
		SET word = COALESCE($1, word),
			example = COALESCE($2, example),
			definition = COALESCE($3, definition),
			type = COALESCE($4, type),
			updated_at = $5
		WHERE uuid = $6
		RETURNING
			uuid,
			module_uuid,
			word, example,
			definition,
			type;
		`,
		payload.Word,
		payload.Example,
		payload.Definition,
		payload.Type,
		time.Now(),
		payload.UUID).
		Scan(
			&updatedWord.UUID,
			&updatedWord.ModuleUUID,
			&updatedWord.Word,
			&updatedWord.Example,
			&updatedWord.Definition,
			&updatedWord.Type,
		)
	if err != nil {
		return nil, customerror.HandleErrorWithContext(ctx, err)
	}
	return &updatedWord, nil
}

func (r *WordRepository) CopyWord(ctx context.Context, tx domain.Tx, payload *domain.CopyWordPayload) error {
	pgxTx, ok := tx.(pgx.Tx)
	if !ok {
		return domain.WrapError(ctx, fmt.Errorf("Invalid transaction type"), domain.InternalError)
	}
	_, err := pgxTx.Exec(
		ctx,
		`
    	INSERT INTO words (
    	    module_uuid,
    	    word,
    	    example,
    	    definition,
    	    type)
    	SELECT
    	    $1,
    	    word,
    	    example,
    	    definition,
    	    type
    	FROM
    	    words
    	WHERE
    	    uuid = $2;
    `,
		payload.ModuleUUID,
		payload.WordUUID,
	)
	if err != nil {
		return customerror.HandleErrorWithContext(ctx, err)
	}
	return nil
}

func (r *WordRepository) GetWordsForExercise(ctx context.Context, payload *domain.CreateExercisePayload) (*domain.WordsForExercise, error) {
	const query = `
		SELECT
			word,
			type
		FROM words
		WHERE module_uuid = $1
		ORDER BY RANDOM();`

	rows, err := r.db.Query(ctx, query, payload.ModuleUUID)
	if err != nil {
		return nil, customerror.HandleErrorWithContext(ctx, err)
	}
	defer rows.Close()

	var words []domain.WordForExercise
	for rows.Next() {
		var word domain.WordForExercise
		err := rows.Scan(&word.Word, &word.Type)
		if err != nil {
			return nil, customerror.HandleErrorWithContext(ctx, err)
		}
		words = append(words, word)
	}

	if err := rows.Err(); err != nil {
		return nil, customerror.HandleErrorWithContext(ctx, err)
	}

	if len(words) == 0 {
		return nil, domain.WrapError(ctx, fmt.Errorf("No words found"), domain.NotFound)
	}

	return &domain.WordsForExercise{Words: words, WordsCount: len(words)}, nil
}

func (r *WordRepository) GetWordsBySubstring(ctx context.Context, payload *domain.FindWordPayload) ([]domain.FoundWord, error) {
	const query = `
	SELECT
	    words.uuid,
	    words.word,
	    words.module_uuid,
	    modules.name AS module_name,
	    modules.classroom_uuid,
	    classrooms.name AS classroom_name,
	    words.type
	FROM words
	JOIN modules ON words.module_uuid = modules.uuid
	JOIN classrooms ON classrooms.uuid = modules.classroom_uuid
	JOIN classroom_participants ON classroom_participants.classroom_uuid = modules.classroom_uuid
	    AND classroom_participants.participant_uuid = $1
	WHERE words.word ~* ('\m' || regexp_replace($2, '([\\\\.*+?^$|(){}\[\]-])', '\\\1', 'g'))
	ORDER BY words.created_at DESC
	LIMIT 15;`

	rows, err := r.db.Query(ctx, query, payload.UserUUID, payload.Word)
	if err != nil {
		return nil, customerror.HandleErrorWithContext(ctx, err)
	}
	defer rows.Close()

	var foundWords []domain.FoundWord
	for rows.Next() {
		var foundWord domain.FoundWord
		err := rows.Scan(
			&foundWord.UUID,
			&foundWord.Word,
			&foundWord.ModuleUUID,
			&foundWord.ModuleName,
			&foundWord.ClassroomUUID,
			&foundWord.ClassroomName,
			&foundWord.Type,
		)
		if err != nil {
			return nil, customerror.HandleErrorWithContext(ctx, err)
		}
		foundWords = append(foundWords, foundWord)
	}

	if rows.Err() != nil {
		return nil, customerror.HandleErrorWithContext(ctx, err)
	}

	return foundWords, nil
}

func (r *WordRepository) GetWordsCountByModuleUUID(ctx context.Context, tx domain.Tx, moduleUUID uuid.UUID) (int, error) {
	pgxTx, ok := tx.(pgx.Tx)
	if !ok {
		return 0, domain.WrapError(ctx, fmt.Errorf("Invalid transaction type"), domain.InternalError)
	}

	_, err := pgxTx.Exec(ctx, `
		SELECT 1
		FROM modules
		WHERE uuid = $1
		FOR UPDATE;
	`, moduleUUID)
	if err != nil {
		return 0, customerror.HandleErrorWithContext(ctx, err)
	}

	var wordsCount int
	err = pgxTx.QueryRow(ctx, `
    	SELECT count(*)
    	FROM words
    	WHERE module_uuid = $1;
    `, moduleUUID).Scan(&wordsCount)
	if err != nil {
		return 0, customerror.HandleErrorWithContext(ctx, err)
	}
	return wordsCount, nil
}
