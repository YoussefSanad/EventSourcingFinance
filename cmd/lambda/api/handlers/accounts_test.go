package handlers_test

import (
	"context"
	"encoding/json"
	"sync"
	"testing"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/YoussefSanad/eventsourcingfinance/cmd/lambda/api/dto"
	"github.com/YoussefSanad/eventsourcingfinance/cmd/lambda/api/handlers"
	"github.com/YoussefSanad/eventsourcingfinance/internal/application"
	"github.com/YoussefSanad/eventsourcingfinance/internal/eventstore"
	"github.com/YoussefSanad/eventsourcingfinance/internal/projections"
)

// inMemoryAccountRepo is a test implementation of projections.AccountRepository.
type inMemoryAccountRepo struct {
	mu       sync.RWMutex
	accounts map[string]*projections.Account
}

func newInMemoryAccountRepo() *inMemoryAccountRepo {
	return &inMemoryAccountRepo{
		accounts: make(map[string]*projections.Account),
	}
}

func (r *inMemoryAccountRepo) Get(ctx context.Context, accountID string) (*projections.Account, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if acct, ok := r.accounts[accountID]; ok {
		return acct, nil
	}
	return nil, projections.ErrAccountNotFound
}

func (r *inMemoryAccountRepo) Save(ctx context.Context, account *projections.Account) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if existing, ok := r.accounts[account.AccountID]; ok {
		if existing.Version >= account.Version {
			return projections.ErrStaleVersion
		}
	}

	r.accounts[account.AccountID] = account
	return nil
}

func setupHandler() *handlers.AccountHandler {
	store := eventstore.NewInMemoryEventStore()
	service := application.NewAccountService(store)
	accountRepo := newInMemoryAccountRepo()
	return handlers.NewAccountHandler(service, accountRepo)
}

func setupHandlerWithRepo() (*handlers.AccountHandler, *inMemoryAccountRepo) {
	store := eventstore.NewInMemoryEventStore()
	service := application.NewAccountService(store)
	accountRepo := newInMemoryAccountRepo()
	return handlers.NewAccountHandler(service, accountRepo), accountRepo
}

func TestAccountHandler_CreateAccount_Success(t *testing.T) {
	handler := setupHandler()
	ctx := context.Background()

	req := events.APIGatewayProxyRequest{
		Body: `{"account_id":"acc-test","owner_name":"Alice","initial_deposit":{"amount":10000,"currency":"USD"}}`,
	}

	resp, err := handler.CreateAccount(ctx, req)

	require.NoError(t, err)
	assert.Equal(t, 201, resp.StatusCode)

	var createResp dto.CreateAccountResponse
	err = json.Unmarshal([]byte(resp.Body), &createResp)
	require.NoError(t, err)
	assert.Equal(t, "acc-test", createResp.AccountID)
	assert.Equal(t, "Account created successfully", createResp.Message)
}

func TestAccountHandler_CreateAccount_GeneratesAccountID(t *testing.T) {
	handler := setupHandler()
	ctx := context.Background()

	req := events.APIGatewayProxyRequest{
		Body: `{"owner_name":"Bob","initial_deposit":{"amount":5000,"currency":"USD"}}`,
	}

	resp, err := handler.CreateAccount(ctx, req)

	require.NoError(t, err)
	assert.Equal(t, 201, resp.StatusCode)

	var createResp dto.CreateAccountResponse
	json.Unmarshal([]byte(resp.Body), &createResp)
	assert.True(t, len(createResp.AccountID) > 0, "AccountID should be generated")
	assert.Contains(t, createResp.AccountID, "acc-")
}

func TestAccountHandler_CreateAccount_InvalidJSON(t *testing.T) {
	handler := setupHandler()
	ctx := context.Background()

	req := events.APIGatewayProxyRequest{
		Body: `{"invalid json`,
	}

	resp, err := handler.CreateAccount(ctx, req)

	require.NoError(t, err)
	assert.Equal(t, 400, resp.StatusCode)

	var errResp dto.ErrorResponse
	json.Unmarshal([]byte(resp.Body), &errResp)
	assert.Equal(t, dto.CodeInvalidJSON, errResp.Code)
}

func TestAccountHandler_CreateAccount_MissingOwnerName(t *testing.T) {
	handler := setupHandler()
	ctx := context.Background()

	req := events.APIGatewayProxyRequest{
		Body: `{"account_id":"acc-test","initial_deposit":{"amount":10000,"currency":"USD"}}`,
	}

	resp, err := handler.CreateAccount(ctx, req)

	require.NoError(t, err)
	assert.Equal(t, 400, resp.StatusCode)

	var errResp dto.ErrorResponse
	json.Unmarshal([]byte(resp.Body), &errResp)
	assert.Equal(t, dto.CodeValidationError, errResp.Code)
}

func TestAccountHandler_GetAccount_Success(t *testing.T) {
	handler := setupHandler()
	ctx := context.Background()

	// Create account first
	createReq := events.APIGatewayProxyRequest{
		Body: `{"account_id":"acc-get","owner_name":"Carol","initial_deposit":{"amount":5000,"currency":"USD"}}`,
	}
	handler.CreateAccount(ctx, createReq)

	// Get account
	getReq := events.APIGatewayProxyRequest{
		Path:           "/accounts/acc-get",
		PathParameters: map[string]string{"id": "acc-get"},
	}

	resp, err := handler.GetAccount(ctx, getReq)

	require.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)

	var acctResp dto.AccountResponse
	json.Unmarshal([]byte(resp.Body), &acctResp)
	assert.Equal(t, "acc-get", acctResp.ID)
	assert.Equal(t, "Carol", acctResp.Owner)
	assert.Equal(t, int64(5000), acctResp.Balance.Amount)
	assert.Equal(t, "USD", acctResp.Balance.Currency)
	assert.Equal(t, "active", acctResp.Status)
}

func TestAccountHandler_GetAccount_NotFound(t *testing.T) {
	handler := setupHandler()
	ctx := context.Background()

	req := events.APIGatewayProxyRequest{
		Path:           "/accounts/nonexistent",
		PathParameters: map[string]string{"id": "nonexistent"},
	}

	resp, err := handler.GetAccount(ctx, req)

	require.NoError(t, err)
	assert.Equal(t, 404, resp.StatusCode)

	var errResp dto.ErrorResponse
	json.Unmarshal([]byte(resp.Body), &errResp)
	assert.Equal(t, dto.CodeNotFound, errResp.Code)
}

func TestAccountHandler_Deposit_Success(t *testing.T) {
	handler := setupHandler()
	ctx := context.Background()

	// Create account
	createReq := events.APIGatewayProxyRequest{
		Body: `{"account_id":"acc-deposit","owner_name":"Dave","initial_deposit":{"amount":10000,"currency":"USD"}}`,
	}
	handler.CreateAccount(ctx, createReq)

	// Deposit
	depositReq := events.APIGatewayProxyRequest{
		Path:           "/accounts/acc-deposit/deposit",
		PathParameters: map[string]string{"id": "acc-deposit"},
		Body:           `{"amount":{"amount":5000,"currency":"USD"},"description":"Test deposit"}`,
	}

	resp, err := handler.Deposit(ctx, depositReq)

	require.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)

	var txResp dto.TransactionResponse
	json.Unmarshal([]byte(resp.Body), &txResp)
	assert.Equal(t, "Deposit successful", txResp.Message)
	assert.Equal(t, int64(15000), txResp.NewBalance.Amount) // 10000 + 5000
}

func TestAccountHandler_Deposit_AccountNotFound(t *testing.T) {
	handler := setupHandler()
	ctx := context.Background()

	depositReq := events.APIGatewayProxyRequest{
		Path:           "/accounts/nonexistent/deposit",
		PathParameters: map[string]string{"id": "nonexistent"},
		Body:           `{"amount":{"amount":5000,"currency":"USD"}}`,
	}

	resp, err := handler.Deposit(ctx, depositReq)

	require.NoError(t, err)
	assert.Equal(t, 404, resp.StatusCode)
}

func TestAccountHandler_Withdraw_Success(t *testing.T) {
	handler := setupHandler()
	ctx := context.Background()

	// Create account with $100
	createReq := events.APIGatewayProxyRequest{
		Body: `{"account_id":"acc-withdraw","owner_name":"Eve","initial_deposit":{"amount":10000,"currency":"USD"}}`,
	}
	handler.CreateAccount(ctx, createReq)

	// Withdraw $30
	withdrawReq := events.APIGatewayProxyRequest{
		Path:           "/accounts/acc-withdraw/withdraw",
		PathParameters: map[string]string{"id": "acc-withdraw"},
		Body:           `{"amount":{"amount":3000,"currency":"USD"}}`,
	}

	resp, err := handler.Withdraw(ctx, withdrawReq)

	require.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)

	var txResp dto.TransactionResponse
	json.Unmarshal([]byte(resp.Body), &txResp)
	assert.Equal(t, "Withdrawal successful", txResp.Message)
	assert.Equal(t, int64(7000), txResp.NewBalance.Amount) // 10000 - 3000
}

func TestAccountHandler_Withdraw_InsufficientFunds(t *testing.T) {
	handler := setupHandler()
	ctx := context.Background()

	// Create account with $50
	createReq := events.APIGatewayProxyRequest{
		Body: `{"account_id":"acc-poor","owner_name":"Frank","initial_deposit":{"amount":5000,"currency":"USD"}}`,
	}
	handler.CreateAccount(ctx, createReq)

	// Try to withdraw $100
	withdrawReq := events.APIGatewayProxyRequest{
		Path:           "/accounts/acc-poor/withdraw",
		PathParameters: map[string]string{"id": "acc-poor"},
		Body:           `{"amount":{"amount":10000,"currency":"USD"}}`,
	}

	resp, err := handler.Withdraw(ctx, withdrawReq)

	require.NoError(t, err)
	assert.Equal(t, 422, resp.StatusCode) // Business rule violation

	var errResp dto.ErrorResponse
	json.Unmarshal([]byte(resp.Body), &errResp)
	assert.Equal(t, dto.CodeBusinessRuleViolation, errResp.Code)
}

func TestAccountHandler_Withdraw_InvalidJSON(t *testing.T) {
	handler := setupHandler()
	ctx := context.Background()

	withdrawReq := events.APIGatewayProxyRequest{
		Path:           "/accounts/acc-test/withdraw",
		PathParameters: map[string]string{"id": "acc-test"},
		Body:           `not json`,
	}

	resp, err := handler.Withdraw(ctx, withdrawReq)

	require.NoError(t, err)
	assert.Equal(t, 400, resp.StatusCode)

	var errResp dto.ErrorResponse
	json.Unmarshal([]byte(resp.Body), &errResp)
	assert.Equal(t, dto.CodeInvalidJSON, errResp.Code)
}

func TestAccountHandler_FullLifecycle(t *testing.T) {
	handler := setupHandler()
	ctx := context.Background()

	// Create account
	createResp, _ := handler.CreateAccount(ctx, events.APIGatewayProxyRequest{
		Body: `{"account_id":"acc-lifecycle","owner_name":"Grace","initial_deposit":{"amount":10000,"currency":"USD"}}`,
	})
	assert.Equal(t, 201, createResp.StatusCode)

	// Deposit
	depositResp, _ := handler.Deposit(ctx, events.APIGatewayProxyRequest{
		Path:           "/accounts/acc-lifecycle/deposit",
		PathParameters: map[string]string{"id": "acc-lifecycle"},
		Body:           `{"amount":{"amount":5000,"currency":"USD"}}`,
	})
	assert.Equal(t, 200, depositResp.StatusCode)

	// Withdraw
	withdrawResp, _ := handler.Withdraw(ctx, events.APIGatewayProxyRequest{
		Path:           "/accounts/acc-lifecycle/withdraw",
		PathParameters: map[string]string{"id": "acc-lifecycle"},
		Body:           `{"amount":{"amount":3000,"currency":"USD"}}`,
	})
	assert.Equal(t, 200, withdrawResp.StatusCode)

	// Get account and verify final balance
	getResp, _ := handler.GetAccount(ctx, events.APIGatewayProxyRequest{
		Path:           "/accounts/acc-lifecycle",
		PathParameters: map[string]string{"id": "acc-lifecycle"},
	})
	assert.Equal(t, 200, getResp.StatusCode)

	var acct dto.AccountResponse
	json.Unmarshal([]byte(getResp.Body), &acct)
	assert.Equal(t, int64(12000), acct.Balance.Amount) // 10000 + 5000 - 3000
	assert.Equal(t, 3, acct.Version)                   // 3 events
}

func TestAccountHandler_GetAccountBalance_Success(t *testing.T) {
	handler, accountRepo := setupHandlerWithRepo()
	ctx := context.Background()

	// Simulate a projection in the read model
	accountRepo.Save(ctx, &projections.Account{
		AccountID:    "acc-balance",
		Owner:        "Alice",
		BalanceCents: 15000,
		Currency:     "USD",
		Status:       "active",
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
		Version:      3,
	})

	req := events.APIGatewayProxyRequest{
		Path:           "/accounts/acc-balance/balance",
		PathParameters: map[string]string{"id": "acc-balance"},
	}

	resp, err := handler.GetAccountBalance(ctx, req)

	require.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)

	var balanceResp dto.BalanceResponse
	json.Unmarshal([]byte(resp.Body), &balanceResp)
	assert.Equal(t, "acc-balance", balanceResp.AccountID)
	assert.Equal(t, int64(15000), balanceResp.Balance.Amount)
	assert.Equal(t, "USD", balanceResp.Balance.Currency)
	assert.Equal(t, 3, balanceResp.Version)
}

func TestAccountHandler_GetAccountBalance_NotFound(t *testing.T) {
	handler := setupHandler()
	ctx := context.Background()

	req := events.APIGatewayProxyRequest{
		Path:           "/accounts/nonexistent/balance",
		PathParameters: map[string]string{"id": "nonexistent"},
	}

	resp, err := handler.GetAccountBalance(ctx, req)

	require.NoError(t, err)
	assert.Equal(t, 404, resp.StatusCode)

	var errResp dto.ErrorResponse
	json.Unmarshal([]byte(resp.Body), &errResp)
	assert.Equal(t, dto.CodeNotFound, errResp.Code)
}
