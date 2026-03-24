package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/aws/aws-lambda-go/events"
	"github.com/google/uuid"

	"github.com/YoussefSanad/eventsourcingfinance/cmd/lambda/api/dto"
	"github.com/YoussefSanad/eventsourcingfinance/internal/application"
	"github.com/YoussefSanad/eventsourcingfinance/internal/projections"
)

// AccountHandler handles account-related API requests.
type AccountHandler struct {
	service    *application.AccountService
	accountRepo projections.AccountRepository
}

// NewAccountHandler creates a new AccountHandler.
func NewAccountHandler(service *application.AccountService, accountRepo projections.AccountRepository) *AccountHandler {
	return &AccountHandler{
		service:    service,
		accountRepo: accountRepo,
	}
}

// CreateAccount handles POST /accounts.
func (h *AccountHandler) CreateAccount(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	var createReq dto.CreateAccountRequest
	if err := json.Unmarshal([]byte(req.Body), &createReq); err != nil {
		return JSONResponse(http.StatusBadRequest, dto.ErrorResponse{
			Error: "Invalid request body",
			Code:  dto.CodeInvalidJSON,
		})
	}

	// Generate account ID if not provided
	if createReq.AccountID == "" {
		createReq.AccountID = "acc-" + uuid.New().String()[:8]
	}

	cmd, err := createReq.ToCommand()
	if err != nil {
		return JSONResponse(http.StatusBadRequest, dto.ErrorResponse{
			Error: err.Error(),
			Code:  dto.CodeValidationError,
		})
	}

	if err := h.service.CreateAccount(ctx, cmd); err != nil {
		statusCode, errResp := dto.MapErrorToHTTPStatus(err)
		return JSONResponse(statusCode, errResp)
	}

	return JSONResponse(http.StatusCreated, dto.CreateAccountResponse{
		AccountID: createReq.AccountID,
		Message:   "Account created successfully",
	})
}

// GetAccount handles GET /accounts/{id}.
func (h *AccountHandler) GetAccount(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	accountID := extractAccountIDFromPath(req)

	acct, err := h.service.GetAccount(ctx, accountID)
	if err != nil {
		statusCode, errResp := dto.MapErrorToHTTPStatus(err)
		return JSONResponse(statusCode, errResp)
	}

	return JSONResponse(http.StatusOK, dto.NewAccountResponse(acct))
}

// GetAccountBalance handles GET /accounts/{id}/balance.
// This is a fast, eventually consistent read from the projections table.
func (h *AccountHandler) GetAccountBalance(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	accountID := extractAccountIDFromPath(req)

	account, err := h.accountRepo.Get(ctx, accountID)
	if err != nil {
		if errors.Is(err, projections.ErrAccountNotFound) {
			return JSONResponse(http.StatusNotFound, dto.ErrorResponse{
				Error: "Account not found",
				Code:  dto.CodeNotFound,
			})
		}
		return JSONResponse(http.StatusInternalServerError, dto.ErrorResponse{
			Error: "Failed to get account balance",
			Code:  dto.CodeInternalError,
		})
	}

	return JSONResponse(http.StatusOK, dto.BalanceResponse{
		AccountID: account.AccountID,
		Balance: dto.MoneyDTO{
			Amount:   account.BalanceCents,
			Currency: account.Currency,
		},
		Version: account.Version,
	})
}

// Deposit handles POST /accounts/{id}/deposit.
func (h *AccountHandler) Deposit(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	accountID := extractAccountIDFromPath(req)

	var depositReq dto.DepositRequest
	if err := json.Unmarshal([]byte(req.Body), &depositReq); err != nil {
		return JSONResponse(http.StatusBadRequest, dto.ErrorResponse{
			Error: "Invalid request body",
			Code:  dto.CodeInvalidJSON,
		})
	}

	// Generate transaction ID if not provided
	if depositReq.TransactionID == "" {
		depositReq.TransactionID = "tx-" + uuid.New().String()[:8]
	}

	cmd, err := depositReq.ToCommand(accountID)
	if err != nil {
		return JSONResponse(http.StatusBadRequest, dto.ErrorResponse{
			Error: err.Error(),
			Code:  dto.CodeValidationError,
		})
	}

	if err := h.service.Deposit(ctx, cmd); err != nil {
		statusCode, errResp := dto.MapErrorToHTTPStatus(err)
		return JSONResponse(statusCode, errResp)
	}

	// Fetch updated account for response
	acct, err := h.service.GetAccount(ctx, accountID)
	if err != nil {
		statusCode, errResp := dto.MapErrorToHTTPStatus(err)
		return JSONResponse(statusCode, errResp)
	}

	return JSONResponse(http.StatusOK, dto.TransactionResponse{
		Message: "Deposit successful",
		NewBalance: dto.MoneyDTO{
			Amount:   acct.Balance().Cents(),
			Currency: string(acct.Balance().Currency()),
		},
	})
}

// Withdraw handles POST /accounts/{id}/withdraw.
func (h *AccountHandler) Withdraw(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	accountID := extractAccountIDFromPath(req)

	var withdrawReq dto.WithdrawRequest
	if err := json.Unmarshal([]byte(req.Body), &withdrawReq); err != nil {
		return JSONResponse(http.StatusBadRequest, dto.ErrorResponse{
			Error: "Invalid request body",
			Code:  dto.CodeInvalidJSON,
		})
	}

	// Generate transaction ID if not provided
	if withdrawReq.TransactionID == "" {
		withdrawReq.TransactionID = "tx-" + uuid.New().String()[:8]
	}

	cmd, err := withdrawReq.ToCommand(accountID)
	if err != nil {
		return JSONResponse(http.StatusBadRequest, dto.ErrorResponse{
			Error: err.Error(),
			Code:  dto.CodeValidationError,
		})
	}

	if err := h.service.Withdraw(ctx, cmd); err != nil {
		statusCode, errResp := dto.MapErrorToHTTPStatus(err)
		return JSONResponse(statusCode, errResp)
	}

	// Fetch updated account for response
	acct, err := h.service.GetAccount(ctx, accountID)
	if err != nil {
		statusCode, errResp := dto.MapErrorToHTTPStatus(err)
		return JSONResponse(statusCode, errResp)
	}

	return JSONResponse(http.StatusOK, dto.TransactionResponse{
		Message: "Withdrawal successful",
		NewBalance: dto.MoneyDTO{
			Amount:   acct.Balance().Cents(),
			Currency: string(acct.Balance().Currency()),
		},
	})
}

// extractAccountIDFromPath extracts the account ID from the request path.
// Handles both path parameters and direct path parsing.
func extractAccountIDFromPath(req events.APIGatewayProxyRequest) string {
	// Try path parameters first (API Gateway sets this)
	if id, ok := req.PathParameters["id"]; ok && id != "" {
		return id
	}

	// Fallback to parsing from path: /accounts/{id} or /accounts/{id}/deposit
	parts := strings.Split(strings.Trim(req.Path, "/"), "/")
	if len(parts) >= 2 {
		return parts[1] // accounts/{id}
	}
	return ""
}

// JSONResponse creates an API Gateway response with JSON body.
func JSONResponse(statusCode int, body interface{}) (events.APIGatewayProxyResponse, error) {
	jsonBody, err := json.Marshal(body)
	if err != nil {
		return events.APIGatewayProxyResponse{
			StatusCode: http.StatusInternalServerError,
			Headers:    map[string]string{"Content-Type": "application/json"},
			Body:       `{"error":"Failed to marshal response","code":"INTERNAL_ERROR"}`,
		}, nil
	}

	return events.APIGatewayProxyResponse{
		StatusCode: statusCode,
		Headers:    map[string]string{"Content-Type": "application/json"},
		Body:       string(jsonBody),
	}, nil
}
