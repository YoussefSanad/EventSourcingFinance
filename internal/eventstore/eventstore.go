// Package eventstore provides abstractions for event persistence.
package eventstore

import (
	"context"
	"errors"
	"time"
)

// StoredEvent wraps a domain event with persistence metadata.
type StoredEvent struct {
	AggregateID   string
	AggregateType string
	EventType     string
	EventData     interface{} // The actual domain event
	Version       int         // Position in the aggregate's event stream
	Timestamp     time.Time
}

// EventStore defines the contract for event persistence.
// This interface is designed to be implemented by DynamoDB in future milestones.
type EventStore interface {
	// Append stores new events for an aggregate.
	// expectedVersion enables optimistic concurrency:
	//   - Use -1 for new aggregates (no prior events expected)
	//   - Use current version to detect concurrent modifications
	// Returns ErrConcurrencyConflict if the expected version doesn't match.
	Append(ctx context.Context, aggregateID, aggregateType string, events []interface{}, expectedVersion int) error

	// Load retrieves all events for an aggregate in order.
	// Returns ErrAggregateNotFound if no events exist for the aggregate.
	Load(ctx context.Context, aggregateID, aggregateType string) ([]StoredEvent, error)

	// LoadFrom retrieves events starting after a specific version.
	// Useful for loading events after a snapshot.
	LoadFrom(ctx context.Context, aggregateID, aggregateType string, afterVersion int) ([]StoredEvent, error)
}

// Errors for EventStore operations.
var (
	// ErrConcurrencyConflict indicates the aggregate was modified by another process.
	ErrConcurrencyConflict = errors.New("concurrency conflict: aggregate was modified")

	// ErrAggregateNotFound indicates no events exist for the requested aggregate.
	ErrAggregateNotFound = errors.New("aggregate not found")
)
