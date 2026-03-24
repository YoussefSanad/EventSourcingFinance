package dynamodb

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	"github.com/YoussefSanad/eventsourcingfinance/internal/projections"
)

// AccountRepository implements projections.AccountRepository using DynamoDB.
type AccountRepository struct {
	client    *dynamodb.Client
	tableName string
}

// NewAccountRepository creates a new DynamoDB-backed account repository.
func NewAccountRepository(client *dynamodb.Client, tableName string) *AccountRepository {
	return &AccountRepository{
		client:    client,
		tableName: tableName,
	}
}

// accountRecord represents an account stored in DynamoDB.
type accountRecord struct {
	PK           string `dynamodbav:"PK"`
	SK           string `dynamodbav:"SK"`
	AccountID    string `dynamodbav:"AccountID"`
	Owner        string `dynamodbav:"Owner"`
	BalanceCents int64  `dynamodbav:"BalanceCents"`
	Currency     string `dynamodbav:"Currency"`
	Status       string `dynamodbav:"Status"`
	CreatedAt    string `dynamodbav:"CreatedAt"`
	UpdatedAt    string `dynamodbav:"UpdatedAt"`
	Version      int    `dynamodbav:"Version"`
}

// Get retrieves the current projection for an account.
func (r *AccountRepository) Get(ctx context.Context, accountID string) (*projections.Account, error) {
	result, err := r.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(r.tableName),
		Key: map[string]types.AttributeValue{
			"PK": &types.AttributeValueMemberS{Value: accountID},
			"SK": &types.AttributeValueMemberS{Value: "PROFILE"},
		},
	})
	if err != nil {
		return nil, err
	}

	if result.Item == nil {
		return nil, projections.ErrAccountNotFound
	}

	var record accountRecord
	if err := attributevalue.UnmarshalMap(result.Item, &record); err != nil {
		return nil, err
	}

	createdAt, _ := time.Parse(time.RFC3339, record.CreatedAt)
	updatedAt, _ := time.Parse(time.RFC3339, record.UpdatedAt)

	return &projections.Account{
		AccountID:    record.AccountID,
		Owner:        record.Owner,
		BalanceCents: record.BalanceCents,
		Currency:     record.Currency,
		Status:       record.Status,
		CreatedAt:    createdAt,
		UpdatedAt:    updatedAt,
		Version:      record.Version,
	}, nil
}

// Save persists the projection with idempotency check.
// Only saves if the new version is greater than the stored version.
func (r *AccountRepository) Save(ctx context.Context, account *projections.Account) error {
	record := accountRecord{
		PK:           account.AccountID,
		SK:           "PROFILE",
		AccountID:    account.AccountID,
		Owner:        account.Owner,
		BalanceCents: account.BalanceCents,
		Currency:     account.Currency,
		Status:       account.Status,
		CreatedAt:    account.CreatedAt.Format(time.RFC3339),
		UpdatedAt:    account.UpdatedAt.Format(time.RFC3339),
		Version:      account.Version,
	}

	item, err := attributevalue.MarshalMap(record)
	if err != nil {
		return err
	}

	// Conditional write: only succeed if version is newer or item doesn't exist
	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName:           aws.String(r.tableName),
		Item:                item,
		ConditionExpression: aws.String("attribute_not_exists(Version) OR Version < :v"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":v": &types.AttributeValueMemberN{Value: strconv.Itoa(account.Version)},
		},
	})

	if err != nil {
		var condErr *types.ConditionalCheckFailedException
		if errors.As(err, &condErr) {
			return projections.ErrStaleVersion
		}
		return err
	}

	return nil
}
