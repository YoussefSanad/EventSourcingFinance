package handlers_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/aws/aws-lambda-go/events"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/YoussefSanad/eventsourcingfinance/cmd/lambda/api/dto"
	"github.com/YoussefSanad/eventsourcingfinance/cmd/lambda/api/handlers"
	"github.com/YoussefSanad/eventsourcingfinance/internal/application"
	"github.com/YoussefSanad/eventsourcingfinance/internal/domain/account"
	"github.com/YoussefSanad/eventsourcingfinance/internal/domain/shared"
	"github.com/YoussefSanad/eventsourcingfinance/internal/eventstore"
)

func setupTransferHandler() (*handlers.TransferHandler, *application.AccountService) {
	store := eventstore.NewInMemoryEventStore()
	accountService := application.NewAccountService(store)
	transferService := application.NewTransferService(store, accountService)
	return handlers.NewTransferHandler(transferService), accountService
}

func createTestAccount(ctx context.Context, accountService *application.AccountService, accountID, ownerName string, balanceCents int64) error {
	cmd := account.CreateAccount{
		AccountID:      accountID,
		OwnerName:      ownerName,
		InitialDeposit: shared.MustNewMoney(balanceCents, shared.USD),
	}
	return accountService.CreateAccount(ctx, cmd)
}

func TestTransferHandler_InitiateTransfer_Success(t *testing.T) {
	handler, accountService := setupTransferHandler()
	ctx := context.Background()

	// Create source and destination accounts
	require.NoError(t, createTestAccount(ctx, accountService, "acc-source", "Alice", 10000))
	require.NoError(t, createTestAccount(ctx, accountService, "acc-dest", "Bob", 5000))

	req := events.APIGatewayProxyRequest{
		Body: `{
			"transfer_id": "xfer-test",
			"source_account_id": "acc-source",
			"destination_account_id": "acc-dest",
			"amount": {"amount": 3000, "currency": "USD"},
			"description": "Test transfer"
		}`,
	}

	resp, err := handler.InitiateTransfer(ctx, req)

	require.NoError(t, err)
	assert.Equal(t, 201, resp.StatusCode)

	var transferResp dto.InitiateTransferResponse
	err = json.Unmarshal([]byte(resp.Body), &transferResp)
	require.NoError(t, err)
	assert.Equal(t, "xfer-test", transferResp.TransferID)
	assert.Equal(t, "completed", transferResp.Status)
	assert.Contains(t, transferResp.Message, "completed successfully")
}

func TestTransferHandler_InitiateTransfer_GeneratesTransferID(t *testing.T) {
	handler, accountService := setupTransferHandler()
	ctx := context.Background()

	require.NoError(t, createTestAccount(ctx, accountService, "acc-src2", "Alice", 10000))
	require.NoError(t, createTestAccount(ctx, accountService, "acc-dst2", "Bob", 5000))

	req := events.APIGatewayProxyRequest{
		Body: `{
			"source_account_id": "acc-src2",
			"destination_account_id": "acc-dst2",
			"amount": {"amount": 1000, "currency": "USD"}
		}`,
	}

	resp, err := handler.InitiateTransfer(ctx, req)

	require.NoError(t, err)
	assert.Equal(t, 201, resp.StatusCode)

	var transferResp dto.InitiateTransferResponse
	json.Unmarshal([]byte(resp.Body), &transferResp)
	assert.True(t, len(transferResp.TransferID) > 0)
	assert.Contains(t, transferResp.TransferID, "xfer-")
}

func TestTransferHandler_InitiateTransfer_InvalidJSON(t *testing.T) {
	handler, _ := setupTransferHandler()
	ctx := context.Background()

	req := events.APIGatewayProxyRequest{
		Body: `{"invalid json`,
	}

	resp, err := handler.InitiateTransfer(ctx, req)

	require.NoError(t, err)
	assert.Equal(t, 400, resp.StatusCode)

	var errResp dto.ErrorResponse
	json.Unmarshal([]byte(resp.Body), &errResp)
	assert.Equal(t, dto.CodeInvalidJSON, errResp.Code)
}

func TestTransferHandler_InitiateTransfer_SourceAccountNotFound(t *testing.T) {
	handler, accountService := setupTransferHandler()
	ctx := context.Background()

	// Only create destination account
	require.NoError(t, createTestAccount(ctx, accountService, "acc-dest-only", "Bob", 5000))

	req := events.APIGatewayProxyRequest{
		Body: `{
			"transfer_id": "xfer-notfound",
			"source_account_id": "nonexistent",
			"destination_account_id": "acc-dest-only",
			"amount": {"amount": 1000, "currency": "USD"}
		}`,
	}

	resp, err := handler.InitiateTransfer(ctx, req)

	require.NoError(t, err)
	assert.Equal(t, 404, resp.StatusCode)

	var errResp dto.ErrorResponse
	json.Unmarshal([]byte(resp.Body), &errResp)
	assert.Equal(t, dto.CodeNotFound, errResp.Code)
}

func TestTransferHandler_InitiateTransfer_InsufficientFunds(t *testing.T) {
	handler, accountService := setupTransferHandler()
	ctx := context.Background()

	// Create accounts - source has less than transfer amount
	require.NoError(t, createTestAccount(ctx, accountService, "acc-poor-src", "Alice", 1000))
	require.NoError(t, createTestAccount(ctx, accountService, "acc-rich-dst", "Bob", 50000))

	req := events.APIGatewayProxyRequest{
		Body: `{
			"transfer_id": "xfer-insufficient",
			"source_account_id": "acc-poor-src",
			"destination_account_id": "acc-rich-dst",
			"amount": {"amount": 5000, "currency": "USD"}
		}`,
	}

	resp, err := handler.InitiateTransfer(ctx, req)

	require.NoError(t, err)
	// Transfer fails with 422 (business rule violation) because of insufficient funds
	assert.Equal(t, 422, resp.StatusCode)

	var errResp dto.ErrorResponse
	json.Unmarshal([]byte(resp.Body), &errResp)
	assert.Equal(t, dto.CodeBusinessRuleViolation, errResp.Code)
	assert.Contains(t, errResp.Error, "insufficient funds")
}

func TestTransferHandler_InitiateTransfer_SameSourceAndDest(t *testing.T) {
	handler, accountService := setupTransferHandler()
	ctx := context.Background()

	require.NoError(t, createTestAccount(ctx, accountService, "acc-same", "Alice", 10000))

	req := events.APIGatewayProxyRequest{
		Body: `{
			"transfer_id": "xfer-same",
			"source_account_id": "acc-same",
			"destination_account_id": "acc-same",
			"amount": {"amount": 1000, "currency": "USD"}
		}`,
	}

	resp, err := handler.InitiateTransfer(ctx, req)

	require.NoError(t, err)
	assert.Equal(t, 400, resp.StatusCode)

	var errResp dto.ErrorResponse
	json.Unmarshal([]byte(resp.Body), &errResp)
	assert.Equal(t, dto.CodeValidationError, errResp.Code)
}

func TestTransferHandler_GetTransfer_Success(t *testing.T) {
	handler, accountService := setupTransferHandler()
	ctx := context.Background()

	// Create accounts and complete a transfer
	require.NoError(t, createTestAccount(ctx, accountService, "acc-get-src", "Alice", 10000))
	require.NoError(t, createTestAccount(ctx, accountService, "acc-get-dst", "Bob", 5000))

	// Initiate transfer
	initiateReq := events.APIGatewayProxyRequest{
		Body: `{
			"transfer_id": "xfer-get",
			"source_account_id": "acc-get-src",
			"destination_account_id": "acc-get-dst",
			"amount": {"amount": 2000, "currency": "USD"},
			"description": "Get transfer test"
		}`,
	}
	handler.InitiateTransfer(ctx, initiateReq)

	// Get transfer
	getReq := events.APIGatewayProxyRequest{
		Path:           "/transfers/xfer-get",
		PathParameters: map[string]string{"id": "xfer-get"},
	}

	resp, err := handler.GetTransfer(ctx, getReq)

	require.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)

	var transferResp dto.TransferResponse
	json.Unmarshal([]byte(resp.Body), &transferResp)
	assert.Equal(t, "xfer-get", transferResp.TransferID)
	assert.Equal(t, "acc-get-src", transferResp.SourceAccountID)
	assert.Equal(t, "acc-get-dst", transferResp.DestinationAccountID)
	assert.Equal(t, int64(2000), transferResp.Amount.Amount)
	assert.Equal(t, "USD", transferResp.Amount.Currency)
	assert.Equal(t, "completed", transferResp.Status)
}

func TestTransferHandler_GetTransfer_NotFound(t *testing.T) {
	handler, _ := setupTransferHandler()
	ctx := context.Background()

	req := events.APIGatewayProxyRequest{
		Path:           "/transfers/nonexistent",
		PathParameters: map[string]string{"id": "nonexistent"},
	}

	resp, err := handler.GetTransfer(ctx, req)

	require.NoError(t, err)
	assert.Equal(t, 404, resp.StatusCode)

	var errResp dto.ErrorResponse
	json.Unmarshal([]byte(resp.Body), &errResp)
	assert.Equal(t, dto.CodeNotFound, errResp.Code)
}

func TestTransferHandler_FullLifecycle(t *testing.T) {
	handler, accountService := setupTransferHandler()
	ctx := context.Background()

	// Create accounts
	require.NoError(t, createTestAccount(ctx, accountService, "acc-lifecycle-src", "Alice", 10000))
	require.NoError(t, createTestAccount(ctx, accountService, "acc-lifecycle-dst", "Bob", 5000))

	// Initiate transfer
	initiateResp, err := handler.InitiateTransfer(ctx, events.APIGatewayProxyRequest{
		Body: `{
			"transfer_id": "xfer-lifecycle",
			"source_account_id": "acc-lifecycle-src",
			"destination_account_id": "acc-lifecycle-dst",
			"amount": {"amount": 3000, "currency": "USD"},
			"description": "Lifecycle test"
		}`,
	})
	require.NoError(t, err)
	assert.Equal(t, 201, initiateResp.StatusCode)

	// Get transfer to verify state
	getResp, err := handler.GetTransfer(ctx, events.APIGatewayProxyRequest{
		Path:           "/transfers/xfer-lifecycle",
		PathParameters: map[string]string{"id": "xfer-lifecycle"},
	})
	require.NoError(t, err)
	assert.Equal(t, 200, getResp.StatusCode)

	var transfer dto.TransferResponse
	json.Unmarshal([]byte(getResp.Body), &transfer)
	assert.Equal(t, "completed", transfer.Status)

	// Verify account balances
	srcAcct, _ := accountService.GetAccount(ctx, "acc-lifecycle-src")
	dstAcct, _ := accountService.GetAccount(ctx, "acc-lifecycle-dst")
	assert.Equal(t, int64(7000), srcAcct.Balance().Cents())  // 10000 - 3000
	assert.Equal(t, int64(8000), dstAcct.Balance().Cents())  // 5000 + 3000
}

func TestTransferHandler_Idempotency(t *testing.T) {
	handler, accountService := setupTransferHandler()
	ctx := context.Background()

	// Create accounts
	require.NoError(t, createTestAccount(ctx, accountService, "acc-idemp-src", "Alice", 10000))
	require.NoError(t, createTestAccount(ctx, accountService, "acc-idemp-dst", "Bob", 5000))

	req := events.APIGatewayProxyRequest{
		Body: `{
			"transfer_id": "xfer-idempotent",
			"source_account_id": "acc-idemp-src",
			"destination_account_id": "acc-idemp-dst",
			"amount": {"amount": 2000, "currency": "USD"}
		}`,
	}

	// First transfer
	resp1, err := handler.InitiateTransfer(ctx, req)
	require.NoError(t, err)
	assert.Equal(t, 201, resp1.StatusCode)

	// Second transfer with same ID - should be idempotent
	resp2, err := handler.InitiateTransfer(ctx, req)
	require.NoError(t, err)
	assert.Equal(t, 201, resp2.StatusCode)

	// Verify account balances - should only be debited once
	srcAcct, _ := accountService.GetAccount(ctx, "acc-idemp-src")
	assert.Equal(t, int64(8000), srcAcct.Balance().Cents()) // 10000 - 2000 (not 10000 - 4000)
}
