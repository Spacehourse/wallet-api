package usecase

import "time"

// RegisterInput - входные данные для регистрации.
type RegisterInput struct {
	Email    string `validate:"required,email"`
	Password string `validate:"required,min=8"`
}

// LoginInput - входные данные для логина.
type LoginInput struct {
	Email    string `validate:"required,email"`
	Password string `validate:"required"`
}

// TokenOutput - выходные данные для логина/регистрации.
type TokenOutput struct {
	AccessToken  string
	RefreshToken string
	ExpiresIn    time.Duration
}

// CreateWalletInput - входные данные для создания кошелька.
type CreateWalletInput struct {
	UserID   int64  `validate:"required"`
	Name     string `validate:"required,min=2,max=255"`
	Currency string `validate:"required,len=3"` // ISO 4217
}

// CreateTransactionInput - входные данные для создания транзакции.
type CreateTransactionInput struct {
	WalletID    int64  `validate:"required"`
	UserID      int64  `validate:"required"`
	Type        string `validate:"required,oneof=income expense"`
	Amount      int64  `validate:"required,gt=0"`
	Currency    string `validate:"required,len=3"`
	CategoryID  *int64
	Description string
}

// TransferInput - входные данные для перевода между кошельками.
type TransferInput struct {
	FromWalletID int64  `validate:"required"`
	ToWalletID   int64  `validate:"required"`
	UserID       int64  `validate:"required"`
	Amount       int64  `validate:"required,gt=0"`
	Currency     string `validate:"required,len=3"`
	Description  string
}

// CreateCategoryInput - входные данные для создания категории.
type CreateCategoryInput struct {
	UserID int64  `validate:"required"`
	Name   string `validate:"required,min=2,max=255"`
	Type   string `validate:"required,oneof=income expense"`
}
