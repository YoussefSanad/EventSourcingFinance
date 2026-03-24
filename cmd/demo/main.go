// Package main demonstrates the event sourcing patterns implemented in Milestone 1.
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/YoussefSanad/eventsourcingfinance/internal/domain/account"
	"github.com/YoussefSanad/eventsourcingfinance/internal/domain/shared"
	"github.com/YoussefSanad/eventsourcingfinance/internal/eventstore"
	"github.com/google/uuid"
)

const aggregateType = "Account"

func main() {
	fmt.Println("=== Event Sourcing Demo - Milestone 1 ===")
	fmt.Println()

	ctx := context.Background()
	store := eventstore.NewInMemoryEventStore()

	// Generate a unique account ID
	accountID := "acc-" + uuid.New().String()[:8]

	// Step 1: Create an account with $100
	fmt.Println("Step 1: Creating account with $100 initial deposit")
	acct, err := account.Create(account.CreateAccount{
		AccountID:      accountID,
		OwnerName:      "Alice Smith",
		InitialDeposit: shared.MustNewMoney(10000, shared.USD),
	})
	if err != nil {
		log.Fatalf("Failed to create account: %v", err)
	}
	printAccountState(acct)
	persistAndPrint(ctx, store, acct)

	// Step 2: Deposit $50
	fmt.Println("\nStep 2: Depositing $50")
	err = acct.Deposit(account.Deposit{
		AccountID:     accountID,
		Amount:        shared.MustNewMoney(5000, shared.USD),
		TransactionID: "tx-" + uuid.New().String()[:8],
		Description:   "Paycheck deposit",
	})
	if err != nil {
		log.Fatalf("Failed to deposit: %v", err)
	}
	printAccountState(acct)
	persistAndPrint(ctx, store, acct)

	// Step 3: Withdraw $30
	fmt.Println("\nStep 3: Withdrawing $30")
	err = acct.Withdraw(account.Withdraw{
		AccountID:     accountID,
		Amount:        shared.MustNewMoney(3000, shared.USD),
		TransactionID: "tx-" + uuid.New().String()[:8],
		Description:   "ATM withdrawal",
	})
	if err != nil {
		log.Fatalf("Failed to withdraw: %v", err)
	}
	printAccountState(acct)
	persistAndPrint(ctx, store, acct)

	// Step 4: Try to withdraw more than available (should fail)
	fmt.Println("\nStep 4: Attempting to withdraw $200 (should fail - insufficient funds)")
	err = acct.Withdraw(account.Withdraw{
		AccountID:     accountID,
		Amount:        shared.MustNewMoney(20000, shared.USD),
		TransactionID: "tx-" + uuid.New().String()[:8],
		Description:   "Large purchase",
	})
	if err != nil {
		fmt.Printf("  ✓ Correctly rejected: %v\n", err)
	} else {
		log.Fatal("Should have failed!")
	}

	// Step 5: Reload account from event store
	fmt.Println("\nStep 5: Reloading account from event store (proving state is derived from events)")
	reloaded, err := loadAccount(ctx, store, accountID)
	if err != nil {
		log.Fatalf("Failed to reload account: %v", err)
	}
	printAccountState(reloaded)

	// Step 6: Show all events in the store
	fmt.Println("\n=== Event Store Contents ===")
	printStoredEvents(ctx, store, accountID)

	fmt.Println("\n=== Demo Complete ===")
	fmt.Println("\nKey Takeaways:")
	fmt.Println("• State is derived by replaying events (LoadFromHistory)")
	fmt.Println("• Commands produce events; events mutate state")
	fmt.Println("• Business rules (insufficient funds) prevent invalid events")
	fmt.Println("• Version tracking enables optimistic concurrency")
}

func printAccountState(acct *account.Account) {
	fmt.Printf("  Account ID: %s\n", acct.ID())
	fmt.Printf("  Owner: %s\n", acct.Owner())
	fmt.Printf("  Balance: %s\n", acct.Balance())
	fmt.Printf("  Status: %s\n", acct.Status())
	fmt.Printf("  Version: %d\n", acct.Version())
	fmt.Printf("  Uncommitted Changes: %d\n", len(acct.Changes()))
}

func persistAndPrint(ctx context.Context, store *eventstore.InMemoryEventStore, acct *account.Account) {
	changes := acct.Changes()
	if len(changes) == 0 {
		return
	}

	events := make([]interface{}, len(changes))
	for i, e := range changes {
		events[i] = e
	}

	expectedVersion := acct.Version()
	if expectedVersion == 0 {
		expectedVersion = -1
	}

	err := store.Append(ctx, acct.ID(), aggregateType, events, expectedVersion)
	if err != nil {
		log.Fatalf("Failed to persist: %v", err)
	}

	acct.ClearChanges()
	fmt.Printf("  → Persisted %d event(s), version now: %d\n", len(events), acct.Version())
}

func loadAccount(ctx context.Context, store *eventstore.InMemoryEventStore, id string) (*account.Account, error) {
	storedEvents, err := store.Load(ctx, id, aggregateType)
	if err != nil {
		return nil, err
	}

	events := make([]account.Event, len(storedEvents))
	for i, se := range storedEvents {
		events[i] = se.EventData.(account.Event)
	}

	return account.LoadFromHistory(events), nil
}

func printStoredEvents(ctx context.Context, store *eventstore.InMemoryEventStore, id string) {
	storedEvents, err := store.Load(ctx, id, aggregateType)
	if err != nil {
		log.Printf("Failed to load events: %v", err)
		return
	}

	for _, se := range storedEvents {
		fmt.Printf("  [v%d] %s at %s\n", se.Version, se.EventType, se.Timestamp.Format("15:04:05.000"))
		switch e := se.EventData.(type) {
		case account.AccountCreated:
			fmt.Printf("       → Created for %s with %s\n", e.OwnerName(), e.InitialBalance())
		case account.AccountCredited:
			fmt.Printf("       → Credited %s (%s)\n", e.Amount(), e.Description())
		case account.AccountDebited:
			fmt.Printf("       → Debited %s (%s)\n", e.Amount(), e.Description())
		}
	}
}
