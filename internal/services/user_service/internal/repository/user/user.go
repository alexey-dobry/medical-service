package user

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/alexey-dobry/medical-service/internal/services/user_service/internal/repository"
	"github.com/google/uuid"
)

const (
	insertUserQuery       = `INSERT INTO users (id,first_name,middle_name,last_name,phone,email,sex,birth_date,photo_id, state) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`
	insertIntoOutboxQuery = `INSERT INTO outbox (id, topic, key, payload) VALUES ($1, $2, $3, $4)`
)

func (r *Repository) UpdateUser(ctx context.Context, ID uuid.UUID, updateData map[string]interface{}) error {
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

	result, err := r.db.Pool.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("userRepository - UpdateUser(): %w", err)
	}

	if result.RowsAffected() == 0 {
		return repository.ErrNotFound
	}

	return nil
}

func (r *Repository) DeleteUser(ctx context.Context, ID uuid.UUID) error {
	// doctors и photo_meta уйдут каскадом (ON DELETE CASCADE).
	if _, err := r.db.Pool.Exec(ctx, "DELETE FROM users WHERE id = $1", ID); err != nil {
		return fmt.Errorf("userRepository - DeleteUser(): %w", err)
	}

	return nil
}
