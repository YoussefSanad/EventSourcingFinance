package dto

import (
	"github.com/YoussefSanad/eventsourcingfinance/internal/domain/account"
	"github.com/YoussefSanad/eventsourcingfinance/internal/domain/transfer"
)

// AccountResponse represents GET /accounts/{id} response.
type AccountResponse struct {
	ID      string   `json:"id"`
	Owner   string   `json:"owner"`
	Balance MoneyDTO `json:"balance"`
	Status  string   `json:"status"`
	Version int      `json:"version"`
}

// NewAccountResponse creates an AccountResponse from a domain Account.
func NewAccountResponse(acct *account.Account) AccountResponse {
	return AccountResponse{
		ID:    acct.ID(),
		Owner: acct.Owner(),
		Balance: MoneyDTO{
			Amount:   acct.Balance().Cents(),
			Currency: string(acct.Balance().Currency()),
		},
		Status:  string(acct.Status()),
		Version: acct.Version(),
	}
}

// CreateAccountResponse represents POST /accounts success response.
type CreateAccountResponse struct {
	AccountID string `json:"account_id"`
	Message   string `json:"message"`
}

// TransactionResponse represents deposit/withdraw success response.
type TransactionResponse struct {
	Message    string   `json:"message"`
	NewBalance MoneyDTO `json:"new_balance"`
}

// BalanceResponse represents GET /accounts/{id}/balance response.
// This is a fast, eventually consistent read from the projections table.
type BalanceResponse struct {
	AccountID string   `json:"account_id"`
	Balance   MoneyDTO `json:"balance"`
	Version   int      `json:"version"`
}

// TransferResponse represents GET /transfers/{id} and POST /transfers response.
type TransferResponse struct {
	TransferID           string   `json:"transfer_id"`
	SourceAccountID      string   `json:"source_account_id"`
	DestinationAccountID string   `json:"destination_account_id"`
	Amount               MoneyDTO `json:"amount"`
	Description          string   `json:"description,omitempty"`
	Status               string   `json:"status"`
	FailureReason        string   `json:"failure_reason,omitempty"`
	Version              int      `json:"version"`
}

// NewTransferResponse creates a TransferResponse from a domain Transfer.
func NewTransferResponse(xfer *transfer.Transfer) TransferResponse {
	return TransferResponse{
		TransferID:           xfer.ID(),
		SourceAccountID:      xfer.SourceAccountID(),
		DestinationAccountID: xfer.DestinationAccountID(),
		Amount: MoneyDTO{
			Amount:   xfer.Amount().Cents(),
			Currency: string(xfer.Amount().Currency()),
		},
		Description:   xfer.Description(),
		Status:        string(xfer.Status()),
		FailureReason: xfer.FailureReason(),
		Version:       xfer.Version(),
	}
}

// InitiateTransferResponse represents POST /transfers success response.
type InitiateTransferResponse struct {
	TransferID string `json:"transfer_id"`
	Status     string `json:"status"`
	Message    string `json:"message"`
}
