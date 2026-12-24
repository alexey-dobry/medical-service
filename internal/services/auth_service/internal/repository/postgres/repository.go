package credentials

import "github.com/jackc/pgx/v5/pgxpool"

type CredentialsRepository struct {
	db *pgxpool.Pool
}

func NewCredentialsRepository(pg *pgxpool.Pool) *CredentialsRepository {
	return &CredentialsRepository{db: pg}
}
