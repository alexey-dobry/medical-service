package inbox

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Claim отмечает, что consumer обрабатывает событие eventID.
// Вызывается первым шагом в транзакции обработчика:
//
//	true  — событие новое, выполняем бизнес-логику и коммитим;
//	false — его уже обработали раньше (повторная доставка), просто коммитим.
func Claim(ctx context.Context, tx pgx.Tx, consumer string, eventID uuid.UUID) (bool, error) {
	tag, err := tx.Exec(ctx,
		`INSERT INTO inbox (consumer, event_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
		consumer, eventID,
	)
	if err != nil {
		return false, fmt.Errorf("inbox - Claim(): %w", err)
	}
	return tag.RowsAffected() == 1, nil
}
