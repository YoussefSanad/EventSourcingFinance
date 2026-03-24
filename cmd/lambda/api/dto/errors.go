package dto

import (
	"errors"
	"net/http"

	"github.com/YoussefSanad/eventsourcingfinance/internal/domain/account"
	"github.com/YoussefSanad/eventsourcingfinance/internal/domain/shared"
	"github.com/YoussefSanad/eventsourcingfinance/internal/domain/transfer"
	"github.com/YoussefSanad/eventsourcingfinance/internal/eventstore"
)

// ErrorResponse represents an API error response.
type ErrorResponse struct {
	Error string `json:"error"`
	Code  string `json:"code"`
}

// Error codes for API responses.
const (
	CodeValidationError       = "VALIDATION_ERROR"
	CodeNotFound              = "NOT_FOUND"
	CodeBusinessRuleViolation = "BUSINESS_RULE_VIOLATION"
	CodeConcurrencyConflict   = "CONCURRENCY_CONFLICT"
	CodeInternalError         = "INTERNAL_ERROR"
	CodeInvalidJSON           = "INVALID_JSON"
)

// MapErrorToHTTPStatus maps a domain error to HTTP status code and error response.
func MapErrorToHTTPStatus(err error) (int, ErrorResponse) {
	// Validation errors -> 400
	if errors.Is(err, account.ErrInvalidAccountID) ||
		errors.Is(err, account.ErrInvalidOwnerName) ||
		errors.Is(err, account.ErrNonPositiveAmount) ||
		errors.Is(err, shared.ErrNegativeAmount) ||
		errors.Is(err, shared.ErrCurrencyMismatch) ||
		errors.Is(err, transfer.ErrInvalidTransferID) ||
		errors.Is(err, transfer.ErrInvalidSourceAccount) ||
		errors.Is(err, transfer.ErrInvalidDestAccount) ||
		errors.Is(err, transfer.ErrSameSourceAndDest) {
		return http.StatusBadRequest, ErrorResponse{
			Error: err.Error(),
			Code:  CodeValidationError,
		}
	}

	// Not found -> 404
	if errors.Is(err, eventstore.ErrAggregateNotFound) ||
		errors.Is(err, account.ErrAccountNotFound) ||
		errors.Is(err, transfer.ErrTransferNotFound) {
		return http.StatusNotFound, ErrorResponse{
			Error: "Resource not found",
			Code:  CodeNotFound,
		}
	}

	// Business rule violations -> 422
	if errors.Is(err, account.ErrAccountNotActive) ||
		errors.Is(err, account.ErrInsufficientFunds) ||
		errors.Is(err, transfer.ErrInvalidStateTransition) ||
		errors.Is(err, transfer.ErrTransferAlreadyComplete) ||
		errors.Is(err, transfer.ErrTransferAlreadyFailed) {
		return http.StatusUnprocessableEntity, ErrorResponse{
			Error: err.Error(),
			Code:  CodeBusinessRuleViolation,
		}
	}

	// Concurrency conflict -> 409
	if errors.Is(err, eventstore.ErrConcurrencyConflict) ||
		errors.Is(err, transfer.ErrTransferAlreadyExists) {
		return http.StatusConflict, ErrorResponse{
			Error: "Concurrent modification detected, please retry",
			Code:  CodeConcurrencyConflict,
		}
	}

	// Default -> 500
	return http.StatusInternalServerError, ErrorResponse{
		Error: "Internal server error",
		Code:  CodeInternalError,
	}
}
