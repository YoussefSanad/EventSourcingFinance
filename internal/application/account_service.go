// Package application contains application services that orchestrate domain operations.
package application

import (
	"context"
	"fmt"

	"github.com/YoussefSanad/eventsourcingfinance/internal/domain/account"
	"github.com/YoussefSanad/eventsourcingfinance/internal/eventstore"
)

const aggregateType = "Account"

// AccountService orchestrates account operations.
// It handles loading aggregates from the event store, executing commands,
// and persisting the resulting events.
type AccountService struct {
	store eventstore.EventStore
}

// NewAccountService creates a new account service.
func NewAccountService(store eventstore.EventStore) *AccountService {
	return &AccountService{store: store}
}

// CreateAccount handles the CreateAccount command.
func (s *AccountService) CreateAccount(ctx context.Context, cmd account.CreateAccount) error {
	// Create the aggregate (produces AccountCreated event)
	acct, err := account.Create(cmd)
	if err != nil {
		return fmt.Errorf("failed to create account: %w", err)
	}

	// Persist the events (expect no prior events, hence -1)
	if err := s.persistChanges(ctx, acct, -1); err != nil {
		return err
	}

	return nil
}

// Deposit handles the Deposit command.
func (s *AccountService) Deposit(ctx context.Context, cmd account.Deposit) error {
	// Load the account from event store
	acct, err := s.loadAccount(ctx, cmd.AccountID)
	if err != nil {
		return err
	}

	// Execute the command
	if err := acct.Deposit(cmd); err != nil {
		return fmt.Errorf("deposit failed: %w", err)
	}

	// Persist the new events
	if err := s.persistChanges(ctx, acct, acct.Version()); err != nil {
		return err
	}

	return nil
}

// Withdraw handles the Withdraw command.
func (s *AccountService) Withdraw(ctx context.Context, cmd account.Withdraw) error {
	// Load the account from event store
	acct, err := s.loadAccount(ctx, cmd.AccountID)
	if err != nil {
		return err
	}

	// Execute the command
	if err := acct.Withdraw(cmd); err != nil {
		return fmt.Errorf("withdrawal failed: %w", err)
	}

	// Persist the new events
	if err := s.persistChanges(ctx, acct, acct.Version()); err != nil {
		return err
	}

	return nil
}

// GetAccount retrieves the current state of an account.
// This is a query operation - reads from event store and rebuilds state.
func (s *AccountService) GetAccount(ctx context.Context, accountID string) (*account.Account, error) {
	return s.loadAccount(ctx, accountID)
}

// loadAccount loads an account by replaying its events.
func (s *AccountService) loadAccount(ctx context.Context, accountID string) (*account.Account, error) {
	storedEvents, err := s.store.Load(ctx, accountID, aggregateType)
	if err != nil {
		return nil, fmt.Errorf("failed to load account %s: %w", accountID, err)
	}

	// Convert stored events to domain events
	events := make([]account.Event, len(storedEvents))
	for i, se := range storedEvents {
		domainEvent, ok := se.EventData.(account.Event)
		if !ok {
			return nil, fmt.Errorf("invalid event data type at version %d", se.Version)
		}
		events[i] = domainEvent
	}

	return account.LoadFromHistory(events), nil
}

// persistChanges saves uncommitted events to the store.
func (s *AccountService) persistChanges(ctx context.Context, acct *account.Account, expectedVersion int) error {
	changes := acct.Changes()
	if len(changes) == 0 {
		return nil
	}

	// Convert to interface slice for the event store
	events := make([]interface{}, len(changes))
	for i, e := range changes {
		events[i] = e
	}

	if err := s.store.Append(ctx, acct.ID(), aggregateType, events, expectedVersion); err != nil {
		return fmt.Errorf("failed to persist events: %w", err)
	}

	acct.ClearChanges()
	return nil
}
