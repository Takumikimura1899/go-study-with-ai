// Package valueobject は値オブジェクトを定義します。
// 値オブジェクトは不変であり、値によって比較されます。
package valueobject

import (
	"errors"
	"fmt"
)

// Moneyエラー定義
var (
	ErrNegativeAmount     = errors.New("amount cannot be negative")
	ErrCurrencyMismatch   = errors.New("currency mismatch")
	ErrInvalidCurrency    = errors.New("invalid currency")
)

// Currency は通貨を表します。
type Currency string

const (
	JPY Currency = "JPY"
	USD Currency = "USD"
)

// IsValid は通貨が有効かどうかを返します。
func (c Currency) IsValid() bool {
	switch c {
	case JPY, USD:
		return true
	default:
		return false
	}
}

// Money は金額を表す値オブジェクトです。
// 不変であり、演算は新しいインスタンスを返します。
type Money struct {
	amount   int64    // 最小単位での金額（円、セント）
	currency Currency
}

// NewMoney は新しいMoneyを作成します。
func NewMoney(amount int64, currency Currency) (Money, error) {
	if amount < 0 {
		return Money{}, ErrNegativeAmount
	}
	if !currency.IsValid() {
		return Money{}, ErrInvalidCurrency
	}
	return Money{amount: amount, currency: currency}, nil
}

// MustNewMoney はパニックする可能性のあるMoney作成（テスト用）
func MustNewMoney(amount int64, currency Currency) Money {
	m, err := NewMoney(amount, currency)
	if err != nil {
		panic(err)
	}
	return m
}

// Zero は0円を返します。
func Zero(currency Currency) Money {
	return Money{amount: 0, currency: currency}
}

// Amount は金額を返します。
func (m Money) Amount() int64 {
	return m.amount
}

// Currency は通貨を返します。
func (m Money) Currency() Currency {
	return m.currency
}

// Add は金額を加算した新しいMoneyを返します。
func (m Money) Add(other Money) (Money, error) {
	if m.currency != other.currency {
		return Money{}, ErrCurrencyMismatch
	}
	return Money{amount: m.amount + other.amount, currency: m.currency}, nil
}

// Subtract は金額を減算した新しいMoneyを返します。
func (m Money) Subtract(other Money) (Money, error) {
	if m.currency != other.currency {
		return Money{}, ErrCurrencyMismatch
	}
	newAmount := m.amount - other.amount
	if newAmount < 0 {
		return Money{}, ErrNegativeAmount
	}
	return Money{amount: newAmount, currency: m.currency}, nil
}

// Multiply は金額を乗算した新しいMoneyを返します。
func (m Money) Multiply(multiplier int) (Money, error) {
	if multiplier < 0 {
		return Money{}, ErrNegativeAmount
	}
	return Money{amount: m.amount * int64(multiplier), currency: m.currency}, nil
}

// Equals は2つのMoneyが等しいかどうかを返します。
func (m Money) Equals(other Money) bool {
	return m.amount == other.amount && m.currency == other.currency
}

// IsZero は金額が0かどうかを返します。
func (m Money) IsZero() bool {
	return m.amount == 0
}

// GreaterThan は他のMoneyより大きいかどうかを返します。
func (m Money) GreaterThan(other Money) bool {
	return m.currency == other.currency && m.amount > other.amount
}

// String は文字列表現を返します。
func (m Money) String() string {
	switch m.currency {
	case JPY:
		return fmt.Sprintf("¥%d", m.amount)
	case USD:
		return fmt.Sprintf("$%.2f", float64(m.amount)/100)
	default:
		return fmt.Sprintf("%d %s", m.amount, m.currency)
	}
}
