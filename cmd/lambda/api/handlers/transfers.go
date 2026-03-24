package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/aws/aws-lambda-go/events"
	"github.com/google/uuid"

	"github.com/YoussefSanad/eventsourcingfinance/cmd/lambda/api/dto"
	"github.com/YoussefSanad/eventsourcingfinance/internal/application"
)

// TransferHandler handles transfer-related API requests.
type TransferHandler struct {
	service *application.TransferService
}

// NewTransferHandler creates a new TransferHandler.
func NewTransferHandler(service *application.TransferService) *TransferHandler {
	return &TransferHandler{
		service: service,
	}
}

// InitiateTransfer handles POST /transfers.
func (h *TransferHandler) InitiateTransfer(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	var transferReq dto.InitiateTransferRequest
	if err := json.Unmarshal([]byte(req.Body), &transferReq); err != nil {
		return JSONResponse(http.StatusBadRequest, dto.ErrorResponse{
			Error: "Invalid request body",
			Code:  dto.CodeInvalidJSON,
		})
	}

	// Generate transfer ID if not provided
	if transferReq.TransferID == "" {
		transferReq.TransferID = "xfer-" + uuid.New().String()[:8]
	}

	cmd, err := transferReq.ToCommand()
	if err != nil {
		return JSONResponse(http.StatusBadRequest, dto.ErrorResponse{
			Error: err.Error(),
			Code:  dto.CodeValidationError,
		})
	}

	xfer, err := h.service.InitiateTransfer(ctx, cmd)
	if err != nil {
		statusCode, errResp := dto.MapErrorToHTTPStatus(err)
		return JSONResponse(statusCode, errResp)
	}

	// Return status based on transfer outcome
	statusCode := http.StatusCreated
	message := "Transfer initiated successfully"
	if xfer.Status() == "completed" {
		message = "Transfer completed successfully"
	} else if xfer.Status() == "failed" || xfer.Status() == "compensated" {
		statusCode = http.StatusUnprocessableEntity
		message = "Transfer failed: " + xfer.FailureReason()
	}

	return JSONResponse(statusCode, dto.InitiateTransferResponse{
		TransferID: xfer.ID(),
		Status:     string(xfer.Status()),
		Message:    message,
	})
}

// GetTransfer handles GET /transfers/{id}.
func (h *TransferHandler) GetTransfer(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	transferID := extractTransferIDFromPath(req)

	xfer, err := h.service.GetTransfer(ctx, transferID)
	if err != nil {
		statusCode, errResp := dto.MapErrorToHTTPStatus(err)
		return JSONResponse(statusCode, errResp)
	}

	return JSONResponse(http.StatusOK, dto.NewTransferResponse(xfer))
}

// extractTransferIDFromPath extracts the transfer ID from the request path.
func extractTransferIDFromPath(req events.APIGatewayProxyRequest) string {
	// Try path parameters first (API Gateway sets this)
	if id, ok := req.PathParameters["id"]; ok && id != "" {
		return id
	}

	// Fallback to parsing from path: /transfers/{id}
	parts := strings.Split(strings.Trim(req.Path, "/"), "/")
	if len(parts) >= 2 {
		return parts[1] // transfers/{id}
	}
	return ""
}
