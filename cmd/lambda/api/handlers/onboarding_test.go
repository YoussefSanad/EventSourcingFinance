package handlers_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-sdk-go-v2/service/sfn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/YoussefSanad/eventsourcingfinance/cmd/lambda/api/dto"
	"github.com/YoussefSanad/eventsourcingfinance/cmd/lambda/api/handlers"
)

// mockSFNStarter captures StartExecution calls without hitting AWS.
type mockSFNStarter struct {
	err          error
	capturedName string
	capturedInput string
}

func (m *mockSFNStarter) StartExecution(_ context.Context, params *sfn.StartExecutionInput, _ ...func(*sfn.Options)) (*sfn.StartExecutionOutput, error) {
	if params.Name != nil {
		m.capturedName = *params.Name
	}
	if params.Input != nil {
		m.capturedInput = *params.Input
	}
	if m.err != nil {
		return nil, m.err
	}
	return &sfn.StartExecutionOutput{}, nil
}

func setupOnboardingHandler(sfnErr error) (*handlers.OnboardingHandler, *mockSFNStarter) {
	mock := &mockSFNStarter{err: sfnErr}
	h := handlers.NewOnboardingHandler(mock, "arn:aws:states:us-east-1:123:stateMachine:test")
	return h, mock
}

func TestOnboardingHandler_StartOnboarding_Success(t *testing.T) {
	h, mock := setupOnboardingHandler(nil)
	ctx := context.Background()

	req := events.APIGatewayProxyRequest{
		HTTPMethod: "POST",
		Path:       "/onboarding",
		Body:       `{"email":"alice@example.com","name":"Alice"}`,
	}

	resp, err := h.StartOnboarding(ctx, req)

	require.NoError(t, err)
	assert.Equal(t, http.StatusAccepted, resp.StatusCode)

	// Response body contains user_id and message
	var body map[string]string
	require.NoError(t, json.Unmarshal([]byte(resp.Body), &body))
	assert.NotEmpty(t, body["user_id"])
	assert.Equal(t, "Verification email sent. Please check your inbox.", body["message"])

	// Step Functions was called with the right input
	assert.Contains(t, mock.capturedName, "onboarding-")
	var sfnInput map[string]string
	require.NoError(t, json.Unmarshal([]byte(mock.capturedInput), &sfnInput))
	assert.Equal(t, "alice@example.com", sfnInput["email"])
	assert.Equal(t, "Alice", sfnInput["name"])
	assert.NotEmpty(t, sfnInput["user_id"])
}

func TestOnboardingHandler_StartOnboarding_MissingEmail(t *testing.T) {
	h, _ := setupOnboardingHandler(nil)
	ctx := context.Background()

	req := events.APIGatewayProxyRequest{
		Body: `{"name":"Alice"}`,
	}

	resp, err := h.StartOnboarding(ctx, req)

	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	var errResp dto.ErrorResponse
	require.NoError(t, json.Unmarshal([]byte(resp.Body), &errResp))
	assert.Equal(t, dto.CodeValidationError, errResp.Code)
}

func TestOnboardingHandler_StartOnboarding_MissingName(t *testing.T) {
	h, _ := setupOnboardingHandler(nil)
	ctx := context.Background()

	req := events.APIGatewayProxyRequest{
		Body: `{"email":"alice@example.com"}`,
	}

	resp, err := h.StartOnboarding(ctx, req)

	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	var errResp dto.ErrorResponse
	require.NoError(t, json.Unmarshal([]byte(resp.Body), &errResp))
	assert.Equal(t, dto.CodeValidationError, errResp.Code)
}

func TestOnboardingHandler_StartOnboarding_InvalidJSON(t *testing.T) {
	h, _ := setupOnboardingHandler(nil)
	ctx := context.Background()

	req := events.APIGatewayProxyRequest{
		Body: `not json`,
	}

	resp, err := h.StartOnboarding(ctx, req)

	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	var errResp dto.ErrorResponse
	require.NoError(t, json.Unmarshal([]byte(resp.Body), &errResp))
	assert.Equal(t, dto.CodeInvalidJSON, errResp.Code)
}

func TestOnboardingHandler_StartOnboarding_SFNFailure(t *testing.T) {
	h, _ := setupOnboardingHandler(errors.New("sfn unavailable"))
	ctx := context.Background()

	req := events.APIGatewayProxyRequest{
		Body: `{"email":"alice@example.com","name":"Alice"}`,
	}

	resp, err := h.StartOnboarding(ctx, req)

	require.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)

	var errResp dto.ErrorResponse
	require.NoError(t, json.Unmarshal([]byte(resp.Body), &errResp))
	assert.Equal(t, dto.CodeInternalError, errResp.Code)
}