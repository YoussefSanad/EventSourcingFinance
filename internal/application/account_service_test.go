package application

import (
	"context"
	"testing"

	"github.com/YoussefSanad/eventsourcingfinance/internal/domain/account"
	"github.com/YoussefSanad/eventsourcingfinance/internal/domain/shared"
	"github.com/YoussefSanad/eventsourcingfinance/internal/eventstore"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAccountService_CreateAccount(t *testing.T) {
	store := eventstore.NewInMemoryEventStore()
	service := NewAccountService(store)
	ctx := context.Background()

	cmd := account.CreateAccount{
		AccountID:      "acc-123",
		OwnerName:      "John Doe",
		InitialDeposit: shared.MustNewMoney(10000, shared.USD),
	}

	err := service.CreateAccount(ctx, cmd)

	require.NoError(t, err)

	// Verify account can be loaded
	acct, err := service.GetAccount(ctx, "acc-123")
	require.NoError(t, err)
	assert.Equal(t, "acc-123", acct.ID())
	assert.Equal(t, "John Doe", acct.Owner())
	assert.True(t, acct.Balance().Equals(shared.MustNewMoney(10000, shared.USD)))
}

func TestAccountService_CreateAccount_InvalidCommand_ReturnsError(t *testing.T) {
	store := eventstore.NewInMemoryEventStore()
	service := NewAccountService(store)
	ctx := context.Background()

	cmd := account.CreateAccount{
		AccountID:      "", // Invalid
		OwnerName:      "John Doe",
		InitialDeposit: shared.ZeroMoney(shared.USD),
	}

	err := service.CreateAccount(ctx, cmd)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to create account")
}

func TestAccountService_Deposit(t *testing.T) {
	store := eventstore.NewInMemoryEventStore()
	service := NewAccountService(store)
	ctx := context.Background()

	// Create account first
	createCmd := account.CreateAccount{
		AccountID:      "acc-123",
		OwnerName:      "John Doe",
		InitialDeposit: shared.MustNewMoney(10000, shared.USD),
	}
	err := service.CreateAccount(ctx, createCmd)
	require.NoError(t, err)

	// Deposit
	depositCmd := account.Deposit{
		AccountID:     "acc-123",
		Amount:        shared.MustNewMoney(5000, shared.USD),
		TransactionID: "tx-001",
		Description:   "Paycheck",
	}

	err = service.Deposit(ctx, depositCmd)

	require.NoError(t, err)

	// Verify balance
	acct, err := service.GetAccount(ctx, "acc-123")
	require.NoError(t, err)
	assert.True(t, acct.Balance().Equals(shared.MustNewMoney(15000, shared.USD)))
}

func TestAccountService_Deposit_NonExistentAccount_ReturnsError(t *testing.T) {
	store := eventstore.NewInMemoryEventStore()
	service := NewAccountService(store)
	ctx := context.Background()

	cmd := account.Deposit{
		AccountID:     "non-existent",
		Amount:        shared.MustNewMoney(5000, shared.USD),
		TransactionID: "tx-001",
	}

	err := service.Deposit(ctx, cmd)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to load account")
}

func TestAccountService_Withdraw(t *testing.T) {
	store := eventstore.NewInMemoryEventStore()
	service := NewAccountService(store)
	ctx := context.Background()

	// Create account with $100
	createCmd := account.CreateAccount{
		AccountID:      "acc-123",
		OwnerName:      "John Doe",
		InitialDeposit: shared.MustNewMoney(10000, shared.USD),
	}
	err := service.CreateAccount(ctx, createCmd)
	require.NoError(t, err)

	// Withdraw $30
	withdrawCmd := account.Withdraw{
		AccountID:     "acc-123",
		Amount:        shared.MustNewMoney(3000, shared.USD),
		TransactionID: "tx-001",
		Description:   "ATM",
	}

	err = service.Withdraw(ctx, withdrawCmd)

	require.NoError(t, err)

	// Verify balance: $100 - $30 = $70
	acct, err := service.GetAccount(ctx, "acc-123")
	require.NoError(t, err)
	assert.True(t, acct.Balance().Equals(shared.MustNewMoney(7000, shared.USD)))
}

func TestAccountService_Withdraw_InsufficientFunds_ReturnsError(t *testing.T) {
	store := eventstore.NewInMemoryEventStore()
	service := NewAccountService(store)
	ctx := context.Background()

	// Create account with $50
	createCmd := account.CreateAccount{
		AccountID:      "acc-123",
		OwnerName:      "John Doe",
		InitialDeposit: shared.MustNewMoney(5000, shared.USD),
	}
	err := service.CreateAccount(ctx, createCmd)
	require.NoError(t, err)

	// Try to withdraw $100
	withdrawCmd := account.Withdraw{
		AccountID:     "acc-123",
		Amount:        shared.MustNewMoney(10000, shared.USD),
		TransactionID: "tx-001",
	}

	err = service.Withdraw(ctx, withdrawCmd)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "withdrawal failed")

	// Balance should be unchanged
	acct, err := service.GetAccount(ctx, "acc-123")
	require.NoError(t, err)
	assert.True(t, acct.Balance().Equals(shared.MustNewMoney(5000, shared.USD)))
}

func TestAccountService_FullLifecycle(t *testing.T) {
	store := eventstore.NewInMemoryEventStore()
	service := NewAccountService(store)
	ctx := context.Background()

	// Create account with $100
	err := service.CreateAccount(ctx, account.CreateAccount{
		AccountID:      "acc-lifecycle",
		OwnerName:      "Alice",
		InitialDeposit: shared.MustNewMoney(10000, shared.USD),
	})
	require.NoError(t, err)

	// Deposit $50
	err = service.Deposit(ctx, account.Deposit{
		AccountID:     "acc-lifecycle",
		Amount:        shared.MustNewMoney(5000, shared.USD),
		TransactionID: "tx-deposit",
	})
	require.NoError(t, err)

	// Withdraw $30
	err = service.Withdraw(ctx, account.Withdraw{
		AccountID:     "acc-lifecycle",
		Amount:        shared.MustNewMoney(3000, shared.USD),
		TransactionID: "tx-withdraw",
	})
	require.NoError(t, err)

	// Verify final state: $100 + $50 - $30 = $120
	acct, err := service.GetAccount(ctx, "acc-lifecycle")
	require.NoError(t, err)
	assert.True(t, acct.Balance().Equals(shared.MustNewMoney(12000, shared.USD)))
	assert.Equal(t, 3, acct.Version())
}

func TestAccountService_GetAccount_NonExistent_ReturnsError(t *testing.T) {
	store := eventstore.NewInMemoryEventStore()
	service := NewAccountService(store)
	ctx := context.Background()

	_, err := service.GetAccount(ctx, "non-existent")

	require.Error(t, err)
	assert.ErrorIs(t, err, eventstore.ErrAggregateNotFound)
}

func TestAccountService_ConcurrencyConflict(t *testing.T) {
	store := eventstore.NewInMemoryEventStore()
	service := NewAccountService(store)
	ctx := context.Background()

	// Create account
	err := service.CreateAccount(ctx, account.CreateAccount{
		AccountID:      "acc-concurrent",
		OwnerName:      "Bob",
		InitialDeposit: shared.MustNewMoney(10000, shared.USD),
	})
	require.NoError(t, err)

	// Simulate two concurrent loads
	acct1, err := service.GetAccount(ctx, "acc-concurrent")
	require.NoError(t, err)

	acct2, err := service.GetAccount(ctx, "acc-concurrent")
	require.NoError(t, err)

	// Both try to deposit
	// First succeeds via service
	err = service.Deposit(ctx, account.Deposit{
		AccountID:     "acc-concurrent",
		Amount:        shared.MustNewMoney(1000, shared.USD),
		TransactionID: "tx-1",
	})
	require.NoError(t, err)

	// Second would conflict if we tried to use the stale acct2 directly
	// The service always loads fresh, so let's verify acct1 and acct2 are stale
	assert.Equal(t, 1, acct1.Version())
	assert.Equal(t, 1, acct2.Version())

	// Fresh load shows version 2
	fresh, err := service.GetAccount(ctx, "acc-concurrent")
	require.NoError(t, err)
	assert.Equal(t, 2, fresh.Version())
}
