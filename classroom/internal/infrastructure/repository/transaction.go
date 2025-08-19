package repository

import (
	"classroom/internal/domain"
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type TransactionRepository struct {
	db *pgxpool.Pool
}

func NewTransactionRepository(pool *pgxpool.Pool) *TransactionRepository {
	return &TransactionRepository{pool}
}

func (tr *TransactionRepository) Begin(ctx context.Context) (domain.Tx, error) {
	return tr.db.Begin(ctx)
}
