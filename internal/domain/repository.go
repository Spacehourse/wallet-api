package domain

import "context"

// UserRepository - порт для работы с пользователями.
type UserRepository interface {
	Create(ctx context.Context, user *User) error
	GetByID(ctx context.Context, id int64) (*User, error)
	GetByEmail(ctx context.Context, email string) (*User, error)
	Update(ctx context.Context, user *User) error
}

// WalletRepository - порт для работы с кошельками.
type WalletRepository interface {
	Create(ctx context.Context, wallet *Wallet) error
	GetByID(ctx context.Context, id int64) (*Wallet, error)
	GetByUserID(ctx context.Context, userID int64) ([]*Wallet, error)
	UpdateBalance(ctx context.Context, walletID int64, newBalance Money) error
	Delete(ctx context.Context, id int64) error
}

// TransactionRepository - порт для работы с транзакциями.
type TransactionRepository interface {
	Create(ctx context.Context, tx *Transaction) error
	GetByID(ctx context.Context, id int64) (*Transaction, error)
	GetByWalletID(ctx context.Context, walletID int64, limit, offset int) ([]*Transaction, error)
}

// CategoryRepository - порт для работы с категориями.
type CategoryRepository interface {
	Create(ctx context.Context, category *Category) error
	GetByID(ctx context.Context, id int64) (*Category, error)
	GetByUserID(ctx context.Context, userID int64) ([]*Category, error)
	Delete(ctx context.Context, id int64) error
}

type TransactionManager interface {
	WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}
