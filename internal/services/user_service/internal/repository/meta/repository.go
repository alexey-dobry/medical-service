package meta

import (
	"github.com/alexey-dobry/medical-service/internal/pkg/logger"
	"github.com/alexey-dobry/medical-service/internal/pkg/postgres"
)

type Repository struct {
	db     *postgres.Postgres
	logger logger.Logger
}

func New(db *postgres.Postgres, logger logger.Logger) *Repository {
	return &Repository{
		db:     db,
		logger: logger,
	}
}
