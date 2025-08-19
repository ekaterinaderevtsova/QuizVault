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

type ClassroomInvitationRepository struct {
	db *pgxpool.Pool
}

func NewClassroomInvitationRepository(db *pgxpool.Pool) *ClassroomInvitationRepository {
	return &ClassroomInvitationRepository{db: db}
}

func (r *ClassroomInvitationRepository) CreateClassroomInvitation(ctx context.Context, tx domain.Tx, payload *domain.ClassroomInvitation) (*domain.CreatedClassroomInvitation, error) {
	pgxTx, ok := tx.(pgx.Tx)
	if !ok {
		return nil, domain.WrapError(ctx, fmt.Errorf("Invalid transaction type"), domain.InternalError)
	}
	var classroomInvitation domain.CreatedClassroomInvitation
	err := pgxTx.QueryRow(ctx, `
    	INSERT INTO classroom_invitations (classroom_uuid, sender_uuid, receiver_uuid, access_type)
     	VALUES ($1, $2, $3, $4)
      	RETURNING
       		invitation_uuid,
         	sender_uuid,
          	receiver_uuid,
            (SELECT classrooms.name FROM classrooms WHERE classrooms.uuid = $1) AS classroom_name;
       	`, payload.ClassroomUUID, payload.SenderUUID, payload.ReceiverUUID, payload.AccessType).
		Scan(&classroomInvitation.InvitationUUID, &classroomInvitation.SenderUUID, &classroomInvitation.ReceiverUUID, &classroomInvitation.ClassroomName)
	if err != nil {
		return nil, customerror.HandleErrorWithContext(ctx, err)
	}
	return &classroomInvitation, nil
}

func (r *ClassroomInvitationRepository) GetAllClassroomInvitees(ctx context.Context, classroomUUID uuid.UUID) ([]domain.GetInviteeParams, error) {
	rows, err := r.db.Query(ctx, `
		SELECT ci.receiver_uuid, ci.invitation_uuid, ci.access_type
		FROM classroom_invitations ci
		WHERE ci.classroom_uuid = $1
		ORDER BY ci.created_at;
		`, classroomUUID)
	if err != nil {
		return nil, customerror.HandleErrorWithContext(ctx, err)
	}
	defer rows.Close()

	invitees := []domain.GetInviteeParams{}
	for rows.Next() {
		var invitee domain.GetInviteeParams
		err := rows.Scan(&invitee.UUID, &invitee.InvitationUUID, &invitee.AccessType)
		if err != nil {
			return nil, customerror.HandleErrorWithContext(ctx, err)
		}
		invitees = append(invitees, invitee)
	}

	if err := rows.Err(); err != nil {
		return nil, customerror.HandleErrorWithContext(ctx, err)
	}

	return invitees, nil
}

func (r *ClassroomInvitationRepository) GetInvitationByUUID(ctx context.Context, tx domain.Tx, invitationUUID uuid.UUID) (*domain.ClassroomInvitation, error) {
	pgxTx, ok := tx.(pgx.Tx)
	if !ok {
		return nil, domain.WrapError(ctx, fmt.Errorf("Invalid transaction type"), domain.InternalError)
	}
	var invitation domain.ClassroomInvitation
	err := pgxTx.QueryRow(ctx, `
		SELECT classroom_uuid, sender_uuid, receiver_uuid, access_type
		FROM classroom_invitations
		WHERE invitation_uuid = $1;
       	`, invitationUUID).
		Scan(
			&invitation.ClassroomUUID,
			&invitation.SenderUUID,
			&invitation.ReceiverUUID,
			&invitation.AccessType,
		)
	if err != nil {
		return nil, customerror.HandleErrorWithContext(ctx, err)
	}
	return &invitation, nil
}

func (r *ClassroomInvitationRepository) UpdateInvitation(ctx context.Context, tx domain.Tx, chatID, messageID int64, invitationUUID uuid.UUID) error {
	pgxTx, ok := tx.(pgx.Tx)
	if !ok {
		return domain.WrapError(ctx, fmt.Errorf("Invalid transaction type"), domain.InternalError)
	}
	_, err := pgxTx.Exec(ctx, `
		UPDATE classroom_invitations
		SET telegram_message_id = $1,
			telegram_chat_id = $2
		WHERE invitation_uuid = $3;`, messageID, chatID, invitationUUID)
	if err != nil {
		return customerror.HandleErrorWithContext(ctx, err)
	}
	return nil
}

func (r *ClassroomInvitationRepository) DeleteInvitation(ctx context.Context, tx domain.Tx, invitationUUID uuid.UUID) (*domain.InvitationMessage, error) {
	pgxTx, ok := tx.(pgx.Tx)
	if !ok {
		return nil, domain.WrapError(ctx, fmt.Errorf("Invalid transaction type"), domain.InternalError)
	}
	msg := &domain.InvitationMessage{}
	err := pgxTx.QueryRow(ctx, `
        DELETE FROM classroom_invitations
        WHERE invitation_uuid = $1
        RETURNING telegram_chat_id, telegram_message_id;
    `, invitationUUID).Scan(&msg.ChatID, &msg.MessageID)
	if err != nil {
		return nil, customerror.HandleErrorWithContext(ctx, err)
	}
	return msg, nil
}
