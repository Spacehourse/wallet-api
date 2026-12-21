package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/spacehourse/wallet-api/internal/domain"
)

type executor interface {
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, arguments ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, arguments ...any) pgx.Row
}

type walletRepository struct {
	pool *pgxpool.Pool
}

func NewWalletRepository(pool *pgxpool.Pool) domain.WalletRepository {
	return &walletRepository{pool: pool}
}

func (r *walletRepository) getExecutor(ctx context.Context) executor {
	if tx := GetTx(ctx); tx != nil {
		return tx
	}
	return r.pool
}

func (r *walletRepository) Create(ctx context.Context, wallet *domain.Wallet) error {
	query := `
		INSERT INTO wallets (user_id, name, balance_amount, currency, created_at, updated_at)
		VALUES ($1, $2, $3, $4, NOW(), NOW())
		RETURNING id, created_at, updated_at
	`

	exec := r.getExecutor(ctx)
	err := exec.QueryRow(ctx, query,
		wallet.UserID,
		wallet.Name,
		wallet.Balance.Amount,
		wallet.Balance.Currency,
	).Scan(&wallet.ID, &wallet.CreatedAt, &wallet.UpdatedAt)

	if err != nil {
		return fmt.Errorf("create wallet: %w", err)
	}

	return nil
}

func (r *walletRepository) GetByID(ctx context.Context, id int64) (*domain.Wallet, error) {
	query := `
		SELECT id, user_id, name, balance_amount, currency, created_at, updated_at
		FROM wallets
		WHERE id = $1
	`

	wallet := &domain.Wallet{}
	var balanceAmount int64

	exec := r.getExecutor(ctx)
	err := exec.QueryRow(ctx, query, id).Scan(
		&wallet.ID,
		&wallet.UserID,
		&wallet.Name,
		&balanceAmount,
		&wallet.Currency,
		&wallet.CreatedAt,
		&wallet.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrWalletNotFound
		}
		return nil, fmt.Errorf("get wallet by id: %w", err)
	}

	wallet.Balance = domain.Money{
		Amount:   balanceAmount,
		Currency: wallet.Currency,
	}

	return wallet, nil
}

func (r *walletRepository) GetByUserID(ctx context.Context, userID int64) ([]*domain.Wallet, error) {
	query := `
		SELECT id, user_id, name, balance_amount, currency, created_at, updated_at
		FROM wallets
		WHERE user_id = $1
		ORDER BY created_at DESC
	`

	exec := r.getExecutor(ctx)
	rows, err := exec.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("get wallets by user id: %w", err)
	}
	defer rows.Close()

	var wallets []*domain.Wallet
	for rows.Next() {
		wallet := &domain.Wallet{}
		var balanceAmount int64

		if err := rows.Scan(
			&wallet.ID,
			&wallet.UserID,
			&wallet.Name,
			&balanceAmount,
			&wallet.Currency,
			&wallet.CreatedAt,
			&wallet.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan wallet: %w", err)
		}

		wallet.Balance = domain.Money{
			Amount:   balanceAmount,
			Currency: wallet.Currency,
		}

		wallets = append(wallets, wallet)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration: %w", err)
	}

	return wallets, nil
}

func (r *walletRepository) UpdateBalance(ctx context.Context, walletID int64, newBalance domain.Money) error {
	query := `
		UPDATE wallets
		SET balance_amount = $1, updated_at = NOW()
		WHERE id = $2
	`

	exec := r.getExecutor(ctx)
	_, err := exec.Exec(ctx, query, newBalance.Amount, walletID)
	if err != nil {
		return fmt.Errorf("update wallet balance: %w", err)
	}

	return nil
}

func (r *walletRepository) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM wallets WHERE id = $1`

	exec := r.getExecutor(ctx)
	_, err := exec.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete wallet: %w", err)
	}

	return nil
}
