package main

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/YoussefSanad/eventsourcingfinance/internal/infrastructure/serialization"
	"github.com/YoussefSanad/eventsourcingfinance/internal/projections"
)

// inMemoryAccountRepo is a test implementation of projections.AccountRepository.
type inMemoryAccountRepo struct {
	mu       sync.RWMutex
	Accounts map[string]*projections.Account
}

func newInMemoryAccountRepo() *inMemoryAccountRepo {
	return &inMemoryAccountRepo{
		Accounts: make(map[string]*projections.Account),
	}
}

func (r *inMemoryAccountRepo) Get(ctx context.Context, accountID string) (*projections.Account, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if acct, ok := r.Accounts[accountID]; ok {
		// Return a copy to avoid mutations affecting stored data
		copy := *acct
		return &copy, nil
	}
	return nil, projections.ErrAccountNotFound
}

func (r *inMemoryAccountRepo) Save(ctx context.Context, account *projections.Account) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if existing, ok := r.Accounts[account.AccountID]; ok {
		if existing.Version >= account.Version {
			return projections.ErrStaleVersion
		}
	}

	// Make a copy to avoid mutation
	copy := *account
	r.Accounts[account.AccountID] = &copy
	return nil
}

func createHandler() (*Handler, *inMemoryAccountRepo) {
	repo := newInMemoryAccountRepo()
	serializer := serialization.NewEventSerializer()
	return NewHandler(repo, serializer), repo
}

func TestHandler_AccountCreated_CreatesProjection(t *testing.T) {
	handler, repo := createHandler()
	ctx := context.Background()

	now := time.Now().Format(time.RFC3339)
	eventData := `{"event_id":"evt-123","account_id":"acc-test","owner_name":"Alice","initial_balance":{"amount":10000,"currency":"USD"},"occurred_at":"` + now + `"}`

	event := events.DynamoDBEvent{
		Records: []events.DynamoDBEventRecord{
			{
				EventID:   "stream-1",
				EventName: "INSERT",
				Change: events.DynamoDBStreamRecord{
					NewImage: map[string]events.DynamoDBAttributeValue{
						"AggregateID": events.NewStringAttribute("acc-test"),
						"Version":     events.NewNumberAttribute("1"),
						"EventType":   events.NewStringAttribute("AccountCreated"),
						"EventData":   events.NewStringAttribute(eventData),
					},
				},
			},
		},
	}

	err := handler.Handle(ctx, event)
	require.NoError(t, err)

	// Verify projection was created
	acct, err := repo.Get(ctx, "acc-test")
	require.NoError(t, err)
	assert.Equal(t, "acc-test", acct.AccountID)
	assert.Equal(t, "Alice", acct.Owner)
	assert.Equal(t, int64(10000), acct.BalanceCents)
	assert.Equal(t, "USD", acct.Currency)
	assert.Equal(t, "active", acct.Status)
	assert.Equal(t, 1, acct.Version)
}

func TestHandler_AccountCredited_UpdatesBalance(t *testing.T) {
	handler, repo := createHandler()
	ctx := context.Background()

	// Setup: Create initial projection with version 0 so version 1 can be saved
	repo.Accounts["acc-credit"] = &projections.Account{
		AccountID:    "acc-credit",
		Owner:        "Bob",
		BalanceCents: 10000,
		Currency:     "USD",
		Status:       "active",
		Version:      1,
	}

	now := time.Now().Format(time.RFC3339)
	eventData := `{"event_id":"evt-456","account_id":"acc-credit","amount":{"amount":5000,"currency":"USD"},"transaction_id":"tx-123","description":"Deposit","occurred_at":"` + now + `"}`

	event := events.DynamoDBEvent{
		Records: []events.DynamoDBEventRecord{
			{
				EventID:   "stream-2",
				EventName: "INSERT",
				Change: events.DynamoDBStreamRecord{
					NewImage: map[string]events.DynamoDBAttributeValue{
						"AggregateID": events.NewStringAttribute("acc-credit"),
						"Version":     events.NewNumberAttribute("2"),
						"EventType":   events.NewStringAttribute("AccountCredited"),
						"EventData":   events.NewStringAttribute(eventData),
					},
				},
			},
		},
	}

	err := handler.Handle(ctx, event)
	require.NoError(t, err)

	// Verify balance was updated
	acct, err := repo.Get(ctx, "acc-credit")
	require.NoError(t, err)
	assert.Equal(t, int64(15000), acct.BalanceCents) // 10000 + 5000
	assert.Equal(t, 2, acct.Version)
}

func TestHandler_AccountDebited_UpdatesBalance(t *testing.T) {
	handler, repo := createHandler()
	ctx := context.Background()

	// Setup: Create initial projection directly in map
	repo.Accounts["acc-debit"] = &projections.Account{
		AccountID:    "acc-debit",
		Owner:        "Carol",
		BalanceCents: 10000,
		Currency:     "USD",
		Status:       "active",
		Version:      1,
	}

	now := time.Now().Format(time.RFC3339)
	eventData := `{"event_id":"evt-789","account_id":"acc-debit","amount":{"amount":3000,"currency":"USD"},"transaction_id":"tx-456","description":"Withdrawal","occurred_at":"` + now + `"}`

	event := events.DynamoDBEvent{
		Records: []events.DynamoDBEventRecord{
			{
				EventID:   "stream-3",
				EventName: "INSERT",
				Change: events.DynamoDBStreamRecord{
					NewImage: map[string]events.DynamoDBAttributeValue{
						"AggregateID": events.NewStringAttribute("acc-debit"),
						"Version":     events.NewNumberAttribute("2"),
						"EventType":   events.NewStringAttribute("AccountDebited"),
						"EventData":   events.NewStringAttribute(eventData),
					},
				},
			},
		},
	}

	err := handler.Handle(ctx, event)
	require.NoError(t, err)

	// Verify balance was updated
	acct, err := repo.Get(ctx, "acc-debit")
	require.NoError(t, err)
	assert.Equal(t, int64(7000), acct.BalanceCents) // 10000 - 3000
	assert.Equal(t, 2, acct.Version)
}

func TestHandler_Idempotency_SkipsAlreadyProcessedEvents(t *testing.T) {
	handler, repo := createHandler()
	ctx := context.Background()

	// Setup: Create projection at version 2 directly in map
	repo.Accounts["acc-idempotent"] = &projections.Account{
		AccountID:    "acc-idempotent",
		Owner:        "Dave",
		BalanceCents: 15000,
		Currency:     "USD",
		Status:       "active",
		Version:      2,
	}

	// Try to process an event with version 1 (already processed)
	now := time.Now().Format(time.RFC3339)
	eventData := `{"event_id":"evt-old","account_id":"acc-idempotent","amount":{"amount":5000,"currency":"USD"},"transaction_id":"tx-old","description":"Old deposit","occurred_at":"` + now + `"}`

	event := events.DynamoDBEvent{
		Records: []events.DynamoDBEventRecord{
			{
				EventID:   "stream-old",
				EventName: "INSERT",
				Change: events.DynamoDBStreamRecord{
					NewImage: map[string]events.DynamoDBAttributeValue{
						"AggregateID": events.NewStringAttribute("acc-idempotent"),
						"Version":     events.NewNumberAttribute("1"), // Old version
						"EventType":   events.NewStringAttribute("AccountCredited"),
						"EventData":   events.NewStringAttribute(eventData),
					},
				},
			},
		},
	}

	// Should not return error (idempotent)
	err := handler.Handle(ctx, event)
	require.NoError(t, err)

	// Verify balance was NOT changed
	acct, err := repo.Get(ctx, "acc-idempotent")
	require.NoError(t, err)
	assert.Equal(t, int64(15000), acct.BalanceCents) // Unchanged
	assert.Equal(t, 2, acct.Version)                 // Unchanged
}

func TestHandler_SkipsNonInsertEvents(t *testing.T) {
	handler, repo := createHandler()
	ctx := context.Background()

	event := events.DynamoDBEvent{
		Records: []events.DynamoDBEventRecord{
			{
				EventID:   "stream-modify",
				EventName: "MODIFY", // Not INSERT
				Change: events.DynamoDBStreamRecord{
					NewImage: map[string]events.DynamoDBAttributeValue{
						"AggregateID": events.NewStringAttribute("acc-test"),
						"Version":     events.NewNumberAttribute("1"),
						"EventType":   events.NewStringAttribute("AccountCreated"),
					},
				},
			},
			{
				EventID:   "stream-remove",
				EventName: "REMOVE", // Not INSERT
			},
		},
	}

	err := handler.Handle(ctx, event)
	require.NoError(t, err)

	// Verify no projection was created
	_, err = repo.Get(ctx, "acc-test")
	assert.ErrorIs(t, err, projections.ErrAccountNotFound)
}

func TestHandler_FullLifecycle(t *testing.T) {
	handler, repo := createHandler()
	ctx := context.Background()

	// Process AccountCreated
	now := time.Now().Format(time.RFC3339)
	createEvent := events.DynamoDBEvent{
		Records: []events.DynamoDBEventRecord{
			{
				EventID:   "stream-1",
				EventName: "INSERT",
				Change: events.DynamoDBStreamRecord{
					NewImage: map[string]events.DynamoDBAttributeValue{
						"AggregateID": events.NewStringAttribute("acc-lifecycle"),
						"Version":     events.NewNumberAttribute("1"),
						"EventType":   events.NewStringAttribute("AccountCreated"),
						"EventData":   events.NewStringAttribute(`{"event_id":"evt-1","account_id":"acc-lifecycle","owner_name":"Eve","initial_balance":{"amount":10000,"currency":"USD"},"occurred_at":"` + now + `"}`),
					},
				},
			},
		},
	}
	require.NoError(t, handler.Handle(ctx, createEvent))

	// Process AccountCredited
	creditEvent := events.DynamoDBEvent{
		Records: []events.DynamoDBEventRecord{
			{
				EventID:   "stream-2",
				EventName: "INSERT",
				Change: events.DynamoDBStreamRecord{
					NewImage: map[string]events.DynamoDBAttributeValue{
						"AggregateID": events.NewStringAttribute("acc-lifecycle"),
						"Version":     events.NewNumberAttribute("2"),
						"EventType":   events.NewStringAttribute("AccountCredited"),
						"EventData":   events.NewStringAttribute(`{"event_id":"evt-2","account_id":"acc-lifecycle","amount":{"amount":5000,"currency":"USD"},"transaction_id":"tx-1","description":"Deposit","occurred_at":"` + now + `"}`),
					},
				},
			},
		},
	}
	require.NoError(t, handler.Handle(ctx, creditEvent))

	// Process AccountDebited
	debitEvent := events.DynamoDBEvent{
		Records: []events.DynamoDBEventRecord{
			{
				EventID:   "stream-3",
				EventName: "INSERT",
				Change: events.DynamoDBStreamRecord{
					NewImage: map[string]events.DynamoDBAttributeValue{
						"AggregateID": events.NewStringAttribute("acc-lifecycle"),
						"Version":     events.NewNumberAttribute("3"),
						"EventType":   events.NewStringAttribute("AccountDebited"),
						"EventData":   events.NewStringAttribute(`{"event_id":"evt-3","account_id":"acc-lifecycle","amount":{"amount":3000,"currency":"USD"},"transaction_id":"tx-2","description":"Withdrawal","occurred_at":"` + now + `"}`),
					},
				},
			},
		},
	}
	require.NoError(t, handler.Handle(ctx, debitEvent))

	// Verify final state
	acct, err := repo.Get(ctx, "acc-lifecycle")
	require.NoError(t, err)
	assert.Equal(t, "acc-lifecycle", acct.AccountID)
	assert.Equal(t, "Eve", acct.Owner)
	assert.Equal(t, int64(12000), acct.BalanceCents) // 10000 + 5000 - 3000
	assert.Equal(t, "USD", acct.Currency)
	assert.Equal(t, "active", acct.Status)
	assert.Equal(t, 3, acct.Version)
}