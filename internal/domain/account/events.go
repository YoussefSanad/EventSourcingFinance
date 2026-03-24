// Package account contains the Account aggregate and its events/commands.
package account

import (
	"time"

	"github.com/YoussefSanad/eventsourcingfinance/internal/domain/shared"
	"github.com/google/uuid"
)

// Event is a marker interface for account domain events.
// Events are immutable facts that have occurred - named in past tense.
type Event interface {
	// EventID returns the unique identifier for this event.
	EventID() string
	// EventType returns the type name for serialization/identification.
	EventType() string
	// OccurredAt returns when the event happened.
	OccurredAt() time.Time
	// AggregateID returns the ID of the account this event belongs to.
	AggregateID() string
}

// AccountCreated is raised when a new account is opened.
type AccountCreated struct {
	eventID        string
	accountID      string
	ownerName      string
	initialBalance shared.Money
	occurredAt     time.Time
}

// NewAccountCreated creates an AccountCreated event.
func NewAccountCreated(accountID, ownerName string, initialBalance shared.Money) AccountCreated {
	return AccountCreated{
		eventID:        uuid.New().String(),
		accountID:      accountID,
		ownerName:      ownerName,
		initialBalance: initialBalance,
		occurredAt:     time.Now(),
	}
}

// NewAccountCreatedFromData reconstructs an AccountCreated from stored data.
// Used by serialization layer when loading from event store.
func NewAccountCreatedFromData(eventID, accountID, ownerName string, initialBalance shared.Money, occurredAt time.Time) AccountCreated {
	return AccountCreated{
		eventID:        eventID,
		accountID:      accountID,
		ownerName:      ownerName,
		initialBalance: initialBalance,
		occurredAt:     occurredAt,
	}
}

func (e AccountCreated) EventID() string              { return e.eventID }
func (e AccountCreated) EventType() string            { return "AccountCreated" }
func (e AccountCreated) OccurredAt() time.Time        { return e.occurredAt }
func (e AccountCreated) AggregateID() string          { return e.accountID }
func (e AccountCreated) OwnerName() string            { return e.ownerName }
func (e AccountCreated) InitialBalance() shared.Money { return e.initialBalance }

// AccountCredited is raised when money is deposited into an account.
type AccountCredited struct {
	eventID       string
	accountID     string
	amount        shared.Money
	transactionID string
	description   string
	occurredAt    time.Time
}

// NewAccountCredited creates an AccountCredited event.
func NewAccountCredited(accountID string, amount shared.Money, transactionID, description string) AccountCredited {
	return AccountCredited{
		eventID:       uuid.New().String(),
		accountID:     accountID,
		amount:        amount,
		transactionID: transactionID,
		description:   description,
		occurredAt:    time.Now(),
	}
}

// NewAccountCreditedFromData reconstructs an AccountCredited from stored data.
func NewAccountCreditedFromData(eventID, accountID string, amount shared.Money, transactionID, description string, occurredAt time.Time) AccountCredited {
	return AccountCredited{
		eventID:       eventID,
		accountID:     accountID,
		amount:        amount,
		transactionID: transactionID,
		description:   description,
		occurredAt:    occurredAt,
	}
}

func (e AccountCredited) EventID() string       { return e.eventID }
func (e AccountCredited) EventType() string     { return "AccountCredited" }
func (e AccountCredited) OccurredAt() time.Time { return e.occurredAt }
func (e AccountCredited) AggregateID() string   { return e.accountID }
func (e AccountCredited) Amount() shared.Money  { return e.amount }
func (e AccountCredited) TransactionID() string { return e.transactionID }
func (e AccountCredited) Description() string   { return e.description }

// AccountDebited is raised when money is withdrawn from an account.
type AccountDebited struct {
	eventID       string
	accountID     string
	amount        shared.Money
	transactionID string
	description   string
	occurredAt    time.Time
}

// NewAccountDebited creates an AccountDebited event.
func NewAccountDebited(accountID string, amount shared.Money, transactionID, description string) AccountDebited {
	return AccountDebited{
		eventID:       uuid.New().String(),
		accountID:     accountID,
		amount:        amount,
		transactionID: transactionID,
		description:   description,
		occurredAt:    time.Now(),
	}
}

// NewAccountDebitedFromData reconstructs an AccountDebited from stored data.
func NewAccountDebitedFromData(eventID, accountID string, amount shared.Money, transactionID, description string, occurredAt time.Time) AccountDebited {
	return AccountDebited{
		eventID:       eventID,
		accountID:     accountID,
		amount:        amount,
		transactionID: transactionID,
		description:   description,
		occurredAt:    occurredAt,
	}
}

func (e AccountDebited) EventID() string       { return e.eventID }
func (e AccountDebited) EventType() string     { return "AccountDebited" }
func (e AccountDebited) OccurredAt() time.Time { return e.occurredAt }
func (e AccountDebited) AggregateID() string   { return e.accountID }
func (e AccountDebited) Amount() shared.Money  { return e.amount }
func (e AccountDebited) TransactionID() string { return e.transactionID }
func (e AccountDebited) Description() string   { return e.description }
