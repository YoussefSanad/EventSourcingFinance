package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/sfn"

	"github.com/YoussefSanad/eventsourcingfinance/internal/application"
	dynamodbstore "github.com/YoussefSanad/eventsourcingfinance/internal/infrastructure/dynamodb"
)

var (
	userService *application.UserService
	sfnClient   *sfn.Client
)

func init() {
	cfg, err := config.LoadDefaultConfig(context.Background())
	if err != nil {
		log.Fatalf("Failed to load AWS config: %v", err)
	}

	client := dynamodb.NewFromConfig(cfg)
	sfnClient = sfn.NewFromConfig(cfg)

	eventStoreTable := os.Getenv("EVENT_STORE_TABLE")
	if eventStoreTable == "" {
		eventStoreTable = "EventStore"
	}

	eventStore := dynamodbstore.NewDynamoDBEventStore(client, eventStoreTable)
	accountService := application.NewAccountService(eventStore)
	userService = application.NewUserService(eventStore, accountService)
}

type verifyOutput struct {
	UserID string `json:"user_id"`
}

func handle(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	token := req.QueryStringParameters["token"]
	userID := req.QueryStringParameters["user_id"]

	if token == "" || userID == "" {
		return events.APIGatewayProxyResponse{
			StatusCode: http.StatusBadRequest,
			Body:       `{"error":"missing token or user_id"}`,
		}, nil
	}

	// Mark email as verified in the domain
	if err := userService.VerifyEmail(ctx, userID); err != nil {
		log.Printf("VerifyEmail failed for user %s: %v", userID, err)
		return events.APIGatewayProxyResponse{
			StatusCode: http.StatusInternalServerError,
			Body:       `{"error":"verification failed"}`,
		}, nil
	}

	// Resume the Step Functions execution — this unblocks WaitForVerification
	output, _ := json.Marshal(verifyOutput{UserID: userID})
	if _, err := sfnClient.SendTaskSuccess(ctx, &sfn.SendTaskSuccessInput{
		TaskToken: aws.String(token),
		Output:    aws.String(string(output)),
	}); err != nil {
		log.Printf("SendTaskSuccess failed: %v", err)
		return events.APIGatewayProxyResponse{
			StatusCode: http.StatusInternalServerError,
			Body:       `{"error":"failed to resume workflow"}`,
		}, nil
	}

	return events.APIGatewayProxyResponse{
		StatusCode: http.StatusOK,
		Body:       `{"message":"Email verified successfully. Your account is being activated."}`,
		Headers:    map[string]string{"Content-Type": "application/json"},
	}, nil
}

func main() {
	lambda.Start(handle)
}