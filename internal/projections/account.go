// Package projections contains read models for CQRS queries.
package projections

import "time"

// Account is the denormalized read model representing the current state of an account.
// It is maintained by the projector Lambda which processes events from the event store.
type Account struct {
	AccountID    string
	Owner        string
	BalanceCents int64
	Currency     string
	Status       string
	CreatedAt    time.Time
	UpdatedAt    time.Time
	Version      int // Last processed event version (for idempotency)
}
