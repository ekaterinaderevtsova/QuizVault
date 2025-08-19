package repository

import (
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	UserRepository *UserRepository
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{
		UserRepository: NewUserRepository(pool),
	}
}
