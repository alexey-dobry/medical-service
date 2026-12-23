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
	selectUserQuery       = `SELECT id,first_name,middle_name,last_name,phone,email,sex,birth_date,COALESCE(photo_id::text,'') FROM users WHERE id = $1`
	selectDoctorQuery     = `SELECT specialty, work_experience, description, services FROM doctors WHERE user_id = $1`
	setStateQuery         = `UPDATE users SET state = $3 WHERE id = $1 AND state = $2`
	deleteUserQuery       = `DELETE FROM users WHERE id = $1`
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
	if err := r.db.Do(ctx, func(ctx context.Context) error {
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
	}); err != nil {
		return err
	}

	return nil
}

func (r *UserRepository) GetUser(ctx context.Context, id string) (model.User, error) {
	row := r.db.Executor(ctx).QueryRow(ctx, selectUserQuery, id)

	var u model.User
	err := row.Scan(&u.ID, &u.FirstName, &u.MiddleName, &u.LastName, &u.Phone, &u.Email, &u.Sex, &u.BirthDate, &u.PhotoID)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.User{}, repository.ErrNotFound
	} else if err != nil {
		return model.User{}, fmt.Errorf("userRepository - GetPatient(): %w", err)
	}

	return u, nil
}

func (r *UserRepository) GetDoctor(ctx context.Context, id string) (model.DoctorAdditionalData, error) {
	row := r.db.Executor(ctx).QueryRow(ctx, selectDoctorQuery, id)

	var d model.DoctorAdditionalData
	err := row.Scan(&d.Specialty, &d.WorkExperience, &d.Description, &d.Services)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.DoctorAdditionalData{}, repository.ErrNotFound
	} else if err != nil {
		return model.DoctorAdditionalData{}, fmt.Errorf("userRepository - GetDoctor(): %w", err)
	}

	return d, nil
}

func (r *UserRepository) UpdateUser(ctx context.Context, id string, data map[string]any) error {
	// Имена колонок нельзя передать параметром — подставляем только разрешённые поля.
	allowedFields := map[string]bool{
		"middle_name": true,
		"first_name":  true,
		"last_name":   true,
		"phone":       true,
		"sex":         true,
	}

	keys := make([]string, 0, len(data))
	for k := range data {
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
		args = append(args, data[key])
	}

	args = append(args, id)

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

func (r *UserRepository) DeleteUser(ctx context.Context, id string, envelope json.RawMessage) error {
	if err := r.db.Do(ctx, func(ctx context.Context) error {
		exec := r.db.Executor(ctx)

		// doctors и photo_meta уйдут каскадом (ON DELETE CASCADE).
		if _, err := exec.Exec(ctx, deleteUserQuery, id); err != nil {
			return fmt.Errorf("userRepository - DeleteUser(): %w", err)
		}

		if _, err := exec.Exec(ctx, insertIntoOutboxQuery,
			uuid.NewString(),
			"user.deleted",
			id,
			envelope,
		); err != nil {
			return fmt.Errorf("insert into outbox: %w", mapError(err))
		}

		return nil
	}); err != nil {
		return err
	}

	return nil
}

func (r *UserRepository) SetState(ctx context.Context, id string, from, to model.Status) error {
	tag, err := r.db.Executor(ctx).Exec(ctx, setStateQuery, id, from, to)
	if err != nil {
		return fmt.Errorf("set state: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return repository.ErrNotFound
	}
	return nil
}
