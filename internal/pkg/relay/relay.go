package relay

import (
	"context"
	"fmt"
	"time"

	"github.com/alexey-dobry/medical-service/internal/pkg/kafka"
	"github.com/alexey-dobry/medical-service/internal/pkg/logger"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type Config struct {
	Interval  time.Duration `yaml:"interval" env-default:"500ms"`                  // задержка между проверками таблицы
	BatchSize int           `yaml:"batch_size" env-default:"100" validate:"gte=1"` // размер батча сообшений
	Retention time.Duration `yaml:"retention" env-default:"168h"`                  // время сохранения сообщений
}

// Sender - сущность которая отвечает за отправку сообщений в кафку
type Sender interface {
	Send(ctx context.Context, msgs ...kafka.Message) error
}

// TxBeginner - сущность отвечающая за доступ к outbox таблице, например pgxpool.Pool
type TxBeginner interface {
	Begin(ctx context.Context) (pgx.Tx, error)
}

// Relay - сущность, которая берет данные из outbox таблицы и отправляет их в кафку
type Relay struct {
	db     TxBeginner
	sender Sender
	cfg    Config
	logger logger.Logger

	cancel context.CancelFunc
	done   chan struct{}
}

func NewRelay(db TxBeginner, sender Sender, cfg Config, log logger.Logger) *Relay {
	return &Relay{db: db, sender: sender, cfg: cfg, logger: log}
}

func (r *Relay) Run(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	r.cancel, r.done = cancel, done

	go func() {
		defer close(done)
		_ = r.loop(ctx)
	}()
	return nil
}

func (r *Relay) Stop(ctx context.Context) error {
	cancel, done := r.cancel, r.done

	if cancel == nil {
		return nil
	}
	cancel()

	select {
	case <-done:
		r.cancel, r.done = nil, nil // после остановки можно запустить снова
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Основной цикл реле: получение данных из outbox и отправка в кафку
func (r *Relay) loop(ctx context.Context) error {
	poll := time.NewTicker(r.cfg.Interval)
	defer poll.Stop()
	cleanup := time.NewTicker(time.Hour)
	defer cleanup.Stop()

	for {
		n, err := r.PublishBatch(ctx)
		if err != nil {
			r.logger.Errorf("Publish batch: %w", err)
		}

		// Если отправили полный батч, то есть вероятность что еще есть сообщения, так что пытаемся отправить новую партию сразу без ожидания
		if err == nil && n == r.cfg.BatchSize {
			continue
		}

		select {
		case <-ctx.Done():
			return nil
		case <-poll.C:
		case <-cleanup.C:
			if err := r.Cleanup(ctx); err != nil && ctx.Err() == nil {
				r.logger.Errorf("cleanup: %s", err)
			}
		}
	}
}

func (r *Relay) PublishBatch(ctx context.Context) (int, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("begin: %w", err)
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }() // Если ошибка, то rollback

	// Вычитываем данные из БД
	rows, err := tx.Query(ctx, `
		SELECT id, topic, key, payload
		FROM outbox
		WHERE published_at IS NULL
		ORDER BY created_at, id
		LIMIT $1
		FOR UPDATE SKIP LOCKED`, r.cfg.BatchSize)
	if err != nil {
		return 0, fmt.Errorf("select: %w", err)
	}

	var (
		ids  []uuid.UUID
		msgs []kafka.Message
	)
	// Вычитываем строки из ответа и маршалим их на соответствующие структуры
	for rows.Next() {
		var (
			id  uuid.UUID
			msg kafka.Message
		)
		if err := rows.Scan(&id, &msg.Topic, &msg.Key, &msg.Payload); err != nil {
			rows.Close()
			return 0, fmt.Errorf("scan: %w", err)
		}
		ids = append(ids, id)
		msgs = append(msgs, msg)
	}
	if err := rows.Err(); err != nil {
		return 0, fmt.Errorf("rows: %w", err)
	}
	if len(msgs) == 0 {
		return 0, nil
	}

	// Отправляем батчи в кафку
	if err := r.sender.Send(ctx, msgs...); err != nil {
		// Увеличиваем счетчик попыток и записывает сообщение об ошибке
		_, err := tx.Exec(ctx, `
			UPDATE outbox SET attempts = attempts + 1, last_error = $2 WHERE id = ANY($1)
		`, ids, err.Error())
		if err == nil {
			err = tx.Commit(ctx)
		}
		if err != nil {
			r.logger.Errorf("save send error: %w", err)
		}
		return 0, fmt.Errorf("send: %w", err)
	}

	// Устанавливаем отметку что сообщения обработаны
	if _, err := tx.Exec(ctx, `UPDATE outbox SET published_at = now() WHERE id = ANY($1)`, ids); err != nil {
		return 0, fmt.Errorf("mark published: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("commit: %w", err)
	}

	return len(msgs), nil
}

// Очистка таблицы от записей старше retention
func (r *Relay) Cleanup(ctx context.Context) error {
	if r.cfg.Retention <= 0 {
		return nil
	}
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()

	tag, err := tx.Exec(ctx, `
		DELETE FROM outbox WHERE published_at < $1
	`, time.Now().Add(-r.cfg.Retention))
	if err != nil {
		return fmt.Errorf("delete from outbox: %w", err)
	}

	if n := tag.RowsAffected(); n > 0 {
		r.logger.Infof("removed %d published events", n)
	}
	return tx.Commit(ctx)
}
