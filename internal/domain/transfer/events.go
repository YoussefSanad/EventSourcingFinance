package transfer

import (
	"time"

	"github.com/google/uuid"

	"github.com/YoussefSanad/eventsourcingfinance/internal/domain/shared"
)

// Event is a marker interface for transfer domain events.
// Events are immutable facts that have occurred - named in past tense.
type Event interface {
	EventID() string
	EventType() string
	OccurredAt() time.Time
	AggregateID() string
}

// --- TransferInitiated ---

// TransferInitiated is raised when a new transfer is requested.
type TransferInitiated struct {
	eventID              string
	transferID           string
	sourceAccountID      string
	destinationAccountID string
	amount               shared.Money
	description          string
	occurredAt           time.Time
}

func NewTransferInitiated(transferID, sourceAccountID, destinationAccountID string, amount shared.Money, description string) TransferInitiated {
	return TransferInitiated{
		eventID:              uuid.New().String(),
		transferID:           transferID,
		sourceAccountID:      sourceAccountID,
		destinationAccountID: destinationAccountID,
		amount:               amount,
		description:          description,
		occurredAt:           time.Now(),
	}
}

func NewTransferInitiatedFromData(eventID, transferID, sourceAccountID, destinationAccountID string, amount shared.Money, description string, occurredAt time.Time) TransferInitiated {
	return TransferInitiated{
		eventID:              eventID,
		transferID:           transferID,
		sourceAccountID:      sourceAccountID,
		destinationAccountID: destinationAccountID,
		amount:               amount,
		description:          description,
		occurredAt:           occurredAt,
	}
}

func (e TransferInitiated) EventID() string              { return e.eventID }
func (e TransferInitiated) EventType() string            { return "TransferInitiated" }
func (e TransferInitiated) OccurredAt() time.Time        { return e.occurredAt }
func (e TransferInitiated) AggregateID() string          { return e.transferID }
func (e TransferInitiated) SourceAccountID() string      { return e.sourceAccountID }
func (e TransferInitiated) DestinationAccountID() string { return e.destinationAccountID }
func (e TransferInitiated) Amount() shared.Money         { return e.amount }
func (e TransferInitiated) Description() string          { return e.description }

// --- SourceAccountDebited ---

// SourceAccountDebited is raised when the source account debit succeeds.
type SourceAccountDebited struct {
	eventID       string
	transferID    string
	accountID     string
	amount        shared.Money
	transactionID string
	occurredAt    time.Time
}

func NewSourceAccountDebited(transferID, accountID string, amount shared.Money, transactionID string) SourceAccountDebited {
	return SourceAccountDebited{
		eventID:       uuid.New().String(),
		transferID:    transferID,
		accountID:     accountID,
		amount:        amount,
		transactionID: transactionID,
		occurredAt:    time.Now(),
	}
}

func NewSourceAccountDebitedFromData(eventID, transferID, accountID string, amount shared.Money, transactionID string, occurredAt time.Time) SourceAccountDebited {
	return SourceAccountDebited{
		eventID:       eventID,
		transferID:    transferID,
		accountID:     accountID,
		amount:        amount,
		transactionID: transactionID,
		occurredAt:    occurredAt,
	}
}

func (e SourceAccountDebited) EventID() string       { return e.eventID }
func (e SourceAccountDebited) EventType() string     { return "SourceAccountDebited" }
func (e SourceAccountDebited) OccurredAt() time.Time { return e.occurredAt }
func (e SourceAccountDebited) AggregateID() string   { return e.transferID }
func (e SourceAccountDebited) AccountID() string     { return e.accountID }
func (e SourceAccountDebited) Amount() shared.Money  { return e.amount }
func (e SourceAccountDebited) TransactionID() string { return e.transactionID }

// --- DestinationAccountCredited ---

// DestinationAccountCredited is raised when the destination account credit succeeds.
type DestinationAccountCredited struct {
	eventID       string
	transferID    string
	accountID     string
	amount        shared.Money
	transactionID string
	occurredAt    time.Time
}

func NewDestinationAccountCredited(transferID, accountID string, amount shared.Money, transactionID string) DestinationAccountCredited {
	return DestinationAccountCredited{
		eventID:       uuid.New().String(),
		transferID:    transferID,
		accountID:     accountID,
		amount:        amount,
		transactionID: transactionID,
		occurredAt:    time.Now(),
	}
}

func NewDestinationAccountCreditedFromData(eventID, transferID, accountID string, amount shared.Money, transactionID string, occurredAt time.Time) DestinationAccountCredited {
	return DestinationAccountCredited{
		eventID:       eventID,
		transferID:    transferID,
		accountID:     accountID,
		amount:        amount,
		transactionID: transactionID,
		occurredAt:    occurredAt,
	}
}

func (e DestinationAccountCredited) EventID() string       { return e.eventID }
func (e DestinationAccountCredited) EventType() string     { return "DestinationAccountCredited" }
func (e DestinationAccountCredited) OccurredAt() time.Time { return e.occurredAt }
func (e DestinationAccountCredited) AggregateID() string   { return e.transferID }
func (e DestinationAccountCredited) AccountID() string     { return e.accountID }
func (e DestinationAccountCredited) Amount() shared.Money  { return e.amount }
func (e DestinationAccountCredited) TransactionID() string { return e.transactionID }

// --- TransferCompleted ---

// TransferCompleted is raised when the transfer saga completes successfully.
type TransferCompleted struct {
	eventID    string
	transferID string
	occurredAt time.Time
}

func NewTransferCompleted(transferID string) TransferCompleted {
	return TransferCompleted{
		eventID:    uuid.New().String(),
		transferID: transferID,
		occurredAt: time.Now(),
	}
}

func NewTransferCompletedFromData(eventID, transferID string, occurredAt time.Time) TransferCompleted {
	return TransferCompleted{
		eventID:    eventID,
		transferID: transferID,
		occurredAt: occurredAt,
	}
}

func (e TransferCompleted) EventID() string       { return e.eventID }
func (e TransferCompleted) EventType() string     { return "TransferCompleted" }
func (e TransferCompleted) OccurredAt() time.Time { return e.occurredAt }
func (e TransferCompleted) AggregateID() string   { return e.transferID }

// --- TransferFailed ---

// TransferFailed is raised when a step in the transfer saga fails.
type TransferFailed struct {
	eventID    string
	transferID string
	failedStep string
	reason     string
	occurredAt time.Time
}

func NewTransferFailed(transferID, failedStep, reason string) TransferFailed {
	return TransferFailed{
		eventID:    uuid.New().String(),
		transferID: transferID,
		failedStep: failedStep,
		reason:     reason,
		occurredAt: time.Now(),
	}
}

func NewTransferFailedFromData(eventID, transferID, failedStep, reason string, occurredAt time.Time) TransferFailed {
	return TransferFailed{
		eventID:    eventID,
		transferID: transferID,
		failedStep: failedStep,
		reason:     reason,
		occurredAt: occurredAt,
	}
}

func (e TransferFailed) EventID() string       { return e.eventID }
func (e TransferFailed) EventType() string     { return "TransferFailed" }
func (e TransferFailed) OccurredAt() time.Time { return e.occurredAt }
func (e TransferFailed) AggregateID() string   { return e.transferID }
func (e TransferFailed) FailedStep() string    { return e.failedStep }
func (e TransferFailed) Reason() string        { return e.reason }

// --- TransferCompensated ---

// TransferCompensated is raised when the rollback completes successfully.
type TransferCompensated struct {
	eventID          string
	transferID       string
	compensationTxID string
	occurredAt       time.Time
}

func NewTransferCompensated(transferID, compensationTxID string) TransferCompensated {
	return TransferCompensated{
		eventID:          uuid.New().String(),
		transferID:       transferID,
		compensationTxID: compensationTxID,
		occurredAt:       time.Now(),
	}
}

func NewTransferCompensatedFromData(eventID, transferID, compensationTxID string, occurredAt time.Time) TransferCompensated {
	return TransferCompensated{
		eventID:          eventID,
		transferID:       transferID,
		compensationTxID: compensationTxID,
		occurredAt:       occurredAt,
	}
}

func (e TransferCompensated) EventID() string          { return e.eventID }
func (e TransferCompensated) EventType() string        { return "TransferCompensated" }
func (e TransferCompensated) OccurredAt() time.Time    { return e.occurredAt }
func (e TransferCompensated) AggregateID() string      { return e.transferID }
func (e TransferCompensated) CompensationTxID() string { return e.compensationTxID }