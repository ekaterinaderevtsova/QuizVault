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

type ModuleRepository struct {
	db *pgxpool.Pool
}

func NewModuleRepositoryy(db *pgxpool.Pool) *ModuleRepository {
	return &ModuleRepository{db: db}
}

func (mr *ModuleRepository) GetAllModules(ctx context.Context, classroomUUID uuid.UUID) ([]domain.Module, error) {
	modules := []domain.Module{}

	rows, err := mr.db.Query(ctx, `
	SELECT
    	modules.uuid,
    	modules.name,
    	modules.classroom_uuid,
     	COALESCE(word_counts.word_count, 0) AS word_count
    FROM modules
    	LEFT JOIN (
		    SELECT module_uuid, COUNT(*) AS word_count
		    FROM words
		    GROUP BY module_uuid
		) word_counts ON modules.uuid = word_counts.module_uuid
	WHERE modules.classroom_uuid = $1
	ORDER BY modules.created_at DESC;
		`, classroomUUID)
	if err != nil {
		return nil, customerror.HandleErrorWithContext(ctx, err)
	}
	defer rows.Close()

	for rows.Next() {
		var module domain.Module
		err := rows.Scan(&module.UUID, &module.Name, &module.ClassroomUUID, &module.WordCount)
		if err != nil {
			return nil, customerror.HandleErrorWithContext(ctx, err)
		}
		modules = append(modules, module)
	}

	if err := rows.Err(); err != nil {
		return nil, customerror.HandleErrorWithContext(ctx, err)
	}
	return modules, nil
}

func (mr *ModuleRepository) CreateModule(ctx context.Context, tx domain.Tx, payload *domain.CreateModulePayload) (*domain.Module, error) {
	pgxTx, ok := tx.(pgx.Tx)
	if !ok {
		return nil, domain.WrapError(ctx, fmt.Errorf("Invalid transaction type"), domain.InternalError)
	}
	var newModule domain.Module
	err := pgxTx.QueryRow(ctx, `
		INSERT INTO modules (classroom_uuid, name)
		VALUES ($1, $2)
		RETURNING
			uuid,
			name,
			classroom_uuid,
			0
	`, payload.ClassroomUUID, payload.Name).
		Scan(&newModule.UUID, &newModule.Name, &newModule.ClassroomUUID, &newModule.WordCount)
	if err != nil {
		return nil, customerror.HandleErrorWithContext(ctx, err)
	}
	return &newModule, nil
}

func (mr *ModuleRepository) UpdateModule(ctx context.Context, tx domain.Tx, payload *domain.UpdateModulePayload) (*domain.Module, error) {
	pgxTx, ok := tx.(pgx.Tx)
	if !ok {
		return nil, domain.WrapError(ctx, fmt.Errorf("Invalid transaction type"), domain.InternalError)
	}
	var updatedModule domain.Module
	err := pgxTx.QueryRow(ctx, `
		UPDATE modules
		SET name = $1,
		updated_at = $2
		WHERE uuid = $3
		RETURNING
			uuid,
			name,
			classroom_uuid,
			(SELECT COUNT(*) FROM words WHERE module_uuid = $3);
		`,
		payload.Name,
		time.Now(),
		payload.ModuleUUID).
		Scan(&updatedModule.UUID, &updatedModule.Name, &updatedModule.ClassroomUUID, &updatedModule.WordCount)
	if err != nil {
		return nil, customerror.HandleErrorWithContext(ctx, err)
	}
	return &updatedModule, nil
}

func (mr *ModuleRepository) DeleteModule(ctx context.Context, tx domain.Tx, moduleUUID uuid.UUID) error {
	pgxTx, ok := tx.(pgx.Tx)
	if !ok {
		return domain.WrapError(ctx, fmt.Errorf("Invalid transaction type"), domain.InternalError)
	}
	_, err := pgxTx.Exec(ctx, `
		DELETE FROM modules
		WHERE uuid = $1;
		`, moduleUUID)
	if err != nil {
		return customerror.HandleErrorWithContext(ctx, err)
	}
	return nil
}
