// Package serialization handles JSON serialization of domain events for storage.
package serialization

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/YoussefSanad/eventsourcingfinance/internal/domain/account"
	"github.com/YoussefSanad/eventsourcingfinance/internal/domain/shared"
	"github.com/YoussefSanad/eventsourcingfinance/internal/domain/transfer"
)

// ErrUnknownEventType is returned when trying to deserialize an unknown event type.
var ErrUnknownEventType = errors.New("unknown event type")

// EventSerializer handles JSON serialization of domain events.
type EventSerializer struct {
	registry map[string]func() interface{}
}

// NewEventSerializer creates a new serializer with all known event types registered.
func NewEventSerializer() *EventSerializer {
	return &EventSerializer{
		registry: map[string]func() interface{}{
			// Account events
			"AccountCreated":  func() interface{} { return &accountCreatedDTO{} },
			"AccountCredited": func() interface{} { return &accountCreditedDTO{} },
			"AccountDebited":  func() interface{} { return &accountDebitedDTO{} },
			// Transfer events
			"TransferInitiated":           func() interface{} { return &transferInitiatedDTO{} },
			"SourceAccountDebited":        func() interface{} { return &sourceAccountDebitedDTO{} },
			"DestinationAccountCredited":  func() interface{} { return &destinationAccountCreditedDTO{} },
			"TransferCompleted":           func() interface{} { return &transferCompletedDTO{} },
			"TransferFailed":              func() interface{} { return &transferFailedDTO{} },
			"TransferCompensated":         func() interface{} { return &transferCompensatedDTO{} },
		},
	}
}

// Serialize converts a domain event to JSON bytes.
func (s *EventSerializer) Serialize(event interface{}) ([]byte, error) {
	var dto interface{}

	switch e := event.(type) {
	// Account events
	case account.AccountCreated:
		dto = toAccountCreatedDTO(e)
	case account.AccountCredited:
		dto = toAccountCreditedDTO(e)
	case account.AccountDebited:
		dto = toAccountDebitedDTO(e)
	// Transfer events
	case transfer.TransferInitiated:
		dto = toTransferInitiatedDTO(e)
	case transfer.SourceAccountDebited:
		dto = toSourceAccountDebitedDTO(e)
	case transfer.DestinationAccountCredited:
		dto = toDestinationAccountCreditedDTO(e)
	case transfer.TransferCompleted:
		dto = toTransferCompletedDTO(e)
	case transfer.TransferFailed:
		dto = toTransferFailedDTO(e)
	case transfer.TransferCompensated:
		dto = toTransferCompensatedDTO(e)
	default:
		return nil, ErrUnknownEventType
	}

	return json.Marshal(dto)
}

// Deserialize converts JSON bytes back to a domain event.
func (s *EventSerializer) Deserialize(data []byte, eventType string) (interface{}, error) {
	factory, ok := s.registry[eventType]
	if !ok {
		return nil, ErrUnknownEventType
	}

	dto := factory()
	if err := json.Unmarshal(data, dto); err != nil {
		return nil, err
	}

	// Convert DTO back to domain event
	switch eventType {
	// Account events
	case "AccountCreated":
		return fromAccountCreatedDTO(dto.(*accountCreatedDTO)), nil
	case "AccountCredited":
		return fromAccountCreditedDTO(dto.(*accountCreditedDTO)), nil
	case "AccountDebited":
		return fromAccountDebitedDTO(dto.(*accountDebitedDTO)), nil
	// Transfer events
	case "TransferInitiated":
		return fromTransferInitiatedDTO(dto.(*transferInitiatedDTO)), nil
	case "SourceAccountDebited":
		return fromSourceAccountDebitedDTO(dto.(*sourceAccountDebitedDTO)), nil
	case "DestinationAccountCredited":
		return fromDestinationAccountCreditedDTO(dto.(*destinationAccountCreditedDTO)), nil
	case "TransferCompleted":
		return fromTransferCompletedDTO(dto.(*transferCompletedDTO)), nil
	case "TransferFailed":
		return fromTransferFailedDTO(dto.(*transferFailedDTO)), nil
	case "TransferCompensated":
		return fromTransferCompensatedDTO(dto.(*transferCompensatedDTO)), nil
	default:
		return nil, ErrUnknownEventType
	}
}

// --- DTOs for JSON serialization ---

// moneyDTO is the JSON representation of Money
type moneyDTO struct {
	Amount   int64  `json:"amount"`
	Currency string `json:"currency"`
}

func toMoneyDTO(m shared.Money) moneyDTO {
	return moneyDTO{
		Amount:   m.Cents(),
		Currency: string(m.Currency()),
	}
}

func fromMoneyDTO(dto moneyDTO) shared.Money {
	// MustNewMoney is safe here because we serialized valid money
	return shared.MustNewMoney(dto.Amount, shared.Currency(dto.Currency))
}

// accountCreatedDTO is the JSON representation of AccountCreated
type accountCreatedDTO struct {
	EventID        string    `json:"event_id"`
	AccountID      string    `json:"account_id"`
	OwnerName      string    `json:"owner_name"`
	InitialBalance moneyDTO  `json:"initial_balance"`
	OccurredAt     time.Time `json:"occurred_at"`
}

func toAccountCreatedDTO(e account.AccountCreated) accountCreatedDTO {
	return accountCreatedDTO{
		EventID:        e.EventID(),
		AccountID:      e.AggregateID(),
		OwnerName:      e.OwnerName(),
		InitialBalance: toMoneyDTO(e.InitialBalance()),
		OccurredAt:     e.OccurredAt(),
	}
}

func fromAccountCreatedDTO(dto *accountCreatedDTO) account.AccountCreated {
	return account.NewAccountCreatedFromData(
		dto.EventID,
		dto.AccountID,
		dto.OwnerName,
		fromMoneyDTO(dto.InitialBalance),
		dto.OccurredAt,
	)
}

// accountCreditedDTO is the JSON representation of AccountCredited
type accountCreditedDTO struct {
	EventID       string    `json:"event_id"`
	AccountID     string    `json:"account_id"`
	Amount        moneyDTO  `json:"amount"`
	TransactionID string    `json:"transaction_id"`
	Description   string    `json:"description"`
	OccurredAt    time.Time `json:"occurred_at"`
}

func toAccountCreditedDTO(e account.AccountCredited) accountCreditedDTO {
	return accountCreditedDTO{
		EventID:       e.EventID(),
		AccountID:     e.AggregateID(),
		Amount:        toMoneyDTO(e.Amount()),
		TransactionID: e.TransactionID(),
		Description:   e.Description(),
		OccurredAt:    e.OccurredAt(),
	}
}

func fromAccountCreditedDTO(dto *accountCreditedDTO) account.AccountCredited {
	return account.NewAccountCreditedFromData(
		dto.EventID,
		dto.AccountID,
		fromMoneyDTO(dto.Amount),
		dto.TransactionID,
		dto.Description,
		dto.OccurredAt,
	)
}

// accountDebitedDTO is the JSON representation of AccountDebited
type accountDebitedDTO struct {
	EventID       string    `json:"event_id"`
	AccountID     string    `json:"account_id"`
	Amount        moneyDTO  `json:"amount"`
	TransactionID string    `json:"transaction_id"`
	Description   string    `json:"description"`
	OccurredAt    time.Time `json:"occurred_at"`
}

func toAccountDebitedDTO(e account.AccountDebited) accountDebitedDTO {
	return accountDebitedDTO{
		EventID:       e.EventID(),
		AccountID:     e.AggregateID(),
		Amount:        toMoneyDTO(e.Amount()),
		TransactionID: e.TransactionID(),
		Description:   e.Description(),
		OccurredAt:    e.OccurredAt(),
	}
}

func fromAccountDebitedDTO(dto *accountDebitedDTO) account.AccountDebited {
	return account.NewAccountDebitedFromData(
		dto.EventID,
		dto.AccountID,
		fromMoneyDTO(dto.Amount),
		dto.TransactionID,
		dto.Description,
		dto.OccurredAt,
	)
}

// --- Transfer Event DTOs ---

// transferInitiatedDTO is the JSON representation of TransferInitiated
type transferInitiatedDTO struct {
	EventID              string    `json:"event_id"`
	TransferID           string    `json:"transfer_id"`
	SourceAccountID      string    `json:"source_account_id"`
	DestinationAccountID string    `json:"destination_account_id"`
	Amount               moneyDTO  `json:"amount"`
	Description          string    `json:"description"`
	OccurredAt           time.Time `json:"occurred_at"`
}

func toTransferInitiatedDTO(e transfer.TransferInitiated) transferInitiatedDTO {
	return transferInitiatedDTO{
		EventID:              e.EventID(),
		TransferID:           e.AggregateID(),
		SourceAccountID:      e.SourceAccountID(),
		DestinationAccountID: e.DestinationAccountID(),
		Amount:               toMoneyDTO(e.Amount()),
		Description:          e.Description(),
		OccurredAt:           e.OccurredAt(),
	}
}

func fromTransferInitiatedDTO(dto *transferInitiatedDTO) transfer.TransferInitiated {
	return transfer.NewTransferInitiatedFromData(
		dto.EventID,
		dto.TransferID,
		dto.SourceAccountID,
		dto.DestinationAccountID,
		fromMoneyDTO(dto.Amount),
		dto.Description,
		dto.OccurredAt,
	)
}

// sourceAccountDebitedDTO is the JSON representation of SourceAccountDebited
type sourceAccountDebitedDTO struct {
	EventID       string    `json:"event_id"`
	TransferID    string    `json:"transfer_id"`
	AccountID     string    `json:"account_id"`
	Amount        moneyDTO  `json:"amount"`
	TransactionID string    `json:"transaction_id"`
	OccurredAt    time.Time `json:"occurred_at"`
}

func toSourceAccountDebitedDTO(e transfer.SourceAccountDebited) sourceAccountDebitedDTO {
	return sourceAccountDebitedDTO{
		EventID:       e.EventID(),
		TransferID:    e.AggregateID(),
		AccountID:     e.AccountID(),
		Amount:        toMoneyDTO(e.Amount()),
		TransactionID: e.TransactionID(),
		OccurredAt:    e.OccurredAt(),
	}
}

func fromSourceAccountDebitedDTO(dto *sourceAccountDebitedDTO) transfer.SourceAccountDebited {
	return transfer.NewSourceAccountDebitedFromData(
		dto.EventID,
		dto.TransferID,
		dto.AccountID,
		fromMoneyDTO(dto.Amount),
		dto.TransactionID,
		dto.OccurredAt,
	)
}

// destinationAccountCreditedDTO is the JSON representation of DestinationAccountCredited
type destinationAccountCreditedDTO struct {
	EventID       string    `json:"event_id"`
	TransferID    string    `json:"transfer_id"`
	AccountID     string    `json:"account_id"`
	Amount        moneyDTO  `json:"amount"`
	TransactionID string    `json:"transaction_id"`
	OccurredAt    time.Time `json:"occurred_at"`
}

func toDestinationAccountCreditedDTO(e transfer.DestinationAccountCredited) destinationAccountCreditedDTO {
	return destinationAccountCreditedDTO{
		EventID:       e.EventID(),
		TransferID:    e.AggregateID(),
		AccountID:     e.AccountID(),
		Amount:        toMoneyDTO(e.Amount()),
		TransactionID: e.TransactionID(),
		OccurredAt:    e.OccurredAt(),
	}
}

func fromDestinationAccountCreditedDTO(dto *destinationAccountCreditedDTO) transfer.DestinationAccountCredited {
	return transfer.NewDestinationAccountCreditedFromData(
		dto.EventID,
		dto.TransferID,
		dto.AccountID,
		fromMoneyDTO(dto.Amount),
		dto.TransactionID,
		dto.OccurredAt,
	)
}

// transferCompletedDTO is the JSON representation of TransferCompleted
type transferCompletedDTO struct {
	EventID    string    `json:"event_id"`
	TransferID string    `json:"transfer_id"`
	OccurredAt time.Time `json:"occurred_at"`
}

func toTransferCompletedDTO(e transfer.TransferCompleted) transferCompletedDTO {
	return transferCompletedDTO{
		EventID:    e.EventID(),
		TransferID: e.AggregateID(),
		OccurredAt: e.OccurredAt(),
	}
}

func fromTransferCompletedDTO(dto *transferCompletedDTO) transfer.TransferCompleted {
	return transfer.NewTransferCompletedFromData(
		dto.EventID,
		dto.TransferID,
		dto.OccurredAt,
	)
}

// transferFailedDTO is the JSON representation of TransferFailed
type transferFailedDTO struct {
	EventID    string    `json:"event_id"`
	TransferID string    `json:"transfer_id"`
	FailedStep string    `json:"failed_step"`
	Reason     string    `json:"reason"`
	OccurredAt time.Time `json:"occurred_at"`
}

func toTransferFailedDTO(e transfer.TransferFailed) transferFailedDTO {
	return transferFailedDTO{
		EventID:    e.EventID(),
		TransferID: e.AggregateID(),
		FailedStep: e.FailedStep(),
		Reason:     e.Reason(),
		OccurredAt: e.OccurredAt(),
	}
}

func fromTransferFailedDTO(dto *transferFailedDTO) transfer.TransferFailed {
	return transfer.NewTransferFailedFromData(
		dto.EventID,
		dto.TransferID,
		dto.FailedStep,
		dto.Reason,
		dto.OccurredAt,
	)
}

// transferCompensatedDTO is the JSON representation of TransferCompensated
type transferCompensatedDTO struct {
	EventID          string    `json:"event_id"`
	TransferID       string    `json:"transfer_id"`
	CompensationTxID string    `json:"compensation_tx_id"`
	OccurredAt       time.Time `json:"occurred_at"`
}

func toTransferCompensatedDTO(e transfer.TransferCompensated) transferCompensatedDTO {
	return transferCompensatedDTO{
		EventID:          e.EventID(),
		TransferID:       e.AggregateID(),
		CompensationTxID: e.CompensationTxID(),
		OccurredAt:       e.OccurredAt(),
	}
}

func fromTransferCompensatedDTO(dto *transferCompensatedDTO) transfer.TransferCompensated {
	return transfer.NewTransferCompensatedFromData(
		dto.EventID,
		dto.TransferID,
		dto.CompensationTxID,
		dto.OccurredAt,
	)
}
