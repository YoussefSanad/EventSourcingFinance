package account

import "errors"

// Domain errors for the Account aggregate.
var (
	// Command validation errors
	ErrInvalidAccountID  = errors.New("account ID is required")
	ErrInvalidOwnerName  = errors.New("owner name is required")
	ErrNonPositiveAmount = errors.New("amount must be positive")

	// Business rule violations
	ErrAccountNotActive  = errors.New("account is not active")
	ErrInsufficientFunds = errors.New("insufficient funds")
	ErrAccountNotFound   = errors.New("account not found")
)
