package repository

import (
	"classroom/internal/domain"
	customerror "classroom/internal/infrastructure/repository/custom_error"
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ClassroomParticipantRepository struct {
	db *pgxpool.Pool
}

func NewClassroomParticipantRepository(db *pgxpool.Pool) *ClassroomParticipantRepository {
	return &ClassroomParticipantRepository{db: db}
}

func (cpr *ClassroomParticipantRepository) GetParticipantAccessType(ctx context.Context, tx domain.Tx, classroomUUID, participantUUID uuid.UUID) (domain.AccessType, error) {
	pgxTx, ok := tx.(pgx.Tx)
	if !ok {
		return domain.Viewer, domain.WrapError(ctx, fmt.Errorf("Invalid transaction type"), domain.InternalError)
	}
	var accessType domain.AccessType
	err := pgxTx.QueryRow(ctx, `
		SELECT access_type
		FROM classroom_participants
		WHERE classroom_uuid = $1 AND participant_uuid = $2
		FOR UPDATE;
	`, classroomUUID, participantUUID).Scan(&accessType)
	if err != nil {
		return domain.Viewer, customerror.HandleErrorWithContext(ctx, err)
	}
	return accessType, nil
}

func (cpr *ClassroomParticipantRepository) AddParticipant(ctx context.Context, tx domain.Tx, payload *domain.AddParticipantParams) (*domain.AddedParticipant, error) {
	pgxTx, ok := tx.(pgx.Tx)
	if !ok {
		return nil, domain.WrapError(ctx, fmt.Errorf("Invalid transaction type"), domain.InternalError)
	}
	var newParticipant domain.AddedParticipant
	err := pgxTx.QueryRow(ctx, `
 		INSERT INTO classroom_participants (classroom_uuid, participant_uuid, access_type)
     	VALUES ($1, $2, $3)
      	RETURNING
       		classroom_uuid,
         	participant_uuid,
          	access_type,
            (SELECT (COUNT(*) + 1) FROM classroom_participants WHERE classroom_uuid = $1) AS participant_count;
		`, payload.ClassroomUUID, payload.ParticipantUUID, payload.AccessType).
		Scan(&newParticipant.ClassroomUUID, &newParticipant.ParticipantUUID, &newParticipant.AccessType, &newParticipant.ParticipantCount)
	if err != nil {
		return nil, customerror.HandleErrorWithContext(ctx, err)
	}
	return &newParticipant, nil
}

func (cpr *ClassroomParticipantRepository) GetIsParticipantInClassroom(ctx context.Context, participantUUID, classroomUUID uuid.UUID) (bool, error) {
	var exists bool
	err := cpr.db.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM classroom_participants
			WHERE classroom_uuid = $1 AND participant_uuid = $2
		);
	`, classroomUUID, participantUUID).Scan(&exists)
	if err != nil {
		return false, customerror.HandleErrorWithContext(ctx, err)
	}
	return exists, nil
}

func (cpr *ClassroomParticipantRepository) GetAllClassroomParticipants(ctx context.Context, classroomUUID uuid.UUID) ([]domain.GetParticipantParams, error) {
	rows, err := cpr.db.Query(ctx, `
		SELECT cp.participant_uuid, cp.access_type
		FROM classroom_participants cp
		WHERE cp.classroom_uuid = $1
		ORDER BY cp.created_at;
		`, classroomUUID)
	if err != nil {
		return nil, customerror.HandleErrorWithContext(ctx, err)
	}
	defer rows.Close()

	participants := []domain.GetParticipantParams{}
	for rows.Next() {
		var participant domain.GetParticipantParams
		err := rows.Scan(&participant.UUID, &participant.AccessType)
		if err != nil {
			return nil, customerror.HandleErrorWithContext(ctx, err)
		}
		participants = append(participants, participant)
	}

	if err := rows.Err(); err != nil {
		return nil, customerror.HandleErrorWithContext(ctx, err)
	}

	return participants, nil
}

func (cpr *ClassroomParticipantRepository) UpdateParticipant(ctx context.Context, tx domain.Tx, payload *domain.UpdateParticipantParams) (*domain.Participant, error) {
	pgxTx, ok := tx.(pgx.Tx)
	if !ok {
		return nil, domain.WrapError(ctx, fmt.Errorf("Invalid transaction type"), domain.InternalError)
	}
	var updatedParticipant domain.Participant
	err := pgxTx.QueryRow(ctx, `
		UPDATE classroom_participants
		SET access_type = COALESCE($1, access_type)
    	WHERE classroom_uuid = $2 AND participant_uuid = $3
    	RETURNING
    		participant_uuid,
    		access_type;
		`,
		payload.AccessType,
		payload.ClassroomUUID,
		payload.ParticipantUUID).
		Scan(&updatedParticipant.UUID, &updatedParticipant.AccessType)
	if err != nil {
		return nil, customerror.HandleErrorWithContext(ctx, err)
	}
	return &updatedParticipant, nil
}

func (cpr *ClassroomParticipantRepository) DeleteParticipant(ctx context.Context, tx domain.Tx, payload *domain.DeleteParticipantParams) error {
	pgxTx, ok := tx.(pgx.Tx)
	if !ok {
		return domain.WrapError(ctx, fmt.Errorf("Invalid transaction type"), domain.InternalError)
	}
	_, err := pgxTx.Exec(ctx, `
		DELETE FROM classroom_participants
		WHERE classroom_uuid = $1
		AND participant_uuid = $2;
	`, payload.ClassroomUUID, payload.ParticipantUUID)
	if err != nil {
		return customerror.HandleErrorWithContext(ctx, err)
	}
	return nil
}

func (cpr *ClassroomParticipantRepository) LeaveClassroom(ctx context.Context, tx domain.Tx, payload *domain.LeaveClassroomParams) error {
	pgxTx, ok := tx.(pgx.Tx)
	if !ok {
		return domain.WrapError(ctx, fmt.Errorf("Invalid transaction type"), domain.InternalError)
	}
	_, err := pgxTx.Exec(ctx, `
		DELETE FROM classroom_participants
		WHERE classroom_uuid = $1 AND participant_uuid = $2;
	`, payload.ClassroomUUID, payload.UserUUID)
	if err != nil {
		return customerror.HandleErrorWithContext(ctx, err)
	}
	return nil
}
