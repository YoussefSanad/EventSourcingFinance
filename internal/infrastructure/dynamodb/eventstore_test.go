//go:build integration

package dynamodb

import (
	"context"
	"testing"
	"time"

	"github.com/YoussefSanad/eventsourcingfinance/internal/domain/account"
	"github.com/YoussefSanad/eventsourcingfinance/internal/domain/shared"
	"github.com/YoussefSanad/eventsourcingfinance/internal/eventstore"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// setupTestStore creates a DynamoDB event store connected to DynamoDB Local.
func setupTestStore(t *testing.T) *DynamoDBEventStore {
	t.Helper()

	ctx := context.Background()

	// Configure AWS SDK for DynamoDB Local
	cfg, err := config.LoadDefaultConfig(ctx,
		config.WithRegion("us-east-1"),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider("local", "local", "")),
	)
	require.NoError(t, err)

	client := dynamodb.NewFromConfig(cfg, func(o *dynamodb.Options) {
		o.BaseEndpoint = aws.String("http://localhost:8000")
	})

	// Create a unique table name for this test
	tableName := "EventStore_" + uuid.New().String()[:8]
	store := NewDynamoDBEventStore(client, tableName)

	// Create the table
	err = store.CreateTable(ctx)
	require.NoError(t, err)

	// Wait for table to be ready
	time.Sleep(100 * time.Millisecond)

	return store
}

func TestDynamoDBStore_Append_NewAggregate(t *testing.T) {
	store := setupTestStore(t)
	ctx := context.Background()

	event := account.NewAccountCreated("acc-123", "John Doe", shared.MustNewMoney(10000, shared.USD))

	err := store.Append(ctx, "acc-123", "Account", []interface{}{event}, -1)

	require.NoError(t, err)
}

func TestDynamoDBStore_Load_ExistingAggregate(t *testing.T) {
	store := setupTestStore(t)
	ctx := context.Background()

	// Append events
	event1 := account.NewAccountCreated("acc-123", "John Doe", shared.MustNewMoney(10000, shared.USD))
	event2 := account.NewAccountCredited("acc-123", shared.MustNewMoney(5000, shared.USD), "tx-001", "Deposit")

	err := store.Append(ctx, "acc-123", "Account", []interface{}{event1, event2}, -1)
	require.NoError(t, err)

	// Load events
	loaded, err := store.Load(ctx, "acc-123", "Account")

	require.NoError(t, err)
	require.Len(t, loaded, 2)

	// Verify first event
	assert.Equal(t, "acc-123", loaded[0].AggregateID)
	assert.Equal(t, "Account", loaded[0].AggregateType)
	assert.Equal(t, "AccountCreated", loaded[0].EventType)
	assert.Equal(t, 1, loaded[0].Version)

	e1, ok := loaded[0].EventData.(account.AccountCreated)
	require.True(t, ok)
	assert.Equal(t, event1.EventID(), e1.EventID())
	assert.Equal(t, "John Doe", e1.OwnerName())

	// Verify second event
	assert.Equal(t, "AccountCredited", loaded[1].EventType)
	assert.Equal(t, 2, loaded[1].Version)
}

func TestDynamoDBStore_Load_NonExistent_ReturnsError(t *testing.T) {
	store := setupTestStore(t)
	ctx := context.Background()

	_, err := store.Load(ctx, "non-existent", "Account")

	require.Error(t, err)
	assert.ErrorIs(t, err, eventstore.ErrAggregateNotFound)
}

func TestDynamoDBStore_Append_ConcurrencyConflict_NewAggregate(t *testing.T) {
	store := setupTestStore(t)
	ctx := context.Background()

	// First append succeeds
	event1 := account.NewAccountCreated("acc-123", "John Doe", shared.ZeroMoney(shared.USD))
	err := store.Append(ctx, "acc-123", "Account", []interface{}{event1}, -1)
	require.NoError(t, err)

	// Second append with -1 (expecting new aggregate) should fail
	event2 := account.NewAccountCreated("acc-123", "Jane Doe", shared.ZeroMoney(shared.USD))
	err = store.Append(ctx, "acc-123", "Account", []interface{}{event2}, -1)

	require.Error(t, err)
	assert.ErrorIs(t, err, eventstore.ErrConcurrencyConflict)
}

func TestDynamoDBStore_Append_ConcurrencyConflict_WrongVersion(t *testing.T) {
	store := setupTestStore(t)
	ctx := context.Background()

	// Create aggregate with 2 events
	event1 := account.NewAccountCreated("acc-123", "John Doe", shared.MustNewMoney(10000, shared.USD))
	event2 := account.NewAccountCredited("acc-123", shared.MustNewMoney(5000, shared.USD), "tx-001", "")
	err := store.Append(ctx, "acc-123", "Account", []interface{}{event1, event2}, -1)
	require.NoError(t, err)

	// Try to append with wrong expected version (expect 1, but have 2)
	event3 := account.NewAccountDebited("acc-123", shared.MustNewMoney(1000, shared.USD), "tx-002", "")
	err = store.Append(ctx, "acc-123", "Account", []interface{}{event3}, 1)

	require.Error(t, err)
	assert.ErrorIs(t, err, eventstore.ErrConcurrencyConflict)
}

func TestDynamoDBStore_Append_CorrectVersion_Succeeds(t *testing.T) {
	store := setupTestStore(t)
	ctx := context.Background()

	// Create aggregate
	event1 := account.NewAccountCreated("acc-123", "John Doe", shared.MustNewMoney(10000, shared.USD))
	err := store.Append(ctx, "acc-123", "Account", []interface{}{event1}, -1)
	require.NoError(t, err)

	// Append with correct expected version
	event2 := account.NewAccountCredited("acc-123", shared.MustNewMoney(5000, shared.USD), "tx-001", "")
	err = store.Append(ctx, "acc-123", "Account", []interface{}{event2}, 1)

	require.NoError(t, err)

	// Verify both events are stored
	loaded, err := store.Load(ctx, "acc-123", "Account")
	require.NoError(t, err)
	assert.Len(t, loaded, 2)
}

func TestDynamoDBStore_LoadFrom_FiltersCorrectly(t *testing.T) {
	store := setupTestStore(t)
	ctx := context.Background()

	// Create aggregate with 5 events
	events := []interface{}{
		account.NewAccountCreated("acc-123", "John Doe", shared.MustNewMoney(10000, shared.USD)),
		account.NewAccountCredited("acc-123", shared.MustNewMoney(1000, shared.USD), "tx-1", ""),
		account.NewAccountCredited("acc-123", shared.MustNewMoney(2000, shared.USD), "tx-2", ""),
		account.NewAccountDebited("acc-123", shared.MustNewMoney(500, shared.USD), "tx-3", ""),
		account.NewAccountCredited("acc-123", shared.MustNewMoney(3000, shared.USD), "tx-4", ""),
	}
	err := store.Append(ctx, "acc-123", "Account", events, -1)
	require.NoError(t, err)

	// Load from version 2 (should get events 3, 4, 5)
	loaded, err := store.LoadFrom(ctx, "acc-123", "Account", 2)

	require.NoError(t, err)
	require.Len(t, loaded, 3)
	assert.Equal(t, 3, loaded[0].Version)
	assert.Equal(t, 4, loaded[1].Version)
	assert.Equal(t, 5, loaded[2].Version)
}

func TestDynamoDBStore_EventsAreOrdered(t *testing.T) {
	store := setupTestStore(t)
	ctx := context.Background()

	// Create many events
	events := make([]interface{}, 20)
	events[0] = account.NewAccountCreated("acc-123", "John Doe", shared.MustNewMoney(10000, shared.USD))
	for i := 1; i < 20; i++ {
		events[i] = account.NewAccountCredited("acc-123", shared.MustNewMoney(100, shared.USD), "tx-"+string(rune('a'+i)), "")
	}

	err := store.Append(ctx, "acc-123", "Account", events, -1)
	require.NoError(t, err)

	// Load and verify order
	loaded, err := store.Load(ctx, "acc-123", "Account")
	require.NoError(t, err)
	require.Len(t, loaded, 20)

	for i, event := range loaded {
		assert.Equal(t, i+1, event.Version, "events should be in order")
	}
}

func TestDynamoDBStore_DifferentAggregates_AreIsolated(t *testing.T) {
	store := setupTestStore(t)
	ctx := context.Background()

	// Create two different aggregates
	event1 := account.NewAccountCreated("acc-1", "Alice", shared.MustNewMoney(10000, shared.USD))
	event2 := account.NewAccountCreated("acc-2", "Bob", shared.MustNewMoney(20000, shared.USD))

	err := store.Append(ctx, "acc-1", "Account", []interface{}{event1}, -1)
	require.NoError(t, err)

	err = store.Append(ctx, "acc-2", "Account", []interface{}{event2}, -1)
	require.NoError(t, err)

	// Load each and verify isolation
	loaded1, err := store.Load(ctx, "acc-1", "Account")
	require.NoError(t, err)
	require.Len(t, loaded1, 1)

	loaded2, err := store.Load(ctx, "acc-2", "Account")
	require.NoError(t, err)
	require.Len(t, loaded2, 1)

	e1 := loaded1[0].EventData.(account.AccountCreated)
	e2 := loaded2[0].EventData.(account.AccountCreated)
	assert.Equal(t, "Alice", e1.OwnerName())
	assert.Equal(t, "Bob", e2.OwnerName())
}
