package application

import (
	"context"
	"fmt"

	"github.com/YoussefSanad/eventsourcingfinance/internal/domain/account"
	"github.com/YoussefSanad/eventsourcingfinance/internal/domain/transfer"
	"github.com/YoussefSanad/eventsourcingfinance/internal/eventstore"
)

const transferAggregateType = "Transfer"

// TransferService orchestrates money transfers between accounts.
// It implements the saga pattern for coordinating multi-step operations.
type TransferService struct {
	store          eventstore.EventStore
	accountService *AccountService
}

// NewTransferService creates a new transfer service.
func NewTransferService(store eventstore.EventStore, accountService *AccountService) *TransferService {
	return &TransferService{
		store:          store,
		accountService: accountService,
	}
}

// InitiateTransfer starts a new transfer saga.
// It validates the command, creates the transfer aggregate, and executes the saga.
func (s *TransferService) InitiateTransfer(ctx context.Context, cmd transfer.InitiateTransfer) (*transfer.Transfer, error) {
	// Check if transfer already exists (idempotency)
	existing, err := s.loadTransfer(ctx, cmd.TransferID)
	if err == nil {
		// Transfer exists - return it (idempotent)
		return existing, nil
	}
	if err != nil && err != eventstore.ErrAggregateNotFound {
		return nil, fmt.Errorf("failed to check existing transfer: %w", err)
	}

	// Validate both accounts exist
	if _, err := s.accountService.GetAccount(ctx, cmd.SourceAccountID); err != nil {
		return nil, fmt.Errorf("source account not found: %w", err)
	}
	if _, err := s.accountService.GetAccount(ctx, cmd.DestinationAccountID); err != nil {
		return nil, fmt.Errorf("destination account not found: %w", err)
	}

	// Create the transfer aggregate
	xfer, err := transfer.Initiate(cmd)
	if err != nil {
		return nil, fmt.Errorf("failed to initiate transfer: %w", err)
	}

	// Persist the TransferInitiated event
	if err := s.persistTransferChanges(ctx, xfer, -1); err != nil {
		return nil, err
	}

	// Execute the saga
	if err := s.executeSaga(ctx, xfer); err != nil {
		// Reload to get final state after saga execution
		xfer, _ = s.loadTransfer(ctx, cmd.TransferID)
		return xfer, err
	}

	// Reload to get final state
	return s.loadTransfer(ctx, cmd.TransferID)
}

// GetTransfer retrieves the current state of a transfer.
func (s *TransferService) GetTransfer(ctx context.Context, transferID string) (*transfer.Transfer, error) {
	return s.loadTransfer(ctx, transferID)
}

// ResumeSaga resumes a transfer saga from its current state.
// Useful for recovering from crashes or retrying failed operations.
func (s *TransferService) ResumeSaga(ctx context.Context, transferID string) error {
	xfer, err := s.loadTransfer(ctx, transferID)
	if err != nil {
		return err
	}
	return s.executeSaga(ctx, xfer)
}

// executeSaga runs the saga based on the current transfer state.
func (s *TransferService) executeSaga(ctx context.Context, xfer *transfer.Transfer) error {
	switch xfer.Status() {
	case transfer.StatusInitiated:
		return s.executeDebitSource(ctx, xfer)

	case transfer.StatusSourceDebited:
		return s.executeCreditDestination(ctx, xfer)

	case transfer.StatusFailed:
		if xfer.NeedsCompensation() {
			return s.executeCompensation(ctx, xfer)
		}
		return nil

	case transfer.StatusCompleted, transfer.StatusCompensated:
		// Terminal states - nothing to do
		return nil

	default:
		return fmt.Errorf("unknown transfer status: %s", xfer.Status())
	}
}

// executeDebitSource withdraws from the source account.
func (s *TransferService) executeDebitSource(ctx context.Context, xfer *transfer.Transfer) error {
	txID := fmt.Sprintf("transfer-%s-debit", xfer.ID())

	withdrawCmd := account.Withdraw{
		AccountID:     xfer.SourceAccountID(),
		Amount:        xfer.Amount(),
		TransactionID: txID,
		Description:   fmt.Sprintf("Transfer to %s: %s", xfer.DestinationAccountID(), xfer.Description()),
	}

	if err := s.accountService.Withdraw(ctx, withdrawCmd); err != nil {
		// Mark transfer as failed (no compensation needed since debit failed)
		xfer.MarkFailed("source_debit", err.Error())
		s.persistTransferChanges(ctx, xfer, xfer.Version())
		return fmt.Errorf("source debit failed: %w", err)
	}

	// Mark source debited
	if err := xfer.MarkSourceDebited(txID); err != nil {
		return fmt.Errorf("failed to mark source debited: %w", err)
	}
	if err := s.persistTransferChanges(ctx, xfer, xfer.Version()); err != nil {
		return err
	}

	// Continue saga
	return s.executeSaga(ctx, xfer)
}

// executeCreditDestination deposits to the destination account.
func (s *TransferService) executeCreditDestination(ctx context.Context, xfer *transfer.Transfer) error {
	txID := fmt.Sprintf("transfer-%s-credit", xfer.ID())

	depositCmd := account.Deposit{
		AccountID:     xfer.DestinationAccountID(),
		Amount:        xfer.Amount(),
		TransactionID: txID,
		Description:   fmt.Sprintf("Transfer from %s: %s", xfer.SourceAccountID(), xfer.Description()),
	}

	if err := s.accountService.Deposit(ctx, depositCmd); err != nil {
		// Mark failed - needs compensation
		xfer.MarkFailed("destination_credit", err.Error())
		s.persistTransferChanges(ctx, xfer, xfer.Version())

		// Execute compensation
		return s.executeCompensation(ctx, xfer)
	}

	// Mark destination credited (optional tracking)
	xfer.MarkDestinationCredited(txID)

	// Mark completed
	if err := xfer.MarkCompleted(); err != nil {
		return fmt.Errorf("failed to mark completed: %w", err)
	}
	return s.persistTransferChanges(ctx, xfer, xfer.Version())
}

// executeCompensation credits the source account back.
func (s *TransferService) executeCompensation(ctx context.Context, xfer *transfer.Transfer) error {
	if !xfer.NeedsCompensation() {
		return nil
	}

	txID := fmt.Sprintf("transfer-%s-compensation", xfer.ID())

	depositCmd := account.Deposit{
		AccountID:     xfer.SourceAccountID(),
		Amount:        xfer.Amount(),
		TransactionID: txID,
		Description:   fmt.Sprintf("Reversal of failed transfer %s", xfer.ID()),
	}

	if err := s.accountService.Deposit(ctx, depositCmd); err != nil {
		// Compensation failed - log for manual review
		return fmt.Errorf("compensation failed for transfer %s: %w", xfer.ID(), err)
	}

	// Mark compensated
	if err := xfer.MarkCompensated(txID); err != nil {
		return fmt.Errorf("failed to mark compensated: %w", err)
	}
	return s.persistTransferChanges(ctx, xfer, xfer.Version())
}

// loadTransfer loads a transfer by replaying its events.
func (s *TransferService) loadTransfer(ctx context.Context, transferID string) (*transfer.Transfer, error) {
	storedEvents, err := s.store.Load(ctx, transferID, transferAggregateType)
	if err != nil {
		return nil, err
	}

	// Convert stored events to domain events
	events := make([]transfer.Event, len(storedEvents))
	for i, se := range storedEvents {
		domainEvent, ok := se.EventData.(transfer.Event)
		if !ok {
			return nil, fmt.Errorf("invalid event data type at version %d", se.Version)
		}
		events[i] = domainEvent
	}

	return transfer.LoadFromHistory(events), nil
}

// persistTransferChanges saves uncommitted events to the store.
func (s *TransferService) persistTransferChanges(ctx context.Context, xfer *transfer.Transfer, expectedVersion int) error {
	changes := xfer.Changes()
	if len(changes) == 0 {
		return nil
	}

	// Convert to interface slice for the event store
	events := make([]interface{}, len(changes))
	for i, e := range changes {
		events[i] = e
	}

	if err := s.store.Append(ctx, xfer.ID(), transferAggregateType, events, expectedVersion); err != nil {
		return fmt.Errorf("failed to persist transfer events: %w", err)
	}

	xfer.ClearChanges()
	return nil
}