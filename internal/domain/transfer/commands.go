package transfer

import (
	"github.com/YoussefSanad/eventsourcingfinance/internal/domain/shared"
)

// InitiateTransfer is a command to start a new money transfer.
type InitiateTransfer struct {
	TransferID           string
	SourceAccountID      string
	DestinationAccountID string
	Amount               shared.Money
	Description          string
}

// Validate checks that the command has all required fields.
func (c InitiateTransfer) Validate() error {
	if c.TransferID == "" {
		return ErrInvalidTransferID
	}
	if c.SourceAccountID == "" {
		return ErrInvalidSourceAccount
	}
	if c.DestinationAccountID == "" {
		return ErrInvalidDestAccount
	}
	if c.SourceAccountID == c.DestinationAccountID {
		return ErrSameSourceAndDest
	}
	if c.Amount.Cents() <= 0 {
		return shared.ErrNegativeAmount
	}
	return nil
}