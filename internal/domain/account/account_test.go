package account

import (
	"testing"

	"github.com/YoussefSanad/eventsourcingfinance/internal/domain/shared"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// --- Create Account Tests ---

func TestCreate_ValidCommand_ReturnsAccountWithEvent(t *testing.T) {
	initialBalance := shared.MustNewMoney(10000, shared.USD) // $100

	cmd := CreateAccount{
		AccountID:      "acc-123",
		OwnerName:      "John Doe",
		InitialDeposit: initialBalance,
	}

	account, err := Create(cmd)

	require.NoError(t, err)
	assert.Equal(t, "acc-123", account.ID())
	assert.Equal(t, "John Doe", account.Owner())
	assert.True(t, account.Balance().Equals(initialBalance))
	assert.Equal(t, StatusActive, account.Status())

	// Should have exactly one uncommitted event
	changes := account.Changes()
	require.Len(t, changes, 1)

	event, ok := changes[0].(AccountCreated)
	require.True(t, ok, "event should be AccountCreated")
	assert.Equal(t, "acc-123", event.AggregateID())
	assert.Equal(t, "John Doe", event.OwnerName())
	assert.True(t, event.InitialBalance().Equals(initialBalance))
}

func TestCreate_ZeroInitialDeposit_Succeeds(t *testing.T) {
	cmd := CreateAccount{
		AccountID:      "acc-123",
		OwnerName:      "John Doe",
		InitialDeposit: shared.ZeroMoney(shared.USD),
	}

	account, err := Create(cmd)

	require.NoError(t, err)
	assert.True(t, account.Balance().IsZero())
}

func TestCreate_EmptyAccountID_ReturnsError(t *testing.T) {
	cmd := CreateAccount{
		AccountID:      "",
		OwnerName:      "John Doe",
		InitialDeposit: shared.ZeroMoney(shared.USD),
	}

	_, err := Create(cmd)

	require.Error(t, err)
	assert.ErrorIs(t, err, ErrInvalidAccountID)
}

func TestCreate_EmptyOwnerName_ReturnsError(t *testing.T) {
	cmd := CreateAccount{
		AccountID:      "acc-123",
		OwnerName:      "",
		InitialDeposit: shared.ZeroMoney(shared.USD),
	}

	_, err := Create(cmd)

	require.Error(t, err)
	assert.ErrorIs(t, err, ErrInvalidOwnerName)
}

// --- Deposit Tests ---

func TestDeposit_ValidAmount_IncreasesBalance(t *testing.T) {
	account := createActiveAccount(t, 10000) // $100
	depositAmount := shared.MustNewMoney(5000, shared.USD) // $50

	cmd := Deposit{
		AccountID:     "acc-123",
		Amount:        depositAmount,
		TransactionID: "tx-001",
		Description:   "Paycheck",
	}

	err := account.Deposit(cmd)

	require.NoError(t, err)
	expectedBalance := shared.MustNewMoney(15000, shared.USD) // $150
	assert.True(t, account.Balance().Equals(expectedBalance))
}

func TestDeposit_ValidAmount_ProducesAccountCreditedEvent(t *testing.T) {
	account := createActiveAccount(t, 10000)
	depositAmount := shared.MustNewMoney(5000, shared.USD)

	cmd := Deposit{
		AccountID:     "acc-123",
		Amount:        depositAmount,
		TransactionID: "tx-001",
		Description:   "Paycheck",
	}

	err := account.Deposit(cmd)

	require.NoError(t, err)

	// First change is AccountCreated, second should be AccountCredited
	changes := account.Changes()
	require.Len(t, changes, 2)

	event, ok := changes[1].(AccountCredited)
	require.True(t, ok, "second event should be AccountCredited")
	assert.Equal(t, "acc-123", event.AggregateID())
	assert.True(t, event.Amount().Equals(depositAmount))
	assert.Equal(t, "tx-001", event.TransactionID())
	assert.Equal(t, "Paycheck", event.Description())
}

func TestDeposit_ZeroAmount_ReturnsError(t *testing.T) {
	account := createActiveAccount(t, 10000)

	cmd := Deposit{
		AccountID:     "acc-123",
		Amount:        shared.ZeroMoney(shared.USD),
		TransactionID: "tx-001",
	}

	err := account.Deposit(cmd)

	require.Error(t, err)
	assert.ErrorIs(t, err, ErrNonPositiveAmount)
}

func TestDeposit_CurrencyMismatch_ReturnsError(t *testing.T) {
	account := createActiveAccount(t, 10000) // USD account
	euroDeposit := shared.MustNewMoney(5000, shared.EUR)

	cmd := Deposit{
		AccountID:     "acc-123",
		Amount:        euroDeposit,
		TransactionID: "tx-001",
	}

	err := account.Deposit(cmd)

	require.Error(t, err)
	assert.ErrorIs(t, err, shared.ErrCurrencyMismatch)
}

// --- Withdraw Tests ---

func TestWithdraw_SufficientFunds_DecreasesBalance(t *testing.T) {
	account := createActiveAccount(t, 10000) // $100
	withdrawAmount := shared.MustNewMoney(3000, shared.USD) // $30

	cmd := Withdraw{
		AccountID:     "acc-123",
		Amount:        withdrawAmount,
		TransactionID: "tx-001",
		Description:   "ATM withdrawal",
	}

	err := account.Withdraw(cmd)

	require.NoError(t, err)
	expectedBalance := shared.MustNewMoney(7000, shared.USD) // $70
	assert.True(t, account.Balance().Equals(expectedBalance))
}

func TestWithdraw_SufficientFunds_ProducesAccountDebitedEvent(t *testing.T) {
	account := createActiveAccount(t, 10000)
	withdrawAmount := shared.MustNewMoney(3000, shared.USD)

	cmd := Withdraw{
		AccountID:     "acc-123",
		Amount:        withdrawAmount,
		TransactionID: "tx-001",
		Description:   "ATM withdrawal",
	}

	err := account.Withdraw(cmd)

	require.NoError(t, err)

	changes := account.Changes()
	require.Len(t, changes, 2)

	event, ok := changes[1].(AccountDebited)
	require.True(t, ok, "second event should be AccountDebited")
	assert.Equal(t, "acc-123", event.AggregateID())
	assert.True(t, event.Amount().Equals(withdrawAmount))
	assert.Equal(t, "tx-001", event.TransactionID())
	assert.Equal(t, "ATM withdrawal", event.Description())
}

func TestWithdraw_ExactBalance_Succeeds(t *testing.T) {
	account := createActiveAccount(t, 10000) // $100
	withdrawAmount := shared.MustNewMoney(10000, shared.USD) // Withdraw exactly $100

	cmd := Withdraw{
		AccountID:     "acc-123",
		Amount:        withdrawAmount,
		TransactionID: "tx-001",
	}

	err := account.Withdraw(cmd)

	require.NoError(t, err)
	assert.True(t, account.Balance().IsZero())
}

func TestWithdraw_InsufficientFunds_ReturnsError(t *testing.T) {
	account := createActiveAccount(t, 5000) // $50
	withdrawAmount := shared.MustNewMoney(10000, shared.USD) // Try to withdraw $100

	cmd := Withdraw{
		AccountID:     "acc-123",
		Amount:        withdrawAmount,
		TransactionID: "tx-001",
	}

	err := account.Withdraw(cmd)

	require.Error(t, err)
	assert.ErrorIs(t, err, ErrInsufficientFunds)

	// Balance should remain unchanged
	expectedBalance := shared.MustNewMoney(5000, shared.USD)
	assert.True(t, account.Balance().Equals(expectedBalance))

	// No new event should be added
	assert.Len(t, account.Changes(), 1) // Only AccountCreated
}

func TestWithdraw_ZeroAmount_ReturnsError(t *testing.T) {
	account := createActiveAccount(t, 10000)

	cmd := Withdraw{
		AccountID:     "acc-123",
		Amount:        shared.ZeroMoney(shared.USD),
		TransactionID: "tx-001",
	}

	err := account.Withdraw(cmd)

	require.Error(t, err)
	assert.ErrorIs(t, err, ErrNonPositiveAmount)
}

func TestWithdraw_CurrencyMismatch_ReturnsError(t *testing.T) {
	account := createActiveAccount(t, 10000) // USD account
	euroWithdraw := shared.MustNewMoney(5000, shared.EUR)

	cmd := Withdraw{
		AccountID:     "acc-123",
		Amount:        euroWithdraw,
		TransactionID: "tx-001",
	}

	err := account.Withdraw(cmd)

	require.Error(t, err)
	assert.ErrorIs(t, err, shared.ErrCurrencyMismatch)
}

// --- LoadFromHistory Tests ---

func TestLoadFromHistory_EmptyEvents_ReturnsEmptyAccount(t *testing.T) {
	account := LoadFromHistory([]Event{})

	assert.Equal(t, "", account.ID())
	assert.Equal(t, 0, account.Version())
	assert.Empty(t, account.Changes())
}

func TestLoadFromHistory_SingleCreateEvent_RebuildsState(t *testing.T) {
	initialBalance := shared.MustNewMoney(10000, shared.USD)
	event := NewAccountCreated("acc-123", "John Doe", initialBalance)

	account := LoadFromHistory([]Event{event})

	assert.Equal(t, "acc-123", account.ID())
	assert.Equal(t, "John Doe", account.Owner())
	assert.True(t, account.Balance().Equals(initialBalance))
	assert.Equal(t, StatusActive, account.Status())
	assert.Equal(t, 1, account.Version())
	assert.Empty(t, account.Changes()) // No uncommitted changes when loading from history
}

func TestLoadFromHistory_MultipleEvents_RebuildsCorrectBalance(t *testing.T) {
	// Create account with $100
	event1 := NewAccountCreated("acc-123", "John Doe", shared.MustNewMoney(10000, shared.USD))
	// Deposit $50
	event2 := NewAccountCredited("acc-123", shared.MustNewMoney(5000, shared.USD), "tx-001", "Deposit")
	// Withdraw $30
	event3 := NewAccountDebited("acc-123", shared.MustNewMoney(3000, shared.USD), "tx-002", "Withdrawal")

	account := LoadFromHistory([]Event{event1, event2, event3})

	// $100 + $50 - $30 = $120
	expectedBalance := shared.MustNewMoney(12000, shared.USD)
	assert.True(t, account.Balance().Equals(expectedBalance))
	assert.Equal(t, 3, account.Version())
	assert.Empty(t, account.Changes())
}

// --- ClearChanges Tests ---

func TestClearChanges_RemovesUncommittedEventsAndUpdatesVersion(t *testing.T) {
	account := createActiveAccount(t, 10000)
	assert.Len(t, account.Changes(), 1)
	assert.Equal(t, 0, account.Version()) // Version is 0 before persistence

	account.ClearChanges()

	assert.Empty(t, account.Changes())
	assert.Equal(t, 1, account.Version()) // Version updated after persistence
}

func TestClearChanges_MultipleChanges_UpdatesVersionCorrectly(t *testing.T) {
	account := createActiveAccount(t, 10000)

	// Add a deposit
	err := account.Deposit(Deposit{
		AccountID:     "acc-123",
		Amount:        shared.MustNewMoney(5000, shared.USD),
		TransactionID: "tx-001",
	})
	require.NoError(t, err)

	assert.Len(t, account.Changes(), 2) // Create + Deposit
	assert.Equal(t, 0, account.Version())

	account.ClearChanges()

	assert.Empty(t, account.Changes())
	assert.Equal(t, 2, account.Version()) // Both events counted
}

// --- Event ID Tests ---

func TestEvents_HaveUniqueIDs(t *testing.T) {
	// Create multiple events
	event1 := NewAccountCreated("acc-1", "Owner", shared.ZeroMoney(shared.USD))
	event2 := NewAccountCreated("acc-2", "Owner", shared.ZeroMoney(shared.USD))
	event3 := NewAccountCredited("acc-1", shared.MustNewMoney(100, shared.USD), "tx-1", "")
	event4 := NewAccountDebited("acc-1", shared.MustNewMoney(50, shared.USD), "tx-2", "")

	// All event IDs should be non-empty
	assert.NotEmpty(t, event1.EventID())
	assert.NotEmpty(t, event2.EventID())
	assert.NotEmpty(t, event3.EventID())
	assert.NotEmpty(t, event4.EventID())

	// All event IDs should be unique
	ids := map[string]bool{
		event1.EventID(): true,
		event2.EventID(): true,
		event3.EventID(): true,
		event4.EventID(): true,
	}
	assert.Len(t, ids, 4, "all event IDs should be unique")
}

func TestAccountCreated_EventID_IsUUID(t *testing.T) {
	event := NewAccountCreated("acc-123", "John Doe", shared.ZeroMoney(shared.USD))

	// UUID format: 8-4-4-4-12 characters
	assert.Len(t, event.EventID(), 36)
	assert.Contains(t, event.EventID(), "-")
}

func TestCreate_ProducesEventWithID(t *testing.T) {
	account, err := Create(CreateAccount{
		AccountID:      "acc-123",
		OwnerName:      "John Doe",
		InitialDeposit: shared.ZeroMoney(shared.USD),
	})
	require.NoError(t, err)

	changes := account.Changes()
	require.Len(t, changes, 1)

	event := changes[0].(AccountCreated)
	assert.NotEmpty(t, event.EventID())
}

// --- Helper Functions ---

// createActiveAccount creates an account with the given balance in cents (USD).
func createActiveAccount(t *testing.T, balanceCents int64) *Account {
	t.Helper()
	initialBalance := shared.MustNewMoney(balanceCents, shared.USD)
	cmd := CreateAccount{
		AccountID:      "acc-123",
		OwnerName:      "John Doe",
		InitialDeposit: initialBalance,
	}
	account, err := Create(cmd)
	require.NoError(t, err)
	return account
}
