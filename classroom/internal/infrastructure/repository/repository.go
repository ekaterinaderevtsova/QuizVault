package repository

import (
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	ClassroomRepository            *ClassroomRepository
	ClassroomInvitationRepository  *ClassroomInvitationRepository
	ClassroomParticipantRepository *ClassroomParticipantRepository
	ModuleRepository               *ModuleRepository
	WordRepository                 *WordRepository
	TransactionRepository          *TransactionRepository
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{
		ClassroomRepository:            NewClassroomRepository(pool),
		ClassroomInvitationRepository:  NewClassroomInvitationRepository(pool),
		ClassroomParticipantRepository: NewClassroomParticipantRepository(pool),
		ModuleRepository:               NewModuleRepositoryy(pool),
		WordRepository:                 NewWordRepository(pool),
		TransactionRepository:          NewTransactionRepository(pool),
	}
}
