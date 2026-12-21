package domain

import (
	"time"
)

// Money - value object для денежных сумм.
// Храним в минимальных единицах (копейки, центы).
type Money struct {
	Amount   int64  // в копейках/центах
	Currency string // ISO 4217: "RUB", "USD", "EUR"
}

// NewMoney создаёт Money с валидацией.
func NewMoney(amount int64, currency string) (Money, error) {
	if amount < 0 {
		return Money{}, ErrInvalidMoney
	}
	if currency == "" {
		return Money{}, ErrInvalidCurrency
	}
	return Money{Amount: amount, Currency: currency}, nil
}

// Add возвращает новую сумму (a + b).
func (m Money) Add(other Money) (Money, error) {
	if m.Currency != other.Currency {
		return Money{}, ErrCurrencyMismatch
	}
	return Money{
		Amount:   m.Amount + other.Amount,
		Currency: m.Currency,
	}, nil
}

// Sub возвращает новую сумму (a - b).
func (m Money) Sub(other Money) (Money, error) {
	if m.Currency != other.Currency {
		return Money{}, ErrCurrencyMismatch
	}
	result := m.Amount - other.Amount
	if result < 0 {
		return Money{}, ErrInsufficientFunds
	}
	return Money{
		Amount:   result,
		Currency: m.Currency,
	}, nil
}

// User - пользователь системы.
type User struct {
	ID           int64
	Email        string
	PasswordHash string // bcrypt hash
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// Wallet - кошелёк пользователя.
type Wallet struct {
	ID        int64
	UserID    int64
	Name      string // "Основной", "Накопления"
	Balance   Money  // текущий баланс
	Currency  string // дублируем для удобства (должен совпадать с Balance.Currency)
	CreatedAt time.Time
	UpdatedAt time.Time
}

// TransactionType - тип транзакции.
type TransactionType string

const (
	TransactionTypeIncome   TransactionType = "income"   // доход
	TransactionTypeExpense  TransactionType = "expense"  // расход
	TransactionTypeTransfer TransactionType = "transfer" // перевод между кошельками
)

// Transaction - финансовая транзакция.
type Transaction struct {
	ID          int64
	WalletID    int64
	Type        TransactionType
	Amount      Money
	CategoryID  *int64 // nil для transfer
	Description string
	CreatedAt   time.Time
}

// Category - категория расходов/доходов.
type Category struct {
	ID        int64
	UserID    int64
	Name      string          // "Продукты", "Транспорт", "Зарплата"
	Type      TransactionType // income или expense
	CreatedAt time.Time
}
