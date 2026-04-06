package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"

	"github.com/YoussefSanad/eventsourcingfinance/cmd/lambda/onboarding/tasks"
	"github.com/YoussefSanad/eventsourcingfinance/internal/application"
	dynamodbstore "github.com/YoussefSanad/eventsourcingfinance/internal/infrastructure/dynamodb"
	"github.com/YoussefSanad/eventsourcingfinance/internal/infrastructure/email"
)

var (
	userService *application.UserService
	emailSender email.EmailSender
)

func init() {
	cfg, err := config.LoadDefaultConfig(context.Background())
	if err != nil {
		log.Fatalf("Failed to load AWS config: %v", err)
	}

	client := dynamodb.NewFromConfig(cfg)

	eventStoreTable := os.Getenv("EVENT_STORE_TABLE")
	if eventStoreTable == "" {
		eventStoreTable = "EventStore"
	}

	eventStore := dynamodbstore.NewDynamoDBEventStore(client, eventStoreTable)
	accountService := application.NewAccountService(eventStore)
	userService = application.NewUserService(eventStore, accountService)

	// Wire email sender — mock for local/test, SES for real deployments.
	if os.Getenv("EMAIL_PROVIDER") == "mock" {
		emailSender = email.NewMockEmailSender()
	} else {
		fromEmail := os.Getenv("FROM_EMAIL")
		if fromEmail == "" {
			log.Fatal("FROM_EMAIL env var is required when EMAIL_PROVIDER=ses")
		}
		emailSender = email.NewSESEmailSender(cfg, fromEmail)
	}
}

func handle(ctx context.Context, in tasks.Input) (tasks.Output, error) {
	switch in.Task {
	case "register":
		return tasks.Register(ctx, userService, in)
	case "send_email":
		return tasks.SendEmail(ctx, userService, emailSender, in)
	case "verify":
		return tasks.Verify(ctx, userService, in)
	case "activate":
		return tasks.Activate(ctx, userService, in)
	case "expire":
		return tasks.Expire(ctx, userService, in)
	default:
		return tasks.Output{}, fmt.Errorf("unknown task: %q", in.Task)
	}
}

func main() {
	lambda.Start(handle)
}