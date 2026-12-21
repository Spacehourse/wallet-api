package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type transactionManager struct {
	pool *pgxpool.Pool
}

func NewTransactionManager(pool *pgxpool.Pool) *transactionManager {
	return &transactionManager{pool: pool}
}

// WithinTransaction выполняет fn в транзакции БД.
func (tm *transactionManager) WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	tx, err := tm.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}

	// Создаём новый контекст с транзакцией
	ctx = context.WithValue(ctx, txKey{}, tx)

	// Выполняем бизнес-логику
	if err := fn(ctx); err != nil {
		// Откатываем транзакцию при ошибке
		if rbErr := tx.Rollback(ctx); rbErr != nil {
			return fmt.Errorf("rollback failed: %v (original error: %w)", rbErr, err)
		}
		return err
	}

	// Коммитим транзакцию
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	return nil
}

// txKey - ключ для хранения транзакции в контексте.
type txKey struct{}

// GetTx извлекает транзакцию из контекста (используется в репозиториях).
func GetTx(ctx context.Context) pgx.Tx {
	if tx, ok := ctx.Value(txKey{}).(pgx.Tx); ok {
		return tx
	}
	return nil
}
