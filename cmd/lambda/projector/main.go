package main

import (
	"context"
	"log"
	"os"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"

	dynamodbstore "github.com/YoussefSanad/eventsourcingfinance/internal/infrastructure/dynamodb"
	"github.com/YoussefSanad/eventsourcingfinance/internal/infrastructure/serialization"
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

	// Get table name from environment
	tableName := os.Getenv("ACCOUNTS_TABLE")
	if tableName == "" {
		tableName = "Accounts"
	}

	// Initialize repository and serializer
	repo := dynamodbstore.NewAccountRepository(client, tableName)
	serializer := serialization.NewEventSerializer()

	handler = NewHandler(repo, serializer)
}

func main() {
	lambda.Start(handler.Handle)
}
