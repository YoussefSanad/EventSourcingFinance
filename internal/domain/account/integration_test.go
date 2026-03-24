package account_test

import (
	"context"
	"testing"

	"github.com/YoussefSanad/eventsourcingfinance/internal/domain/account"
	"github.com/YoussefSanad/eventsourcingfinance/internal/domain/shared"
	"github.com/YoussefSanad/eventsourcingfinance/internal/eventstore"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const aggregateType = "Account"

// TestAccountLifecycle_FullFlow demonstrates the complete event sourcing pattern:
// 1. Create an account
// 2. Perform operations (deposit, withdraw)
// 3. Persist events to the store
// 4. Reload the account from events
// 5. Verify state is correctly rebuilt
func TestAccountLifecycle_FullFlow(t *testing.T) {
	ctx := context.Background()
	store := eventstore.NewInMemoryEventStore()

	// Step 1: Create a new account with $100
	createCmd := account.CreateAccount{
		AccountID:      "acc-integration-test",
		OwnerName:      "Integration Tester",
		InitialDeposit: shared.MustNewMoney(10000, shared.USD),
	}
	acct, err := account.Create(createCmd)
	require.NoError(t, err)

	// Persist the creation event
	err = persistChanges(ctx, store, acct)
	require.NoError(t, err)

	// Step 2: Deposit $50
	depositCmd := account.Deposit{
		AccountID:     "acc-integration-test",
		Amount:        shared.MustNewMoney(5000, shared.USD),
		TransactionID: "tx-deposit-001",
		Description:   "Initial deposit",
	}
	err = acct.Deposit(depositCmd)
	require.NoError(t, err)

	// Persist the deposit event
	err = persistChanges(ctx, store, acct)
	require.NoError(t, err)

	// Step 3: Withdraw $30
	withdrawCmd := account.Withdraw{
		AccountID:     "acc-integration-test",
		Amount:        shared.MustNewMoney(3000, shared.USD),
		TransactionID: "tx-withdraw-001",
		Description:   "ATM withdrawal",
	}
	err = acct.Withdraw(withdrawCmd)
	require.NoError(t, err)

	// Persist the withdrawal event
	err = persistChanges(ctx, store, acct)
	require.NoError(t, err)

	// Step 4: Reload the account from the event store
	reloadedAcct, err := loadAccount(ctx, store, "acc-integration-test")
	require.NoError(t, err)

	// Step 5: Verify the state was correctly rebuilt
	// $100 + $50 - $30 = $120
	expectedBalance := shared.MustNewMoney(12000, shared.USD)
	assert.Equal(t, "acc-integration-test", reloadedAcct.ID())
	assert.Equal(t, "Integration Tester", reloadedAcct.Owner())
	assert.True(t, reloadedAcct.Balance().Equals(expectedBalance))
	assert.Equal(t, account.StatusActive, reloadedAcct.Status())
	assert.Equal(t, 3, reloadedAcct.Version()) // 3 events: create, credit, debit
	assert.Empty(t, reloadedAcct.Changes())    // No uncommitted changes after load
}

// TestAccountLifecycle_InsufficientFunds_RejectsWithdrawal demonstrates
// that business rules are enforced and no event is created on failure.
func TestAccountLifecycle_InsufficientFunds_RejectsWithdrawal(t *testing.T) {
	ctx := context.Background()
	store := eventstore.NewInMemoryEventStore()

	// Create account with $50
	acct, err := account.Create(account.CreateAccount{
		AccountID:      "acc-low-balance",
		OwnerName:      "Low Balance User",
		InitialDeposit: shared.MustNewMoney(5000, shared.USD),
	})
	require.NoError(t, err)
	err = persistChanges(ctx, store, acct)
	require.NoError(t, err)

	// Try to withdraw $100 (should fail)
	err = acct.Withdraw(account.Withdraw{
		AccountID:     "acc-low-balance",
		Amount:        shared.MustNewMoney(10000, shared.USD),
		TransactionID: "tx-should-fail",
	})

	// Verify the withdrawal was rejected
	require.Error(t, err)
	assert.ErrorIs(t, err, account.ErrInsufficientFunds)

	// Verify no new events were created
	assert.Empty(t, acct.Changes())

	// Reload and verify balance unchanged
	reloaded, err := loadAccount(ctx, store, "acc-low-balance")
	require.NoError(t, err)
	assert.True(t, reloaded.Balance().Equals(shared.MustNewMoney(5000, shared.USD)))
}

// TestAccountLifecycle_ConcurrencyConflict demonstrates optimistic concurrency.
func TestAccountLifecycle_ConcurrencyConflict(t *testing.T) {
	ctx := context.Background()
	store := eventstore.NewInMemoryEventStore()

	// Create account
	acct, err := account.Create(account.CreateAccount{
		AccountID:      "acc-concurrent",
		OwnerName:      "Concurrent User",
		InitialDeposit: shared.MustNewMoney(10000, shared.USD),
	})
	require.NoError(t, err)
	err = persistChanges(ctx, store, acct)
	require.NoError(t, err)

	// Simulate two processes loading the same account
	process1, err := loadAccount(ctx, store, "acc-concurrent")
	require.NoError(t, err)

	process2, err := loadAccount(ctx, store, "acc-concurrent")
	require.NoError(t, err)

	// Both processes make changes
	err = process1.Deposit(account.Deposit{
		AccountID:     "acc-concurrent",
		Amount:        shared.MustNewMoney(5000, shared.USD),
		TransactionID: "tx-p1",
	})
	require.NoError(t, err)

	err = process2.Deposit(account.Deposit{
		AccountID:     "acc-concurrent",
		Amount:        shared.MustNewMoney(3000, shared.USD),
		TransactionID: "tx-p2",
	})
	require.NoError(t, err)

	// Process 1 saves first - succeeds
	err = persistChanges(ctx, store, process1)
	require.NoError(t, err)

	// Process 2 tries to save with stale version - should fail
	err = persistChanges(ctx, store, process2)
	require.Error(t, err)
	assert.ErrorIs(t, err, eventstore.ErrConcurrencyConflict)
}

// Helper functions

// persistChanges saves uncommitted events to the store.
func persistChanges(ctx context.Context, store eventstore.EventStore, acct *account.Account) error {
	changes := acct.Changes()
	if len(changes) == 0 {
		return nil
	}

	// Convert to interface slice
	events := make([]interface{}, len(changes))
	for i, e := range changes {
		events[i] = e
	}

	// Calculate expected version (version before these changes)
	expectedVersion := acct.Version()
	if expectedVersion == 0 && len(changes) > 0 {
		expectedVersion = -1 // New aggregate
	}

	err := store.Append(ctx, acct.ID(), aggregateType, events, expectedVersion)
	if err != nil {
		return err
	}

	acct.ClearChanges()
	return nil
}

// loadAccount reconstructs an account from the event store.
func loadAccount(ctx context.Context, store eventstore.EventStore, id string) (*account.Account, error) {
	storedEvents, err := store.Load(ctx, id, aggregateType)
	if err != nil {
		return nil, err
	}

	// Convert StoredEvents back to domain events
	events := make([]account.Event, len(storedEvents))
	for i, se := range storedEvents {
		events[i] = se.EventData.(account.Event)
	}

	return account.LoadFromHistory(events), nil
}
