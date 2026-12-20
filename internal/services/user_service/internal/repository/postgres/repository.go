package postgres

import (
	"github.com/alexey-dobry/medical-service/internal/pkg/logger"
)

// uniqueViolationCode is the Postgres SQLSTATE for unique_violation.
const uniqueViolationCode = "23505"

type UserRepository struct {
	db     TxManager
	logger logger.Logger
}

func NewUserRepository(db TxManager, logger logger.Logger) *UserRepository {
	return &UserRepository{
		db:     db,
		logger: logger,
	}
}

type MetaRepository struct {
	db     TxManager
	logger logger.Logger
}

func NewMetaRepository(db TxManager, logger logger.Logger) *MetaRepository {
	return &MetaRepository{
		db:     db,
		logger: logger,
	}
}

type InboxRepository struct {
	db     TxManager
	logger logger.Logger
}

func NewInboxRepository(db TxManager, logger logger.Logger) *InboxRepository {
	return &InboxRepository{
		db:     db,
		logger: logger,
	}
}
