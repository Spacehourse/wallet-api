package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/spacehourse/wallet-api/internal/domain"
)

type transactionRepository struct {
	pool *pgxpool.Pool
}

func NewTransactionRepository(pool *pgxpool.Pool) domain.TransactionRepository {
	return &transactionRepository{pool: pool}
}

func (r *transactionRepository) getExecutor(ctx context.Context) executor {
	if tx := GetTx(ctx); tx != nil {
		return tx
	}
	return r.pool
}

func (r *transactionRepository) Create(ctx context.Context, tx *domain.Transaction) error {
	query := `
		INSERT INTO transactions (wallet_id, type, amount, currency, category_id, description, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, NOW())
		RETURNING id, created_at
	`

	exec := r.getExecutor(ctx)
	err := exec.QueryRow(ctx, query,
		tx.WalletID,
		tx.Type,
		tx.Amount.Amount,
		tx.Amount.Currency,
		tx.CategoryID,
		tx.Description,
	).Scan(&tx.ID, &tx.CreatedAt)

	if err != nil {
		return fmt.Errorf("create transaction: %w", err)
	}

	return nil
}

func (r *transactionRepository) GetByID(ctx context.Context, id int64) (*domain.Transaction, error) {
	query := `
		SELECT id, wallet_id, type, amount, currency, category_id, description, created_at
		FROM transactions
		WHERE id = $1
	`

	tx := &domain.Transaction{}
	var amount int64

	exec := r.getExecutor(ctx)
	err := exec.QueryRow(ctx, query, id).Scan(
		&tx.ID,
		&tx.WalletID,
		&tx.Type,
		&amount,
		&tx.Amount.Currency,
		&tx.CategoryID,
		&tx.Description,
		&tx.CreatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("get transaction by id: %w", err)
	}

	tx.Amount = domain.Money{
		Amount:   amount,
		Currency: tx.Amount.Currency,
	}

	return tx, nil
}

func (r *transactionRepository) GetByWalletID(ctx context.Context, walletID int64, limit, offset int) ([]*domain.Transaction, error) {
	query := `
		SELECT id, wallet_id, type, amount, currency, category_id, description, created_at
		FROM transactions
		WHERE wallet_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`

	exec := r.getExecutor(ctx)
	rows, err := exec.Query(ctx, query, walletID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("get transactions by wallet id: %w", err)
	}
	defer rows.Close()

	var transactions []*domain.Transaction
	for rows.Next() {
		tx := &domain.Transaction{}
		var amount int64

		if err := rows.Scan(
			&tx.ID,
			&tx.WalletID,
			&tx.Type,
			&amount,
			&tx.Amount.Currency,
			&tx.CategoryID,
			&tx.Description,
			&tx.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan transaction: %w", err)
		}

		tx.Amount = domain.Money{
			Amount:   amount,
			Currency: tx.Amount.Currency,
		}

		transactions = append(transactions, tx)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration: %w", err)
	}

	return transactions, nil
}
