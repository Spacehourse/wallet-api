package domain

import "errors"

// Общие ошибки.
var (
	ErrNotFound      = errors.New("entity not found")
	ErrAlreadyExists = errors.New("entity already exists")
	ErrInvalidInput  = errors.New("invalid input")
)

// Ошибки денег.
var (
	ErrInvalidMoney      = errors.New("invalid money: amount must be >= 0")
	ErrInvalidCurrency   = errors.New("invalid currency: cannot be empty")
	ErrCurrencyMismatch  = errors.New("currency mismatch: cannot operate on different currencies")
	ErrInsufficientFunds = errors.New("insufficient funds")
)

// Ошибки аутентификации.
var (
	ErrEmailAlreadyExists = errors.New("email already exists")
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrUnauthorized       = errors.New("unauthorized")
	ErrTokenExpired       = errors.New("token expired")
)

// Ошибки бизнес-логики.
var (
	ErrWalletNotFound    = errors.New("wallet not found")
	ErrTransactionFailed = errors.New("transaction failed")
)
