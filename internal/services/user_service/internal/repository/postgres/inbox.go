package postgres

import (
	"context"
	"fmt"
)

const (
	insertIntoInboxQuery = `INSERT INTO inbox (consumer, event_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`
)

func (r *InboxRepository) Claim(ctx context.Context, consumer string, eventID string) (bool, error) {
	tag, err := r.db.Executor(ctx).Exec(ctx,
		insertIntoInboxQuery,
		consumer, eventID)
	if err != nil {
		return false, fmt.Errorf("inbox claim: %w", err)
	}
	return tag.RowsAffected() == 1, nil
}
