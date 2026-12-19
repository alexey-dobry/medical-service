package postgres

import (
	"context"
	"errors"

	"github.com/alexey-dobry/medical-service/internal/services/user_service/internal/repository"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Executor — общий интерфейс для *pgxpool.Pool и pgx.Tx
type Executor interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// Проверка на этапе компиляции, что оба типа подходят под интерфейс
var (
	_ Executor = (*pgxpool.Pool)(nil)
	_ Executor = (pgx.Tx)(nil)
)

type txKey struct{}

func txFromCtx(ctx context.Context) (pgx.Tx, bool) {
	tx, ok := ctx.Value(txKey{}).(pgx.Tx)
	return tx, ok
}

type TxManager interface {
	Executor(ctx context.Context) Executor
	Do(ctx context.Context, fn func(ctx context.Context) error) error
}

// TxManager управляет транзакциями
type txManager struct {
	pool *pgxpool.Pool
}

func NewTxManager(pool *pgxpool.Pool) *txManager {
	return &txManager{pool: pool}
}

// Executor возвращает транзакцию из контекста, а если её нет, то пул
func (m *txManager) Executor(ctx context.Context) Executor {
	if tx, ok := txFromCtx(ctx); ok {
		return tx
	}
	return m.pool
}

// Do выполняет fn в транзакции
func (m *txManager) Do(ctx context.Context, fn func(ctx context.Context) error) error {
	// Уже внутри транзакции: просто переиспользуем её
	if _, ok := txFromCtx(ctx); ok {
		return fn(ctx)
	}

	tx, err := m.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := fn(context.WithValue(ctx, txKey{}, tx)); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func mapError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == uniqueViolationCode {
		return repository.ErrAlreadyExists
	}
	return err
}
