package shared

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewMoney_ValidAmounts(t *testing.T) {
	tests := []struct {
		name     string
		cents    int64
		currency Currency
		wantAmt  int64
		wantCur  Currency
	}{
		{
			name:     "positive amount in USD",
			cents:    10000,
			currency: USD,
			wantAmt:  10000,
			wantCur:  USD,
		},
		{
			name:     "zero amount is valid",
			cents:    0,
			currency: USD,
			wantAmt:  0,
			wantCur:  USD,
		},
		{
			name:     "positive amount in EUR",
			cents:    5000,
			currency: EUR,
			wantAmt:  5000,
			wantCur:  EUR,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			money, err := NewMoney(tt.cents, tt.currency)

			require.NoError(t, err)
			assert.Equal(t, tt.wantAmt, money.Cents())
			assert.Equal(t, tt.wantCur, money.Currency())
		})
	}
}

func TestNewMoney_NegativeAmount_ReturnsError(t *testing.T) {
	_, err := NewMoney(-100, USD)

	require.Error(t, err)
	assert.ErrorIs(t, err, ErrNegativeAmount)
}

func TestMoney_Add_SameCurrency(t *testing.T) {
	tests := []struct {
		name       string
		amount1    int64
		amount2    int64
		currency   Currency
		wantAmount int64
	}{
		{
			name:       "add two positive amounts",
			amount1:    10000,
			amount2:    5000,
			currency:   USD,
			wantAmount: 15000,
		},
		{
			name:       "add zero",
			amount1:    10000,
			amount2:    0,
			currency:   USD,
			wantAmount: 10000,
		},
		{
			name:       "add to zero",
			amount1:    0,
			amount2:    5000,
			currency:   USD,
			wantAmount: 5000,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m1, _ := NewMoney(tt.amount1, tt.currency)
			m2, _ := NewMoney(tt.amount2, tt.currency)

			result, err := m1.Add(m2)

			require.NoError(t, err)
			assert.Equal(t, tt.wantAmount, result.Cents())
			assert.Equal(t, tt.currency, result.Currency())
		})
	}
}

func TestMoney_Add_DifferentCurrency_ReturnsError(t *testing.T) {
	m1, _ := NewMoney(10000, USD)
	m2, _ := NewMoney(5000, EUR)

	_, err := m1.Add(m2)

	require.Error(t, err)
	assert.ErrorIs(t, err, ErrCurrencyMismatch)
}

func TestMoney_Subtract_SameCurrency_SufficientFunds(t *testing.T) {
	tests := []struct {
		name       string
		amount1    int64
		amount2    int64
		currency   Currency
		wantAmount int64
	}{
		{
			name:       "subtract smaller from larger",
			amount1:    10000,
			amount2:    3000,
			currency:   USD,
			wantAmount: 7000,
		},
		{
			name:       "subtract to exact zero",
			amount1:    10000,
			amount2:    10000,
			currency:   USD,
			wantAmount: 0,
		},
		{
			name:       "subtract zero",
			amount1:    10000,
			amount2:    0,
			currency:   USD,
			wantAmount: 10000,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m1, _ := NewMoney(tt.amount1, tt.currency)
			m2, _ := NewMoney(tt.amount2, tt.currency)

			result, err := m1.Subtract(m2)

			require.NoError(t, err)
			assert.Equal(t, tt.wantAmount, result.Cents())
			assert.Equal(t, tt.currency, result.Currency())
		})
	}
}

func TestMoney_Subtract_WouldGoNegative_ReturnsError(t *testing.T) {
	m1, _ := NewMoney(5000, USD)  // $50
	m2, _ := NewMoney(10000, USD) // $100

	_, err := m1.Subtract(m2)

	require.Error(t, err)
	assert.ErrorIs(t, err, ErrInsufficientAmount)
}

func TestMoney_Subtract_DifferentCurrency_ReturnsError(t *testing.T) {
	m1, _ := NewMoney(10000, USD)
	m2, _ := NewMoney(5000, EUR)

	_, err := m1.Subtract(m2)

	require.Error(t, err)
	assert.ErrorIs(t, err, ErrCurrencyMismatch)
}

func TestMoney_IsZero(t *testing.T) {
	tests := []struct {
		name     string
		cents    int64
		expected bool
	}{
		{"positive amount", 10000, false},
		{"zero", 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			money, _ := NewMoney(tt.cents, USD)
			assert.Equal(t, tt.expected, money.IsZero())
		})
	}
}

func TestMoney_IsPositive(t *testing.T) {
	tests := []struct {
		name     string
		cents    int64
		expected bool
	}{
		{"positive amount", 10000, true},
		{"zero", 0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			money, _ := NewMoney(tt.cents, USD)
			assert.Equal(t, tt.expected, money.IsPositive())
		})
	}
}

func TestMoney_Equals(t *testing.T) {
	tests := []struct {
		name     string
		m1Cents  int64
		m1Curr   Currency
		m2Cents  int64
		m2Curr   Currency
		expected bool
	}{
		{
			name:     "same amount and currency",
			m1Cents:  10000,
			m1Curr:   USD,
			m2Cents:  10000,
			m2Curr:   USD,
			expected: true,
		},
		{
			name:     "same amount different currency",
			m1Cents:  10000,
			m1Curr:   USD,
			m2Cents:  10000,
			m2Curr:   EUR,
			expected: false,
		},
		{
			name:     "different amount same currency",
			m1Cents:  10000,
			m1Curr:   USD,
			m2Cents:  5000,
			m2Curr:   USD,
			expected: false,
		},
		{
			name:     "both zero same currency",
			m1Cents:  0,
			m1Curr:   USD,
			m2Cents:  0,
			m2Curr:   USD,
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m1, _ := NewMoney(tt.m1Cents, tt.m1Curr)
			m2, _ := NewMoney(tt.m2Cents, tt.m2Curr)
			assert.Equal(t, tt.expected, m1.Equals(m2))
		})
	}
}

func TestMoney_String_FormatsCorrectly(t *testing.T) {
	tests := []struct {
		name     string
		cents    int64
		currency Currency
		expected string
	}{
		{"whole dollars", 10000, USD, "USD 100.00"},
		{"with cents", 10050, USD, "USD 100.50"},
		{"single digit cents", 10005, USD, "USD 100.05"},
		{"zero", 0, USD, "USD 0.00"},
		{"euros", 5050, EUR, "EUR 50.50"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			money, _ := NewMoney(tt.cents, tt.currency)
			assert.Equal(t, tt.expected, money.String())
		})
	}
}

// Test that Money is immutable - operations return new instances
func TestMoney_Immutability(t *testing.T) {
	original, _ := NewMoney(10000, USD)
	toAdd, _ := NewMoney(5000, USD)

	result, err := original.Add(toAdd)
	require.NoError(t, err)

	// Original should be unchanged
	assert.Equal(t, int64(10000), original.Cents())
	// Result should be the sum
	assert.Equal(t, int64(15000), result.Cents())
}

func TestZeroMoney(t *testing.T) {
	zero := ZeroMoney(USD)

	assert.Equal(t, int64(0), zero.Cents())
	assert.Equal(t, USD, zero.Currency())
	assert.True(t, zero.IsZero())
}

func TestMustNewMoney_ValidAmount_Succeeds(t *testing.T) {
	money := MustNewMoney(10000, USD)

	assert.Equal(t, int64(10000), money.Cents())
	assert.Equal(t, USD, money.Currency())
}

func TestMustNewMoney_NegativeAmount_Panics(t *testing.T) {
	assert.Panics(t, func() {
		MustNewMoney(-100, USD)
	})
}
