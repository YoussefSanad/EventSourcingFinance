// Package shared contains value objects and types shared across domain aggregates.
package shared

import (
	"errors"
	"fmt"
)

// Currency represents an ISO 4217 currency code.
type Currency string

// Supported currencies.
const (
	USD Currency = "USD"
	EUR Currency = "EUR"
	GBP Currency = "GBP"
)

// Money represents a monetary value in its smallest unit (cents).
// Money is an immutable value object - all operations return new instances.
// Money cannot be negative; it represents an amount, not a balance.
type Money struct {
	amount   int64
	currency Currency
}

// Errors for Money operations.
var (
	ErrNegativeAmount     = errors.New("money amount cannot be negative")
	ErrCurrencyMismatch   = errors.New("currency mismatch")
	ErrInsufficientAmount = errors.New("insufficient amount for subtraction")
)

// NewMoney creates a Money value from cents.
// Returns an error if the amount is negative.
func NewMoney(cents int64, currency Currency) (Money, error) {
	if cents < 0 {
		return Money{}, ErrNegativeAmount
	}
	return Money{amount: cents, currency: currency}, nil
}

// MustNewMoney creates a Money value, panicking if the amount is negative.
// Use only when the amount is known to be valid (e.g., literals in tests).
func MustNewMoney(cents int64, currency Currency) Money {
	m, err := NewMoney(cents, currency)
	if err != nil {
		panic(err)
	}
	return m
}

// ZeroMoney returns a zero-value Money for the given currency.
func ZeroMoney(currency Currency) Money {
	return Money{amount: 0, currency: currency}
}

// Cents returns the amount in smallest units (cents).
func (m Money) Cents() int64 {
	return m.amount
}

// Currency returns the currency code.
func (m Money) Currency() Currency {
	return m.currency
}

// Add returns a new Money with the sum of this and other.
// Returns an error if currencies don't match.
func (m Money) Add(other Money) (Money, error) {
	if m.currency != other.currency {
		return Money{}, ErrCurrencyMismatch
	}
	return Money{amount: m.amount + other.amount, currency: m.currency}, nil
}

// Subtract returns a new Money with the difference.
// Returns an error if currencies don't match or if the result would be negative.
func (m Money) Subtract(other Money) (Money, error) {
	if m.currency != other.currency {
		return Money{}, ErrCurrencyMismatch
	}
	result := m.amount - other.amount
	if result < 0 {
		return Money{}, ErrInsufficientAmount
	}
	return Money{amount: result, currency: m.currency}, nil
}

// IsZero returns true if the amount is zero.
func (m Money) IsZero() bool {
	return m.amount == 0
}

// IsPositive returns true if the amount is greater than zero.
func (m Money) IsPositive() bool {
	return m.amount > 0
}

// Equals returns true if both amount and currency match.
func (m Money) Equals(other Money) bool {
	return m.amount == other.amount && m.currency == other.currency
}

// String returns a human-readable representation (e.g., "USD 100.00").
func (m Money) String() string {
	units := m.amount / 100
	cents := m.amount % 100
	return fmt.Sprintf("%s %d.%02d", m.currency, units, cents)
}
