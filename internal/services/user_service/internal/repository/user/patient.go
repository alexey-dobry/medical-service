package user

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/alexey-dobry/medical-service/internal/services/user_service/internal/domain/model"
	"github.com/alexey-dobry/medical-service/internal/services/user_service/internal/repository"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

const (
	selectPatientQuery = `SELECT id,first_name,middle_name,last_name,phone,email,sex,birth_date,COALESCE(photo_id::text,'') FROM users WHERE id = $1`
)

func (r *Repository) AddPatient(ctx context.Context, userData model.User, envelope json.RawMessage) error {
	tx, err := r.db.Pool.Begin(ctx)
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()

	if _, err := tx.Exec(ctx, insertUserQuery,
		userData.ID,
		userData.FirstName,
		userData.MiddleName,
		userData.LastName,
		userData.Phone,
		userData.Email,
		userData.Sex,
		userData.BirthDate,
		userData.PhotoID,
		"pending",
	); err != nil {
		return fmt.Errorf("userRepository - AddPatient(): insert: %w", mapError(err))
	}

	if _, err := tx.Exec(ctx, insertIntoOutboxQuery,
		uuid.NewString(),
		"user.registered",
		userData.ID,
		envelope,
	); err != nil {
		return fmt.Errorf("userRepository - AddPatient(): insert into outbox: %w", mapError(err))
	}

	if err == nil {
		tx.Commit(ctx)
	}

	return nil
}

func (r *Repository) GetPatient(ctx context.Context, ID uuid.UUID) (model.User, error) {
	row := r.db.Pool.QueryRow(ctx, selectPatientQuery, ID)

	var u model.User
	err := row.Scan(&u.ID, &u.FirstName, &u.MiddleName, &u.LastName, &u.Phone, &u.Email, &u.Sex, &u.BirthDate, &u.PhotoID)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.User{}, repository.ErrNotFound
	} else if err != nil {
		return model.User{}, fmt.Errorf("userRepository - GetPatient(): %w", err)
	}

	return u, nil
}
