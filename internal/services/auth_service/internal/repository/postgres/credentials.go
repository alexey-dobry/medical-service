package credentials

import (
	"context"
	"errors"
	"fmt"

	"github.com/alexey-dobry/medical-service/internal/services/auth_service/internal/domain/model"
	"github.com/alexey-dobry/medical-service/internal/services/auth_service/internal/repository"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// uniqueViolationCode — SQLSTATE Postgres для unique_violation.
const uniqueViolationCode = "23505"

const (
	deleteCredentialQuery         = `DELETE FROM credentials WHERE user_id = $1`
	selectCredentialByUserIDQuery = `SELECT user_id, email, password_hash, role FROM credentials WHERE user_id = $1`
	selectCredentialByEmailQuery  = `SELECT user_id, email, password_hash, role FROM credentials WHERE email = $1`
	insertUserCredentialsQuery    = `INSERT INTO credentials (user_id,email, password_hash, role) VALUES ($1, $2, $3, $4)`
)

func (r *CredentialsRepository) Add(ctx context.Context, credentials model.Credentials) error {
	_, err := r.db.Exec(ctx, insertUserCredentialsQuery, credentials.UserID, credentials.Email, credentials.PasswordHash, credentials.Role)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == uniqueViolationCode {
		return repository.ErrAlreadyExists
	} else if err != nil {
		return fmt.Errorf("credentialsRepository - Add() - failed to add new entry: %w", err)
	}

	return nil
}

func (r *CredentialsRepository) GetOneByMail(ctx context.Context, email string) (model.Credentials, error) {
	row := r.db.QueryRow(ctx, selectCredentialByEmailQuery, email)

	var c model.Credentials
	if err := row.Scan(&c.UserID, &c.Email, &c.PasswordHash, &c.Role); errors.Is(err, pgx.ErrNoRows) {
		return model.Credentials{}, repository.ErrNotFound
	} else if err != nil {
		return model.Credentials{}, fmt.Errorf("credentialsRepository - GetOneByMail() - failed to query: %w", err)
	}

	return c, nil
}

func (r *CredentialsRepository) GetOneByUserID(ctx context.Context, userID string) (model.Credentials, error) {
	row := r.db.QueryRow(ctx, selectCredentialByUserIDQuery, userID)

	var c model.Credentials
	if err := row.Scan(&c.UserID, &c.Email, &c.PasswordHash, &c.Role); errors.Is(err, pgx.ErrNoRows) {
		return model.Credentials{}, repository.ErrNotFound
	} else if err != nil {
		return model.Credentials{}, fmt.Errorf("credentialsRepository - GetOneByID() - failed to query: %w", err)
	}

	return c, nil
}

func (r *CredentialsRepository) Delete(ctx context.Context, userID string) error {
	_, err := r.db.Exec(ctx, deleteCredentialQuery, userID)
	if err != nil {
		return fmt.Errorf("credentialsRepository - Delete() - failed to delete entry: %w", err)
	}

	return nil
}
