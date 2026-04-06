package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sfn"
	"github.com/google/uuid"

	"github.com/YoussefSanad/eventsourcingfinance/cmd/lambda/api/dto"
	"github.com/YoussefSanad/eventsourcingfinance/internal/domain/user"
)

// SFNStarter is the subset of the SFN API used by OnboardingHandler.
// Using an interface allows injecting a mock in tests.
type SFNStarter interface {
	StartExecution(ctx context.Context, params *sfn.StartExecutionInput, optFns ...func(*sfn.Options)) (*sfn.StartExecutionOutput, error)
}

// OnboardingHandler handles onboarding-related API requests.
type OnboardingHandler struct {
	sfnClient       SFNStarter
	stateMachineArn string
}

func NewOnboardingHandler(sfnClient SFNStarter, stateMachineArn string) *OnboardingHandler {
	return &OnboardingHandler{sfnClient: sfnClient, stateMachineArn: stateMachineArn}
}

type startOnboardingRequest struct {
	Email string `json:"email"`
	Name  string `json:"name"`
}

type startOnboardingResponse struct {
	UserID  string `json:"user_id"`
	Message string `json:"message"`
}

// StartOnboarding handles POST /onboarding.
// Validates the request and starts a Step Functions execution.
// Returns 202 immediately — the workflow runs asynchronously.
func (h *OnboardingHandler) StartOnboarding(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	var body startOnboardingRequest
	if err := json.Unmarshal([]byte(req.Body), &body); err != nil {
		return JSONResponse(http.StatusBadRequest, dto.ErrorResponse{
			Error: "Invalid request body",
			Code:  dto.CodeInvalidJSON,
		})
	}

	// Validate using domain rules
	userID := uuid.New().String()
	if err := (user.RegisterUser{UserID: userID, Email: body.Email, Name: body.Name}).Validate(); err != nil {
		return JSONResponse(http.StatusBadRequest, dto.ErrorResponse{
			Error: err.Error(),
			Code:  dto.CodeValidationError,
		})
	}

	// Build the initial Step Functions input
	input, err := json.Marshal(map[string]string{
		"user_id": userID,
		"email":   body.Email,
		"name":    body.Name,
	})
	if err != nil {
		return JSONResponse(http.StatusInternalServerError, dto.ErrorResponse{
			Error: "Internal server error",
			Code:  dto.CodeInternalError,
		})
	}

	// Start the onboarding workflow — returns immediately
	_, err = h.sfnClient.StartExecution(ctx, &sfn.StartExecutionInput{
		StateMachineArn: aws.String(h.stateMachineArn),
		Name:            aws.String(fmt.Sprintf("onboarding-%s", userID)),
		Input:           aws.String(string(input)),
	})
	if err != nil {
		return JSONResponse(http.StatusInternalServerError, dto.ErrorResponse{
			Error: "Failed to start onboarding",
			Code:  dto.CodeInternalError,
		})
	}

	return JSONResponse(http.StatusAccepted, startOnboardingResponse{
		UserID:  userID,
		Message: "Verification email sent. Please check your inbox.",
	})
}