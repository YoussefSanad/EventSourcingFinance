package main

import (
	"context"
	"log"
	"os"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/sfn"

	"github.com/YoussefSanad/eventsourcingfinance/cmd/lambda/api/handlers"
	"github.com/YoussefSanad/eventsourcingfinance/internal/application"
	dynamodbstore "github.com/YoussefSanad/eventsourcingfinance/internal/infrastructure/dynamodb"
)

var handler *Handler

func init() {
	// Initialize AWS config
	cfg, err := config.LoadDefaultConfig(context.Background())
	if err != nil {
		log.Fatalf("Failed to load AWS config: %v", err)
	}

	// Create DynamoDB client
	client := dynamodb.NewFromConfig(cfg)

	// Get table names from environment
	eventStoreTable := os.Getenv("EVENT_STORE_TABLE")
	if eventStoreTable == "" {
		eventStoreTable = "EventStore"
	}

	accountsTable := os.Getenv("ACCOUNTS_TABLE")
	if accountsTable == "" {
		accountsTable = "Accounts"
	}

	// Initialize event store and services
	eventStore := dynamodbstore.NewDynamoDBEventStore(client, eventStoreTable)
	accountService := application.NewAccountService(eventStore)
	transferService := application.NewTransferService(eventStore, accountService)

	// Initialize account repository for projections (read model)
	accountRepo := dynamodbstore.NewAccountRepository(client, accountsTable)

	// Initialize Step Functions client for onboarding workflow
	sfnClient := sfn.NewFromConfig(cfg)
	stateMachineArn := os.Getenv("ONBOARDING_STATE_MACHINE_ARN")
	onboardingHandler := handlers.NewOnboardingHandler(sfnClient, stateMachineArn)

	handler = NewHandler(accountService, transferService, accountRepo, onboardingHandler)
}

func main() {
	lambda.Start(handler.Handle)
}
