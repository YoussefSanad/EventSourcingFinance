package eventstore

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Simple test event for testing the store
type testEvent struct {
	Data string
}

func TestInMemoryStore_Append_NewAggregate(t *testing.T) {
	store := NewInMemoryEventStore()
	ctx := context.Background()

	events := []interface{}{
		testEvent{Data: "event1"},
		testEvent{Data: "event2"},
	}

	err := store.Append(ctx, "agg-123", "TestAggregate", events, -1)

	require.NoError(t, err)
}

func TestInMemoryStore_Load_ExistingAggregate(t *testing.T) {
	store := NewInMemoryEventStore()
	ctx := context.Background()

	// Append some events
	events := []interface{}{
		testEvent{Data: "event1"},
		testEvent{Data: "event2"},
	}
	err := store.Append(ctx, "agg-123", "TestAggregate", events, -1)
	require.NoError(t, err)

	// Load them back
	loaded, err := store.Load(ctx, "agg-123", "TestAggregate")

	require.NoError(t, err)
	require.Len(t, loaded, 2)

	// Check first event
	assert.Equal(t, "agg-123", loaded[0].AggregateID)
	assert.Equal(t, "TestAggregate", loaded[0].AggregateType)
	assert.Equal(t, 1, loaded[0].Version)
	e1, ok := loaded[0].EventData.(testEvent)
	require.True(t, ok)
	assert.Equal(t, "event1", e1.Data)

	// Check second event
	assert.Equal(t, 2, loaded[1].Version)
	e2, ok := loaded[1].EventData.(testEvent)
	require.True(t, ok)
	assert.Equal(t, "event2", e2.Data)
}

func TestInMemoryStore_Load_NonExistentAggregate_ReturnsError(t *testing.T) {
	store := NewInMemoryEventStore()
	ctx := context.Background()

	_, err := store.Load(ctx, "non-existent", "TestAggregate")

	require.Error(t, err)
	assert.ErrorIs(t, err, ErrAggregateNotFound)
}

func TestInMemoryStore_Append_ExpectedVersionMatches_Succeeds(t *testing.T) {
	store := NewInMemoryEventStore()
	ctx := context.Background()

	// First append with version -1 (new aggregate)
	err := store.Append(ctx, "agg-123", "TestAggregate", []interface{}{testEvent{Data: "event1"}}, -1)
	require.NoError(t, err)

	// Second append with expected version 1 (one event exists)
	err = store.Append(ctx, "agg-123", "TestAggregate", []interface{}{testEvent{Data: "event2"}}, 1)
	require.NoError(t, err)

	// Verify both events are stored
	loaded, err := store.Load(ctx, "agg-123", "TestAggregate")
	require.NoError(t, err)
	assert.Len(t, loaded, 2)
}

func TestInMemoryStore_Append_ConcurrencyConflict(t *testing.T) {
	store := NewInMemoryEventStore()
	ctx := context.Background()

	// First process appends an event
	err := store.Append(ctx, "agg-123", "TestAggregate", []interface{}{testEvent{Data: "event1"}}, -1)
	require.NoError(t, err)

	// Second process tries to append with stale version (thinks it's a new aggregate)
	err = store.Append(ctx, "agg-123", "TestAggregate", []interface{}{testEvent{Data: "event2"}}, -1)

	require.Error(t, err)
	assert.ErrorIs(t, err, ErrConcurrencyConflict)
}

func TestInMemoryStore_Append_WrongExpectedVersion_ReturnsConflict(t *testing.T) {
	store := NewInMemoryEventStore()
	ctx := context.Background()

	// Create aggregate with 2 events
	events := []interface{}{
		testEvent{Data: "event1"},
		testEvent{Data: "event2"},
	}
	err := store.Append(ctx, "agg-123", "TestAggregate", events, -1)
	require.NoError(t, err)

	// Try to append with wrong expected version (we have 2, but expect 1)
	err = store.Append(ctx, "agg-123", "TestAggregate", []interface{}{testEvent{Data: "event3"}}, 1)

	require.Error(t, err)
	assert.ErrorIs(t, err, ErrConcurrencyConflict)
}

func TestInMemoryStore_LoadFrom_FiltersCorrectly(t *testing.T) {
	store := NewInMemoryEventStore()
	ctx := context.Background()

	// Append 5 events
	events := []interface{}{
		testEvent{Data: "event1"},
		testEvent{Data: "event2"},
		testEvent{Data: "event3"},
		testEvent{Data: "event4"},
		testEvent{Data: "event5"},
	}
	err := store.Append(ctx, "agg-123", "TestAggregate", events, -1)
	require.NoError(t, err)

	// Load events after version 2 (should get events 3, 4, 5)
	loaded, err := store.LoadFrom(ctx, "agg-123", "TestAggregate", 2)

	require.NoError(t, err)
	require.Len(t, loaded, 3)
	assert.Equal(t, 3, loaded[0].Version)
	assert.Equal(t, 4, loaded[1].Version)
	assert.Equal(t, 5, loaded[2].Version)
}

func TestInMemoryStore_LoadFrom_AfterLastVersion_ReturnsEmpty(t *testing.T) {
	store := NewInMemoryEventStore()
	ctx := context.Background()

	events := []interface{}{testEvent{Data: "event1"}, testEvent{Data: "event2"}}
	err := store.Append(ctx, "agg-123", "TestAggregate", events, -1)
	require.NoError(t, err)

	// Load after version 2 (no events after that)
	loaded, err := store.LoadFrom(ctx, "agg-123", "TestAggregate", 2)

	require.NoError(t, err)
	assert.Empty(t, loaded)
}

func TestInMemoryStore_LoadFrom_NonExistent_ReturnsError(t *testing.T) {
	store := NewInMemoryEventStore()
	ctx := context.Background()

	_, err := store.LoadFrom(ctx, "non-existent", "TestAggregate", 0)

	require.Error(t, err)
	assert.ErrorIs(t, err, ErrAggregateNotFound)
}

func TestInMemoryStore_DifferentAggregates_AreIsolated(t *testing.T) {
	store := NewInMemoryEventStore()
	ctx := context.Background()

	// Append to two different aggregates
	err := store.Append(ctx, "agg-1", "TestAggregate", []interface{}{testEvent{Data: "agg1-event"}}, -1)
	require.NoError(t, err)

	err = store.Append(ctx, "agg-2", "TestAggregate", []interface{}{testEvent{Data: "agg2-event"}}, -1)
	require.NoError(t, err)

	// Load each and verify isolation
	loaded1, err := store.Load(ctx, "agg-1", "TestAggregate")
	require.NoError(t, err)
	require.Len(t, loaded1, 1)

	loaded2, err := store.Load(ctx, "agg-2", "TestAggregate")
	require.NoError(t, err)
	require.Len(t, loaded2, 1)

	e1 := loaded1[0].EventData.(testEvent)
	e2 := loaded2[0].EventData.(testEvent)
	assert.Equal(t, "agg1-event", e1.Data)
	assert.Equal(t, "agg2-event", e2.Data)
}

func TestInMemoryStore_SameIDDifferentTypes_AreIsolated(t *testing.T) {
	store := NewInMemoryEventStore()
	ctx := context.Background()

	// Same ID but different aggregate types
	err := store.Append(ctx, "id-123", "Account", []interface{}{testEvent{Data: "account-event"}}, -1)
	require.NoError(t, err)

	err = store.Append(ctx, "id-123", "Transaction", []interface{}{testEvent{Data: "transaction-event"}}, -1)
	require.NoError(t, err)

	// Load each type
	accounts, err := store.Load(ctx, "id-123", "Account")
	require.NoError(t, err)
	require.Len(t, accounts, 1)

	transactions, err := store.Load(ctx, "id-123", "Transaction")
	require.NoError(t, err)
	require.Len(t, transactions, 1)
}

func TestInMemoryStore_VersionsAreSequential(t *testing.T) {
	store := NewInMemoryEventStore()
	ctx := context.Background()

	// Append events in batches
	err := store.Append(ctx, "agg-123", "TestAggregate", []interface{}{testEvent{Data: "e1"}, testEvent{Data: "e2"}}, -1)
	require.NoError(t, err)

	err = store.Append(ctx, "agg-123", "TestAggregate", []interface{}{testEvent{Data: "e3"}}, 2)
	require.NoError(t, err)

	loaded, err := store.Load(ctx, "agg-123", "TestAggregate")
	require.NoError(t, err)

	// Verify sequential versions
	for i, event := range loaded {
		assert.Equal(t, i+1, event.Version)
	}
}
