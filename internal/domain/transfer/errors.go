package transfer

import "errors"

// Domain errors for the Transfer aggregate.
var (
	// Command validation errors
	ErrInvalidTransferID    = errors.New("transfer ID is required")
	ErrInvalidSourceAccount = errors.New("source account ID is required")
	ErrInvalidDestAccount   = errors.New("destination account ID is required")
	ErrSameSourceAndDest    = errors.New("source and destination accounts must be different")

	// State transition errors
	ErrTransferAlreadyExists   = errors.New("transfer already exists")
	ErrTransferNotFound        = errors.New("transfer not found")
	ErrInvalidStateTransition  = errors.New("invalid transfer state transition")
	ErrTransferAlreadyComplete = errors.New("transfer is already completed")
	ErrTransferAlreadyFailed   = errors.New("transfer has already failed")
	ErrNoCompensationNeeded    = errors.New("no compensation needed for this transfer")
)