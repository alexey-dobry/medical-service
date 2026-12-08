package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/alexey-dobry/medical-service/internal/services/user_service/internal/domain/model"
	"github.com/alexey-dobry/medical-service/internal/services/user_service/internal/repository"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

const (
	insertUserQuery       = `INSERT INTO users (id,first_name,middle_name,last_name,phone,email,sex,birth_date,photo_id, state) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`
	insertIntoOutboxQuery = `INSERT INTO outbox (id, topic, key, payload) VALUES ($1, $2, $3, $4)`
	insertDoctorQuery     = `INSERT INTO doctors (user_id,specialty,work_experience,description,services) VALUES ($1,$2,$3,$4,$5)`
	selectPatientQuery    = `SELECT id,first_name,middle_name,last_name,phone,email,sex,birth_date,COALESCE(photo_id::text,'') FROM users WHERE id = $1`
)

func (r *UserRepository) AddPatient(ctx context.Context, userData model.User, envelope json.RawMessage) error {
	err := r.db.Do(ctx, func(ctx context.Context) error {
		exec := r.db.Executor(ctx)

		if _, err := exec.Exec(ctx, insertUserQuery,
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
			return fmt.Errorf("insert: %w", mapError(err))
		}

		if _, err := exec.Exec(ctx, insertIntoOutboxQuery,
			uuid.NewString(),
			"user.registered",
			userData.ID,
			envelope,
		); err != nil {
			return fmt.Errorf("insert into outbox: %w", mapError(err))
		}

		return nil
	})
	if err != nil {
		return err
	}

	return nil
}

func (r *UserRepository) AddDoctor(ctx context.Context, userData model.User, doctorData model.DoctorAdditionalData, envelope json.RawMessage) error {
	err := r.db.Do(ctx, func(ctx context.Context) error {
		exec := r.db.Executor(ctx)

		if _, err := exec.Exec(
			ctx,
			insertUserQuery,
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
			return fmt.Errorf("insert user: %w", mapError(err))
		}

		_, err := exec.Exec(ctx,
			insertDoctorQuery,
			userData.ID,
			doctorData.Specialty,
			doctorData.WorkExperience,
			doctorData.Description,
			doctorData.Services,
		)
		if err != nil {
			return fmt.Errorf("insert doctor: %w", err)
		}

		if _, err := exec.Exec(ctx, insertIntoOutboxQuery,
			uuid.NewString(),
			"user.registered",
			userData.ID,
			envelope,
		); err != nil {
			return fmt.Errorf("insert into outbox: %w", mapError(err))
		}

		return nil
	})
	if err != nil {
		return err
	}

	return nil
}

func (r *UserRepository) GetPatient(ctx context.Context, ID uuid.UUID) (model.User, error) {
	row := r.db.Executor(ctx).QueryRow(ctx, selectPatientQuery, ID)

	var u model.User
	err := row.Scan(&u.ID, &u.FirstName, &u.MiddleName, &u.LastName, &u.Phone, &u.Email, &u.Sex, &u.BirthDate, &u.PhotoID)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.User{}, repository.ErrNotFound
	} else if err != nil {
		return model.User{}, fmt.Errorf("userRepository - GetPatient(): %w", err)
	}

	return u, nil
}

func (r *UserRepository) GetDoctor(ctx context.Context, ID uuid.UUID) (model.User, model.DoctorAdditionalData, error) {
	row := r.db.Executor(ctx).QueryRow(ctx, `
		SELECT u.id,u.first_name,u.middle_name,u.last_name,u.phone,u.email,u.sex,u.birth_date,COALESCE(u.photo_id::text,''),
		       d.specialty,d.work_experience,d.description,d.services
		FROM users u
		JOIN doctors d ON d.user_id = u.id
		WHERE u.id = $1`, ID)

	var u model.User
	var d model.DoctorAdditionalData
	err := row.Scan(
		&u.ID, &u.FirstName, &u.MiddleName, &u.LastName, &u.Phone, &u.Email, &u.Sex, &u.BirthDate, &u.PhotoID,
		&d.Specialty, &d.WorkExperience, &d.Description, &d.Services,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.User{}, model.DoctorAdditionalData{}, repository.ErrNotFound
	} else if err != nil {
		return model.User{}, model.DoctorAdditionalData{}, fmt.Errorf("userRepository - GetDoctor(): %w", err)
	}
	d.UserID = u.ID

	return u, d, nil
}

func (r *UserRepository) UpdateUser(ctx context.Context, ID uuid.UUID, updateData map[string]interface{}) error {
	if len(updateData) == 0 {
		return nil
	}

	// Имена колонок нельзя передать параметром — подставляем только разрешённые поля.
	allowedFields := map[string]bool{
		"middle_name": true,
		"first_name":  true,
		"last_name":   true,
		"phone":       true,
		"sex":         true,
	}

	keys := make([]string, 0, len(updateData))
	for k := range updateData {
		if !allowedFields[k] {
			return fmt.Errorf("%w: %q", repository.ErrInvalidField, k)
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)

	setClauses := make([]string, 0, len(keys))
	args := make([]interface{}, 0, len(keys)+1)

	for i, key := range keys {
		setClauses = append(setClauses, fmt.Sprintf("%s = $%d", key, i+1))
		args = append(args, updateData[key])
	}

	args = append(args, ID)

	query := fmt.Sprintf(
		"UPDATE users SET %s WHERE id = $%d",
		strings.Join(setClauses, ", "),
		len(args),
	)

	result, err := r.db.Executor(ctx).Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("userRepository - UpdateUser(): %w", err)
	}

	if result.RowsAffected() == 0 {
		return repository.ErrNotFound
	}

	return nil
}

func (r *UserRepository) DeleteUser(ctx context.Context, ID uuid.UUID) error {
	// doctors и photo_meta уйдут каскадом (ON DELETE CASCADE).
	if _, err := r.db.Executor(ctx).Exec(ctx, "DELETE FROM users WHERE id = $1", ID); err != nil {
		return fmt.Errorf("userRepository - DeleteUser(): %w", err)
	}

	return nil
}
