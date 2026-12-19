package postgres

import (
	"context"
	"fmt"
)

const (
	insertIntoInboxQuery = `INSERT INTO inbox (consumer, event_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`
)

func (r *InboxRepository) Claim(ctx context.Context, consumer string, eventID string) error {
	_, err := r.db.Executor(ctx).Exec(ctx,
		insertIntoInboxQuery,
		consumer, eventID)
	if err != nil {
		return fmt.Errorf("inbox claim: %w", err)
	}
	return nil
}
