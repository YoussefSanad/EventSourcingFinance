package eventstore

import (
	"context"
	"sync"
	"time"
)

// InMemoryEventStore is a thread-safe, in-memory implementation of EventStore.
// Use for testing and learning; in production, use DynamoDB implementation.
type InMemoryEventStore struct {
	mu     sync.RWMutex
	events map[string][]StoredEvent // key: "aggregateType:aggregateID"
}

// NewInMemoryEventStore creates a new in-memory event store.
func NewInMemoryEventStore() *InMemoryEventStore {
	return &InMemoryEventStore{
		events: make(map[string][]StoredEvent),
	}
}

// key generates the storage key for an aggregate.
func (s *InMemoryEventStore) key(aggregateID, aggregateType string) string {
	return aggregateType + ":" + aggregateID
}

// Append stores new events for an aggregate with optimistic concurrency control.
func (s *InMemoryEventStore) Append(ctx context.Context, aggregateID, aggregateType string, events []interface{}, expectedVersion int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	key := s.key(aggregateID, aggregateType)
	existing := s.events[key]
	currentVersion := len(existing)

	// Optimistic concurrency check
	// -1 means we expect a new aggregate (no existing events)
	if expectedVersion == -1 {
		if currentVersion != 0 {
			return ErrConcurrencyConflict
		}
	} else if expectedVersion != currentVersion {
		return ErrConcurrencyConflict
	}

	// Append new events with incrementing versions
	now := time.Now()
	for i, event := range events {
		stored := StoredEvent{
			AggregateID:   aggregateID,
			AggregateType: aggregateType,
			EventType:     getEventTypeName(event),
			EventData:     event,
			Version:       currentVersion + i + 1,
			Timestamp:     now,
		}
		s.events[key] = append(s.events[key], stored)
	}

	return nil
}

// Load retrieves all events for an aggregate.
func (s *InMemoryEventStore) Load(ctx context.Context, aggregateID, aggregateType string) ([]StoredEvent, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	key := s.key(aggregateID, aggregateType)
	events, exists := s.events[key]
	if !exists || len(events) == 0 {
		return nil, ErrAggregateNotFound
	}

	// Return a copy to prevent mutation
	result := make([]StoredEvent, len(events))
	copy(result, events)
	return result, nil
}

// LoadFrom retrieves events after a specific version.
func (s *InMemoryEventStore) LoadFrom(ctx context.Context, aggregateID, aggregateType string, afterVersion int) ([]StoredEvent, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	key := s.key(aggregateID, aggregateType)
	events, exists := s.events[key]
	if !exists || len(events) == 0 {
		return nil, ErrAggregateNotFound
	}

	// Filter events after the specified version
	var result []StoredEvent
	for _, event := range events {
		if event.Version > afterVersion {
			result = append(result, event)
		}
	}
	return result, nil
}

// getEventTypeName extracts the event type name for storage.
func getEventTypeName(event interface{}) string {
	if typed, ok := event.(interface{ EventType() string }); ok {
		return typed.EventType()
	}
	return "Unknown"
}

// Ensure InMemoryEventStore implements EventStore
var _ EventStore = (*InMemoryEventStore)(nil)
