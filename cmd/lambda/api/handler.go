package main

import (
	"context"
	"net/http"
	"strings"

	"github.com/aws/aws-lambda-go/events"

	"github.com/YoussefSanad/eventsourcingfinance/cmd/lambda/api/dto"
	"github.com/YoussefSanad/eventsourcingfinance/cmd/lambda/api/handlers"
	"github.com/YoussefSanad/eventsourcingfinance/internal/application"
	"github.com/YoussefSanad/eventsourcingfinance/internal/projections"
)

// Handler routes API Gateway requests to the appropriate handler.
type Handler struct {
	accounts   *handlers.AccountHandler
	transfers  *handlers.TransferHandler
	onboarding *handlers.OnboardingHandler
}

// NewHandler creates a new Handler with the given services.
func NewHandler(
	accountService *application.AccountService,
	transferService *application.TransferService,
	accountRepo projections.AccountRepository,
	onboardingHandler *handlers.OnboardingHandler,
) *Handler {
	return &Handler{
		accounts:   handlers.NewAccountHandler(accountService, accountRepo),
		transfers:  handlers.NewTransferHandler(transferService),
		onboarding: onboardingHandler,
	}
}

// Handle processes an API Gateway request and routes it to the appropriate handler.
func (h *Handler) Handle(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	path := req.Path
	method := req.HTTPMethod

	// POST /accounts - Create account
	if path == "/accounts" && method == "POST" {
		return h.accounts.CreateAccount(ctx, req)
	}

	// Routes under /accounts/{id}
	if strings.HasPrefix(path, "/accounts/") {
		// POST /accounts/{id}/deposit
		if strings.HasSuffix(path, "/deposit") && method == "POST" {
			return h.accounts.Deposit(ctx, req)
		}

		// POST /accounts/{id}/withdraw
		if strings.HasSuffix(path, "/withdraw") && method == "POST" {
			return h.accounts.Withdraw(ctx, req)
		}

		// GET /accounts/{id}/balance - Fast eventually consistent read
		if strings.HasSuffix(path, "/balance") && method == "GET" {
			return h.accounts.GetAccountBalance(ctx, req)
		}

		// GET /accounts/{id} - Get account (no suffix)
		if method == "GET" && !strings.Contains(path[len("/accounts/"):], "/") {
			return h.accounts.GetAccount(ctx, req)
		}
	}

	// POST /transfers - Initiate transfer
	if path == "/transfers" && method == "POST" {
		return h.transfers.InitiateTransfer(ctx, req)
	}

	// Routes under /transfers/{id}
	if strings.HasPrefix(path, "/transfers/") {
		// GET /transfers/{id} - Get transfer
		if method == "GET" && !strings.Contains(path[len("/transfers/"):], "/") {
			return h.transfers.GetTransfer(ctx, req)
		}
	}

	// POST /onboarding - Start user onboarding
	if path == "/onboarding" && method == "POST" {
		return h.onboarding.StartOnboarding(ctx, req)
	}

	// 404 for unknown routes
	return handlers.JSONResponse(http.StatusNotFound, dto.ErrorResponse{
		Error: "Route not found",
		Code:  dto.CodeNotFound,
	})
}
