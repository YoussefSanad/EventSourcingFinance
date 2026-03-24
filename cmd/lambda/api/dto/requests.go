package dto

import (
	"github.com/YoussefSanad/eventsourcingfinance/internal/domain/account"
	"github.com/YoussefSanad/eventsourcingfinance/internal/domain/shared"
	"github.com/YoussefSanad/eventsourcingfinance/internal/domain/transfer"
)

// MoneyDTO represents money in API requests/responses.
type MoneyDTO struct {
	Amount   int64  `json:"amount"`   // cents
	Currency string `json:"currency"` // USD, EUR, GBP
}

// ToMoney converts the DTO to a domain Money value object.
func (m MoneyDTO) ToMoney() (shared.Money, error) {
	return shared.NewMoney(m.Amount, shared.Currency(m.Currency))
}

// CreateAccountRequest represents POST /accounts request body.
type CreateAccountRequest struct {
	AccountID      string    `json:"account_id,omitempty"`
	OwnerName      string    `json:"owner_name"`
	InitialDeposit *MoneyDTO `json:"initial_deposit,omitempty"`
}

// ToCommand converts the request to a domain command.
func (r CreateAccountRequest) ToCommand() (account.CreateAccount, error) {
	initialDeposit := shared.ZeroMoney(shared.USD)
	if r.InitialDeposit != nil {
		m, err := r.InitialDeposit.ToMoney()
		if err != nil {
			return account.CreateAccount{}, err
		}
		initialDeposit = m
	}
	return account.CreateAccount{
		AccountID:      r.AccountID,
		OwnerName:      r.OwnerName,
		InitialDeposit: initialDeposit,
	}, nil
}

// DepositRequest represents POST /accounts/{id}/deposit request body.
type DepositRequest struct {
	Amount        MoneyDTO `json:"amount"`
	TransactionID string   `json:"transaction_id,omitempty"`
	Description   string   `json:"description,omitempty"`
}

// ToCommand converts the request to a domain command.
func (r DepositRequest) ToCommand(accountID string) (account.Deposit, error) {
	amount, err := r.Amount.ToMoney()
	if err != nil {
		return account.Deposit{}, err
	}
	return account.Deposit{
		AccountID:     accountID,
		Amount:        amount,
		TransactionID: r.TransactionID,
		Description:   r.Description,
	}, nil
}

// WithdrawRequest represents POST /accounts/{id}/withdraw request body.
type WithdrawRequest struct {
	Amount        MoneyDTO `json:"amount"`
	TransactionID string   `json:"transaction_id,omitempty"`
	Description   string   `json:"description,omitempty"`
}

// ToCommand converts the request to a domain command.
func (r WithdrawRequest) ToCommand(accountID string) (account.Withdraw, error) {
	amount, err := r.Amount.ToMoney()
	if err != nil {
		return account.Withdraw{}, err
	}
	return account.Withdraw{
		AccountID:     accountID,
		Amount:        amount,
		TransactionID: r.TransactionID,
		Description:   r.Description,
	}, nil
}

// InitiateTransferRequest represents POST /transfers request body.
type InitiateTransferRequest struct {
	TransferID           string   `json:"transfer_id,omitempty"`
	SourceAccountID      string   `json:"source_account_id"`
	DestinationAccountID string   `json:"destination_account_id"`
	Amount               MoneyDTO `json:"amount"`
	Description          string   `json:"description,omitempty"`
}

// ToCommand converts the request to a domain command.
func (r InitiateTransferRequest) ToCommand() (transfer.InitiateTransfer, error) {
	amount, err := r.Amount.ToMoney()
	if err != nil {
		return transfer.InitiateTransfer{}, err
	}
	return transfer.InitiateTransfer{
		TransferID:           r.TransferID,
		SourceAccountID:      r.SourceAccountID,
		DestinationAccountID: r.DestinationAccountID,
		Amount:               amount,
		Description:          r.Description,
	}, nil
}
