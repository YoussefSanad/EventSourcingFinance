package transfer

import "github.com/YoussefSanad/eventsourcingfinance/internal/domain/shared"

// TransferStatus represents the lifecycle state of a transfer saga.
type TransferStatus string

const (
	StatusInitiated     TransferStatus = "initiated"
	StatusSourceDebited TransferStatus = "source_debited"
	StatusCompleted     TransferStatus = "completed"
	StatusFailed        TransferStatus = "failed"
	StatusCompensated   TransferStatus = "compensated"
)

// Transfer is the aggregate root for money transfers (saga coordinator).
// It tracks the state of a multi-step transfer operation.
type Transfer struct {
	id                   string
	sourceAccountID      string
	destinationAccountID string
	amount               shared.Money
	description          string
	status               TransferStatus
	failureReason        string
	sourceDebitTxID      string // Transaction ID of the source debit
	destCreditTxID       string // Transaction ID of the destination credit
	compensationTxID     string // Transaction ID of the compensation (if any)
	version              int
	changes              []Event
}

// --- Accessors ---

func (t *Transfer) ID() string                   { return t.id }
func (t *Transfer) SourceAccountID() string      { return t.sourceAccountID }
func (t *Transfer) DestinationAccountID() string { return t.destinationAccountID }
func (t *Transfer) Amount() shared.Money         { return t.amount }
func (t *Transfer) Description() string          { return t.description }
func (t *Transfer) Status() TransferStatus       { return t.status }
func (t *Transfer) FailureReason() string        { return t.failureReason }
func (t *Transfer) Version() int                 { return t.version }
func (t *Transfer) Changes() []Event             { return t.changes }

// ClearChanges removes uncommitted events after successful persistence.
func (t *Transfer) ClearChanges() {
	t.version += len(t.changes)
	t.changes = nil
}

// NeedsCompensation returns true if the transfer failed after debiting source.
func (t *Transfer) NeedsCompensation() bool {
	return t.status == StatusFailed && t.sourceDebitTxID != ""
}

// IsTerminal returns true if the transfer is in a final state.
func (t *Transfer) IsTerminal() bool {
	return t.status == StatusCompleted || t.status == StatusCompensated
}

// --- Factory Function ---

// Initiate creates a new Transfer aggregate from the InitiateTransfer command.
func Initiate(cmd InitiateTransfer) (*Transfer, error) {
	if err := cmd.Validate(); err != nil {
		return nil, err
	}

	transfer := &Transfer{}
	event := NewTransferInitiated(
		cmd.TransferID,
		cmd.SourceAccountID,
		cmd.DestinationAccountID,
		cmd.Amount,
		cmd.Description,
	)
	transfer.apply(event, true)
	return transfer, nil
}

// --- State Transition Methods ---

// MarkSourceDebited records that the source account was successfully debited.
func (t *Transfer) MarkSourceDebited(transactionID string) error {
	if t.status != StatusInitiated {
		return ErrInvalidStateTransition
	}

	event := NewSourceAccountDebited(t.id, t.sourceAccountID, t.amount, transactionID)
	t.apply(event, true)
	return nil
}

// MarkDestinationCredited records that the destination account was credited.
func (t *Transfer) MarkDestinationCredited(transactionID string) error {
	if t.status != StatusSourceDebited {
		return ErrInvalidStateTransition
	}

	event := NewDestinationAccountCredited(t.id, t.destinationAccountID, t.amount, transactionID)
	t.apply(event, true)
	return nil
}

// MarkCompleted records that the transfer saga completed successfully.
func (t *Transfer) MarkCompleted() error {
	if t.status != StatusSourceDebited {
		return ErrInvalidStateTransition
	}

	event := NewTransferCompleted(t.id)
	t.apply(event, true)
	return nil
}

// MarkFailed records that a step in the transfer failed.
func (t *Transfer) MarkFailed(failedStep, reason string) error {
	if t.status == StatusCompleted || t.status == StatusCompensated {
		return ErrInvalidStateTransition
	}

	event := NewTransferFailed(t.id, failedStep, reason)
	t.apply(event, true)
	return nil
}

// MarkCompensated records that the rollback completed successfully.
func (t *Transfer) MarkCompensated(compensationTxID string) error {
	if t.status != StatusFailed {
		return ErrInvalidStateTransition
	}
	if !t.NeedsCompensation() {
		return ErrNoCompensationNeeded
	}

	event := NewTransferCompensated(t.id, compensationTxID)
	t.apply(event, true)
	return nil
}

// --- Event Application ---

func (t *Transfer) apply(event Event, isNew bool) {
	switch e := event.(type) {
	case TransferInitiated:
		t.id = e.AggregateID()
		t.sourceAccountID = e.SourceAccountID()
		t.destinationAccountID = e.DestinationAccountID()
		t.amount = e.Amount()
		t.description = e.Description()
		t.status = StatusInitiated
	case SourceAccountDebited:
		t.status = StatusSourceDebited
		t.sourceDebitTxID = e.TransactionID()
	case DestinationAccountCredited:
		t.destCreditTxID = e.TransactionID()
	case TransferCompleted:
		t.status = StatusCompleted
	case TransferFailed:
		t.status = StatusFailed
		t.failureReason = e.Reason()
	case TransferCompensated:
		t.status = StatusCompensated
		t.compensationTxID = e.CompensationTxID()
	}

	if isNew {
		t.changes = append(t.changes, event)
	} else {
		t.version++
	}
}

// LoadFromHistory reconstructs a Transfer from its event history.
func LoadFromHistory(events []Event) *Transfer {
	transfer := &Transfer{}
	for _, event := range events {
		transfer.apply(event, false)
	}
	return transfer
}