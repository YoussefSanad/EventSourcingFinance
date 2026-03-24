package account

import "github.com/YoussefSanad/eventsourcingfinance/internal/domain/shared"

// CreateAccount is a command to open a new account.
type CreateAccount struct {
	AccountID      string
	OwnerName      string
	InitialDeposit shared.Money
}

// Validate checks that the command is well-formed.
func (c CreateAccount) Validate() error {
	if c.AccountID == "" {
		return ErrInvalidAccountID
	}
	if c.OwnerName == "" {
		return ErrInvalidOwnerName
	}
	// InitialDeposit can be zero (open account with no money)
	// Money type already enforces non-negative
	return nil
}

// Deposit is a command to add funds to an account.
type Deposit struct {
	AccountID     string
	Amount        shared.Money
	TransactionID string
	Description   string
}

// Validate checks that the command is well-formed.
func (c Deposit) Validate() error {
	if c.AccountID == "" {
		return ErrInvalidAccountID
	}
	if !c.Amount.IsPositive() {
		return ErrNonPositiveAmount
	}
	return nil
}

// Withdraw is a command to remove funds from an account.
type Withdraw struct {
	AccountID     string
	Amount        shared.Money
	TransactionID string
	Description   string
}

// Validate checks that the command is well-formed.
func (c Withdraw) Validate() error {
	if c.AccountID == "" {
		return ErrInvalidAccountID
	}
	if !c.Amount.IsPositive() {
		return ErrNonPositiveAmount
	}
	return nil
}
