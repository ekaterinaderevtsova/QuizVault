package repository

import (
	"context"
	"user/internal/domain"
	customerror "user/internal/infrastructure/repository/custom_error"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository struct {
	db *pgxpool.Pool
}

func NewUserRepository(db *pgxpool.Pool) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) CreateUser(ctx context.Context, telegramID int64, name string) (*domain.User, error) {
	var user domain.User
	err := r.db.QueryRow(ctx,
		`INSERT INTO users (telegram_id, name)
		VALUES ($1, $2)
		RETURNING uuid, telegram_id, name;`, telegramID, name).Scan(&user.UUID, &user.TelegramID, &user.Name)
	if err != nil {
		return nil, customerror.HandleErrorWithContext(ctx, err)
	}
	return &user, nil
}

func (r *UserRepository) GetUserByTelegramID(ctx context.Context, telegramID int64) (*domain.User, error) {
	var userInfo domain.User
	err := r.db.QueryRow(ctx, `
		SELECT
			uuid,
			telegram_id,
			name
		FROM users
		WHERE telegram_id = $1;`, telegramID).Scan(&userInfo.UUID, &userInfo.TelegramID, &userInfo.Name)
	if err != nil {
		return nil, customerror.HandleErrorWithContext(ctx, err)
	}
	return &userInfo, nil
}

func (r *UserRepository) GetUserByUUID(ctx context.Context, uuid uuid.UUID) (*domain.User, error) {
	var userInfo domain.User
	err := r.db.QueryRow(ctx, `
		SELECT
			uuid,
			telegram_id,
			name
		FROM users
		WHERE uuid = $1;`, uuid).Scan(&userInfo.UUID, &userInfo.TelegramID, &userInfo.Name)
	if err != nil {
		return nil, customerror.HandleErrorWithContext(ctx, err)
	}
	return &userInfo, nil
}

func (r *UserRepository) GetUserByName(ctx context.Context, name string) (*domain.User, error) {
	var userInfo domain.User
	err := r.db.QueryRow(ctx, `
		SELECT
			uuid,
			telegram_id,
			name
		FROM users
		WHERE name = $1;`, name).Scan(&userInfo.UUID, &userInfo.TelegramID, &userInfo.Name)
	if err != nil {
		return nil, customerror.HandleErrorWithContext(ctx, err)
	}
	return &userInfo, nil
}

func (r *UserRepository) UpdateUserName(ctx context.Context, userUUID uuid.UUID, newName string) (*domain.User, error) {
	var updatedUserInfo domain.User
	err := r.db.QueryRow(ctx, `
		UPDATE users
		SET name = $1
		WHERE uuid = $2
		RETURNING
			uuid,
			telegram_id,
			name;
		`, newName, userUUID).
		Scan(&updatedUserInfo.UUID, &updatedUserInfo.TelegramID, &updatedUserInfo.Name)
	if err != nil {
		return nil, customerror.HandleErrorWithContext(ctx, err)
	}
	return &updatedUserInfo, nil
}
