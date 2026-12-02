package outbox

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/alexey-dobry/medical-service/internal/pkg/events"
	"github.com/jackc/pgx/v5"
)

func Add(ctx context.Context, tx pgx.Tx, envelope events.Envelope) error {
	payload, err := json.Marshal(envelope)
	if err != nil {
		return fmt.Errorf("outbox - Add(): marshal: %w", err)
	}

	_, err = tx.Exec(
		ctx,
		`INSERT INTO outbox (id, topic, key, payload) VALUES ($1, $2, $3, $4)`,
		envelope.ID, envelope.Type, envelope.AggregateID, payload,
	)
	if err != nil {
		return fmt.Errorf("outbox - Add(): exec: %w", err)
	}

	return nil
}
