package postgres

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func New(url string, cfg PostgresConfig) (*pgxpool.Pool, error) {
	poolConfig, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, fmt.Errorf("postgres - New() - failed to parse conn url: %w", err)
	}

	pool, err := pgxpool.NewWithConfig(context.Background(), poolConfig)
	if err != nil {
		return nil, fmt.Errorf("postgres - New() - failed to create pool: %w", err)
	}

	// pgxpool подключается лениво, поэтому пингуем: иначе БД, ещё стартующая, даст ошибку только на первом запросе.
	for attempt := 1; attempt <= cfg.ConnAttempts; attempt++ {
		ctx, cancel := context.WithTimeout(context.Background(), cfg.ConnTimeout)
		err = pool.Ping(ctx)
		cancel()
		if err == nil {
			break
		}

		log.Printf("Postgres is trying to connect, attempts left: %d", cfg.ConnAttempts-attempt)

		time.Sleep(cfg.ConnTimeout)
	}

	if err != nil {
		pool.Close()
		return nil, fmt.Errorf("postgres - New() - all attempts are timed out: %w", err)
	}

	return pool, nil
}
