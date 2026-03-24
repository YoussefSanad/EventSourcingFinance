package account

import "github.com/YoussefSanad/eventsourcingfinance/internal/domain/shared"

// AccountStatus represents the lifecycle state of an account.
type AccountStatus string

const (
	StatusActive AccountStatus = "active"
	StatusClosed AccountStatus = "closed"
)

// Account is the aggregate root for bank accounts.
// It enforces all business invariants and produces events.
type Account struct {
	id      string
	owner   string
	balance shared.Money
	status  AccountStatus
	version int     // Number of events applied (for optimistic concurrency)
	changes []Event // Uncommitted events
}

// --- Accessors ---

// ID returns the aggregate identifier.
func (a *Account) ID() string { return a.id }

// Owner returns the account owner's name.
func (a *Account) Owner() string { return a.owner }

// Balance returns the current balance.
func (a *Account) Balance() shared.Money { return a.balance }

// Status returns the account status.
func (a *Account) Status() AccountStatus { return a.status }

// Version returns the number of events applied from history.
func (a *Account) Version() int { return a.version }

// Changes returns uncommitted events that need to be persisted.
func (a *Account) Changes() []Event { return a.changes }

// ClearChanges removes uncommitted events after successful persistence
// and updates the version to reflect the persisted events.
func (a *Account) ClearChanges() {
	a.version += len(a.changes)
	a.changes = nil
}

// --- Command Handlers ---

// Create handles the CreateAccount command and returns a new Account.
// This is a factory function since we're creating a new aggregate.
func Create(cmd CreateAccount) (*Account, error) {
	if err := cmd.Validate(); err != nil {
		return nil, err
	}

	account := &Account{}
	event := NewAccountCreated(cmd.AccountID, cmd.OwnerName, cmd.InitialDeposit)
	account.apply(event, true)
	return account, nil
}

// Deposit handles the Deposit command.
func (a *Account) Deposit(cmd Deposit) error {
	if err := cmd.Validate(); err != nil {
		return err
	}
	if a.status != StatusActive {
		return ErrAccountNotActive
	}
	if cmd.Amount.Currency() != a.balance.Currency() {
		return shared.ErrCurrencyMismatch
	}

	event := NewAccountCredited(a.id, cmd.Amount, cmd.TransactionID, cmd.Description)
	a.apply(event, true)
	return nil
}

// Withdraw handles the Withdraw command.
func (a *Account) Withdraw(cmd Withdraw) error {
	if err := cmd.Validate(); err != nil {
		return err
	}
	if a.status != StatusActive {
		return ErrAccountNotActive
	}
	if cmd.Amount.Currency() != a.balance.Currency() {
		return shared.ErrCurrencyMismatch
	}

	// Check sufficient funds
	_, err := a.balance.Subtract(cmd.Amount)
	if err != nil {
		return ErrInsufficientFunds
	}

	event := NewAccountDebited(a.id, cmd.Amount, cmd.TransactionID, cmd.Description)
	a.apply(event, true)
	return nil
}

// --- Event Application ---

// apply updates the aggregate state based on the event.
// isNew indicates if this is a new event (command result) vs replayed from history.
func (a *Account) apply(event Event, isNew bool) {
	switch e := event.(type) {
	case AccountCreated:
		a.id = e.AggregateID()
		a.owner = e.OwnerName()
		a.balance = e.InitialBalance()
		a.status = StatusActive
	case AccountCredited:
		// Add is safe here because we validated currencies match
		newBalance, _ := a.balance.Add(e.Amount())
		a.balance = newBalance
	case AccountDebited:
		// Subtract is safe here because we validated sufficient funds
		newBalance, _ := a.balance.Subtract(e.Amount())
		a.balance = newBalance
	}

	if isNew {
		a.changes = append(a.changes, event)
	} else {
		a.version++
	}
}

// LoadFromHistory reconstructs an account from its event history.
// This is the core of event sourcing - state is derived by replaying events.
func LoadFromHistory(events []Event) *Account {
	account := &Account{}
	for _, event := range events {
		account.apply(event, false)
	}
	return account
}
