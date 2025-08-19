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

type ClassroomRepository struct {
	db *pgxpool.Pool
}

func NewClassroomRepository(db *pgxpool.Pool) *ClassroomRepository {
	return &ClassroomRepository{db: db}
}

func (cr *ClassroomRepository) GetAllClassrooms(ctx context.Context, userUUID uuid.UUID) ([]domain.ClassroomForUser, error) {
	classrooms := []domain.ClassroomForUser{}
	rows, err := cr.db.Query(ctx, `
	SELECT
    	c.uuid,
     	c.name,
      	c.level,
      	cp.access_type,
       	COALESCE(mc.module_count, 0) AS module_count,
        COALESCE(pc.participant_count, 0) AS participant_count
    FROM classrooms c
    INNER JOIN classroom_participants cp
    ON c.uuid = cp.classroom_uuid
    LEFT JOIN (
        SELECT classroom_uuid, COUNT(*) AS module_count
        FROM modules
        GROUP BY classroom_uuid
    ) mc
        ON c.uuid = mc.classroom_uuid
    LEFT JOIN (
        SELECT classroom_uuid, COUNT(*) AS participant_count
        FROM classroom_participants
        GROUP BY classroom_uuid
    ) pc
        ON c.uuid = pc.classroom_uuid
    WHERE cp.participant_uuid = $1
    ORDER BY c.created_at DESC;
		`, userUUID)
	if err != nil {
		return nil, customerror.HandleErrorWithContext(ctx, err)
	}
	defer rows.Close()

	for rows.Next() {
		var classroom domain.ClassroomForUser
		err := rows.Scan(&classroom.UUID, &classroom.Name, &classroom.Level, &classroom.UserAccessType, &classroom.ModuleCount, &classroom.ParticipantCount)
		if err != nil {
			return nil, customerror.HandleErrorWithContext(ctx, err)
		}
		classrooms = append(classrooms, classroom)
	}

	if err := rows.Err(); err != nil {
		return nil, customerror.HandleErrorWithContext(ctx, err)
	}
	return classrooms, nil
}

func (cr *ClassroomRepository) CreateClassroom(ctx context.Context, tx domain.Tx, payload *domain.CreateClassroomPayload) (*domain.Classroom, error) {
	pgxTx, ok := tx.(pgx.Tx)
	if !ok {
		return nil, domain.WrapError(ctx, fmt.Errorf("Invalid transaction type"), domain.InternalError)
	}
	var newClassroom domain.Classroom
	err := pgxTx.QueryRow(ctx, `
		INSERT INTO classrooms (name, level)
		VALUES ($1, $2)
		RETURNING
	    	uuid,
	    	name,
	    	level,
	    	0 AS module_count;
       	`, payload.ClassroomName, payload.ClassroomLevel).
		Scan(&newClassroom.UUID, &newClassroom.Name, &newClassroom.Level, &newClassroom.ModuleCount)
	if err != nil {
		return nil, customerror.HandleErrorWithContext(ctx, err)
	}
	return &newClassroom, nil
}

func (cr *ClassroomRepository) DeleteClassroom(ctx context.Context, tx domain.Tx, classroomUUID uuid.UUID) error {
	pgxTx, ok := tx.(pgx.Tx)
	if !ok {
		return domain.WrapError(ctx, fmt.Errorf("Invalid transaction type"), domain.InternalError)
	}
	_, err := pgxTx.Exec(ctx, `
		DELETE FROM classrooms
		WHERE uuid = $1;
		`, classroomUUID)
	if err != nil {
		return customerror.HandleErrorWithContext(ctx, err)
	}
	return nil
}

func (cr *ClassroomRepository) UpdateClassroom(ctx context.Context, tx domain.Tx, payload *domain.UpdateClassroomPayload) (*domain.ClassroomForUser, error) {
	pgxTx, ok := tx.(pgx.Tx)
	if !ok {
		return nil, domain.WrapError(ctx, fmt.Errorf("Invalid transaction type"), domain.InternalError)
	}
	var updatedClassroom domain.ClassroomForUser
	err := pgxTx.QueryRow(ctx, `
		UPDATE classrooms
		SET name = COALESCE($1, name),
    		level = COALESCE($2, level),
    		updated_at = $3
    	WHERE uuid = $4
    	RETURNING
    		uuid,
    		name,
    	  	level,
    	  	(SELECT COUNT(*) FROM modules WHERE classroom_uuid = classrooms.uuid) AS module_count,
        	(SELECT access_type FROM classroom_participants WHERE classroom_uuid = classrooms.uuid AND participant_uuid = $5) AS user_access_type,
         	(SELECT COUNT(*) FROM classroom_participants WHERE classroom_uuid = classrooms.uuid) AS participants_count;
		`,
		payload.Name,
		payload.Level,
		time.Now(),
		payload.ClassroomUUID,
		payload.UserUUID).
		Scan(&updatedClassroom.UUID, &updatedClassroom.Name, &updatedClassroom.Level, &updatedClassroom.ModuleCount, &updatedClassroom.UserAccessType, &updatedClassroom.ParticipantCount)
	if err != nil {
		return nil, customerror.HandleErrorWithContext(ctx, err)
	}
	return &updatedClassroom, nil
}

func (cr *ClassroomRepository) GetClassroomLevel(ctx context.Context, classroomUUID uuid.UUID) (domain.Level, error) {
	var level domain.Level
	err := cr.db.QueryRow(ctx, `
		SELECT level
		FROM classrooms
		WHERE uuid = $1;
	`, classroomUUID).Scan(&level)
	if err != nil {
		return domain.A1, customerror.HandleErrorWithContext(ctx, err)
	}
	return level, nil
}
