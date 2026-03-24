package projections

import (
	"context"
	"errors"
)

// Repository errors.
var (
	ErrAccountNotFound = errors.New("account projection not found")
	ErrStaleVersion    = errors.New("stale version: event already processed")
)

// AccountRepository defines operations on the account read model.
type AccountRepository interface {
	// Get retrieves the current projection for an account.
	// Returns ErrAccountNotFound if the account doesn't exist.
	Get(ctx context.Context, accountID string) (*Account, error)

	// Save persists the projection with idempotency check.
	// Only saves if the new version is greater than the stored version.
	// Returns ErrStaleVersion if the version is not newer (idempotent - not an error in practice).
	Save(ctx context.Context, account *Account) error
}
