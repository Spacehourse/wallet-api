package usecase

import (
	"context"
	"fmt"

	"github.com/go-playground/validator/v10"
	"github.com/spacehourse/wallet-api/internal/domain"
)

type WalletUseCase struct {
	walletRepo domain.WalletRepository
	userRepo   domain.UserRepository
	validate   *validator.Validate
}

func NewWalletUseCase(walletRepo domain.WalletRepository, userRepo domain.UserRepository) *WalletUseCase {
	return &WalletUseCase{
		walletRepo: walletRepo,
		userRepo:   userRepo,
		validate:   validator.New(),
	}
}

// CreateWallet создаёт новый кошелёк для пользователя.
func (uc *WalletUseCase) CreateWallet(ctx context.Context, input CreateWalletInput) (*domain.Wallet, error) {
	// Валидация
	if err := uc.validate.Struct(input); err != nil {
		return nil, fmt.Errorf("%w: %v", domain.ErrInvalidInput, err)
	}

	// Проверяем, что пользователь существует
	_, err := uc.userRepo.GetByID(ctx, input.UserID)
	if err != nil {
		return nil, err
	}

	// Создаём Money с нулевым балансом
	balance, err := domain.NewMoney(0, input.Currency)
	if err != nil {
		return nil, err
	}

	wallet := &domain.Wallet{
		UserID:   input.UserID,
		Name:     input.Name,
		Balance:  balance,
		Currency: input.Currency,
	}

	if err := uc.walletRepo.Create(ctx, wallet); err != nil {
		return nil, err
	}

	return wallet, nil
}

// GetWalletsByUserID возвращает все кошельки пользователя.
func (uc *WalletUseCase) GetWalletsByUserID(ctx context.Context, userID int64) ([]*domain.Wallet, error) {
	return uc.walletRepo.GetByUserID(ctx, userID)
}

// GetWalletByID возвращает кошелёк по ID.
func (uc *WalletUseCase) GetWalletByID(ctx context.Context, id int64) (*domain.Wallet, error) {
	return uc.walletRepo.GetByID(ctx, id)
}
