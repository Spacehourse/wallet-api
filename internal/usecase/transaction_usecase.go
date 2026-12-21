package usecase

import (
	"context"
	"fmt"

	"github.com/go-playground/validator/v10"
	"github.com/spacehourse/wallet-api/internal/domain"
)

type TransactionUseCase struct {
	txRepo     domain.TransactionRepository
	walletRepo domain.WalletRepository
	txManager  domain.TransactionManager
	validate   *validator.Validate
}

func NewTransactionUseCase(
	txRepo domain.TransactionRepository,
	walletRepo domain.WalletRepository,
	txManager domain.TransactionManager,
) *TransactionUseCase {
	return &TransactionUseCase{
		txRepo:     txRepo,
		walletRepo: walletRepo,
		txManager:  txManager,
		validate:   validator.New(),
	}
}

// CreateTransaction создаёт транзакцию (доход/расход).
func (uc *TransactionUseCase) CreateTransaction(ctx context.Context, input CreateTransactionInput) (*domain.Transaction, error) {
	// Валидация
	if err := uc.validate.Struct(input); err != nil {
		return nil, fmt.Errorf("%w: %v", domain.ErrInvalidInput, err)
	}

	// Проверяем, что кошелёк принадлежит пользователю
	wallet, err := uc.walletRepo.GetByID(ctx, input.WalletID)
	if err != nil {
		return nil, err
	}
	if wallet.UserID != input.UserID {
		return nil, domain.ErrUnauthorized
	}

	// Создаём Money
	amount, err := domain.NewMoney(input.Amount, input.Currency)
	if err != nil {
		return nil, err
	}

	// Проверяем, что валюта совпадает с кошельком
	if amount.Currency != wallet.Balance.Currency {
		return nil, domain.ErrCurrencyMismatch
	}

	// Определяем тип транзакции
	txType := domain.TransactionType(input.Type)

	// Вычисляем новый баланс
	var newBalance domain.Money
	if txType == domain.TransactionTypeIncome {
		newBalance, err = wallet.Balance.Add(amount)
	} else { // expense
		newBalance, err = wallet.Balance.Sub(amount)
	}
	if err != nil {
		return nil, err
	}

	// Создаём транзакцию и обновляем баланс в одной транзакции БД
	var transaction *domain.Transaction
	err = uc.txManager.WithinTransaction(ctx, func(ctx context.Context) error {
		// Создаём транзакцию
		transaction = &domain.Transaction{
			WalletID:    input.WalletID,
			Type:        txType,
			Amount:      amount,
			CategoryID:  input.CategoryID,
			Description: input.Description,
		}

		if err := uc.txRepo.Create(ctx, transaction); err != nil {
			return err
		}

		// Обновляем баланс кошелька
		if err := uc.walletRepo.UpdateBalance(ctx, input.WalletID, newBalance); err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return transaction, nil
}

// Transfer выполняет перевод между кошельками.
func (uc *TransactionUseCase) Transfer(ctx context.Context, input TransferInput) error {
	// Валидация
	if err := uc.validate.Struct(input); err != nil {
		return fmt.Errorf("%w: %v", domain.ErrInvalidInput, err)
	}

	// Нельзя переводить самому себе
	if input.FromWalletID == input.ToWalletID {
		return domain.ErrInvalidInput
	}

	// Выполняем всё в одной транзакции БД
	return uc.txManager.WithinTransaction(ctx, func(ctx context.Context) error {
		// Получаем кошельки
		fromWallet, err := uc.walletRepo.GetByID(ctx, input.FromWalletID)
		if err != nil {
			return err
		}

		toWallet, err := uc.walletRepo.GetByID(ctx, input.ToWalletID)
		if err != nil {
			return err
		}

		// Проверяем, что оба кошелька принадлежат пользователю
		if fromWallet.UserID != input.UserID || toWallet.UserID != input.UserID {
			return domain.ErrUnauthorized
		}

		// Проверяем валюту
		amount, err := domain.NewMoney(input.Amount, input.Currency)
		if err != nil {
			return err
		}

		if amount.Currency != fromWallet.Balance.Currency || amount.Currency != toWallet.Balance.Currency {
			return domain.ErrCurrencyMismatch
		}

		// Вычисляем новые балансы
		newFromBalance, err := fromWallet.Balance.Sub(amount)
		if err != nil {
			return err // недостаточно средств
		}

		newToBalance, err := toWallet.Balance.Add(amount)
		if err != nil {
			return err
		}

		// Создаём транзакции
		fromTx := &domain.Transaction{
			WalletID:    input.FromWalletID,
			Type:        domain.TransactionTypeTransfer,
			Amount:      amount,
			Description: fmt.Sprintf("Transfer to wallet %d: %s", input.ToWalletID, input.Description),
		}

		toTx := &domain.Transaction{
			WalletID:    input.ToWalletID,
			Type:        domain.TransactionTypeTransfer,
			Amount:      amount,
			Description: fmt.Sprintf("Transfer from wallet %d: %s", input.FromWalletID, input.Description),
		}

		if err := uc.txRepo.Create(ctx, fromTx); err != nil {
			return err
		}

		if err := uc.txRepo.Create(ctx, toTx); err != nil {
			return err
		}

		// Обновляем балансы
		if err := uc.walletRepo.UpdateBalance(ctx, input.FromWalletID, newFromBalance); err != nil {
			return err
		}

		if err := uc.walletRepo.UpdateBalance(ctx, input.ToWalletID, newToBalance); err != nil {
			return err
		}

		return nil
	})
}

// GetTransactionsByWalletID возвращает транзакции кошелька.
func (uc *TransactionUseCase) GetTransactionsByWalletID(ctx context.Context, walletID int64, limit, offset int) ([]*domain.Transaction, error) {
	return uc.txRepo.GetByWalletID(ctx, walletID, limit, offset)
}
