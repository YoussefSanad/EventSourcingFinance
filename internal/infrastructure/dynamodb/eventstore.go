// Package dynamodb provides a DynamoDB implementation of the EventStore interface.
package dynamodb

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/YoussefSanad/eventsourcingfinance/internal/eventstore"
	"github.com/YoussefSanad/eventsourcingfinance/internal/infrastructure/serialization"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

// DynamoDBEventStore implements eventstore.EventStore using DynamoDB.
type DynamoDBEventStore struct {
	client     *dynamodb.Client
	tableName  string
	serializer *serialization.EventSerializer
}

// NewDynamoDBEventStore creates a new DynamoDB-backed event store.
func NewDynamoDBEventStore(client *dynamodb.Client, tableName string) *DynamoDBEventStore {
	return &DynamoDBEventStore{
		client:     client,
		tableName:  tableName,
		serializer: serialization.NewEventSerializer(),
	}
}

// partitionKey generates the partition key for an aggregate.
// Format: "{AggregateType}#{AggregateID}"
func partitionKey(aggregateType, aggregateID string) string {
	return fmt.Sprintf("%s#%s", aggregateType, aggregateID)
}

// sortKey generates the sort key for an event version.
// Format: "v#{version}" with zero-padding for correct string sorting.
func sortKey(version int) string {
	return fmt.Sprintf("v#%010d", version)
}

// parseVersion extracts the version number from a sort key.
func parseVersion(sk string) (int, error) {
	if len(sk) < 3 {
		return 0, errors.New("invalid sort key format")
	}
	return strconv.Atoi(sk[2:]) // Skip "v#" prefix
}

// eventRecord represents a single event stored in DynamoDB.
type eventRecord struct {
	PK            string `dynamodbav:"PK"`
	SK            string `dynamodbav:"SK"`
	EventID       string `dynamodbav:"EventID"`
	EventType     string `dynamodbav:"EventType"`
	EventData     string `dynamodbav:"EventData"` // JSON-encoded event
	AggregateID   string `dynamodbav:"AggregateID"`
	AggregateType string `dynamodbav:"AggregateType"`
	Version       int    `dynamodbav:"Version"`
	Timestamp     int64  `dynamodbav:"Timestamp"`
}

// Append stores new events for an aggregate with optimistic concurrency control.
func (s *DynamoDBEventStore) Append(ctx context.Context, aggregateID, aggregateType string, events []interface{}, expectedVersion int) error {
	if len(events) == 0 {
		return nil
	}

	pk := partitionKey(aggregateType, aggregateID)

	// Get current version by counting existing events
	currentVersion, err := s.getCurrentVersion(ctx, pk)
	if err != nil {
		return fmt.Errorf("failed to get current version: %w", err)
	}

	// Check optimistic concurrency
	if expectedVersion == -1 {
		// Expecting new aggregate
		if currentVersion != 0 {
			return eventstore.ErrConcurrencyConflict
		}
	} else if expectedVersion != currentVersion {
		return eventstore.ErrConcurrencyConflict
	}

	// Write each event with conditional write to ensure no race conditions
	for i, event := range events {
		version := currentVersion + i + 1
		sk := sortKey(version)

		// Get event metadata
		eventID := ""
		eventType := "Unknown"
		if e, ok := event.(interface{ EventID() string }); ok {
			eventID = e.EventID()
		}
		if e, ok := event.(interface{ EventType() string }); ok {
			eventType = e.EventType()
		}

		// Serialize event data
		eventData, err := s.serializer.Serialize(event)
		if err != nil {
			return fmt.Errorf("failed to serialize event: %w", err)
		}

		record := eventRecord{
			PK:            pk,
			SK:            sk,
			EventID:       eventID,
			EventType:     eventType,
			EventData:     string(eventData),
			AggregateID:   aggregateID,
			AggregateType: aggregateType,
			Version:       version,
			Timestamp:     time.Now().UnixMilli(),
		}

		item, err := attributevalue.MarshalMap(record)
		if err != nil {
			return fmt.Errorf("failed to marshal event record: %w", err)
		}

		// Conditional write: only succeeds if this SK doesn't exist
		_, err = s.client.PutItem(ctx, &dynamodb.PutItemInput{
			TableName:           aws.String(s.tableName),
			Item:                item,
			ConditionExpression: aws.String("attribute_not_exists(SK)"),
		})
		if err != nil {
			var condErr *types.ConditionalCheckFailedException
			if errors.As(err, &condErr) {
				return eventstore.ErrConcurrencyConflict
			}
			return fmt.Errorf("failed to put event: %w", err)
		}
	}

	return nil
}

// Load retrieves all events for an aggregate in order.
func (s *DynamoDBEventStore) Load(ctx context.Context, aggregateID, aggregateType string) ([]eventstore.StoredEvent, error) {
	return s.LoadFrom(ctx, aggregateID, aggregateType, 0)
}

// LoadFrom retrieves events starting after a specific version.
func (s *DynamoDBEventStore) LoadFrom(ctx context.Context, aggregateID, aggregateType string, afterVersion int) ([]eventstore.StoredEvent, error) {
	pk := partitionKey(aggregateType, aggregateID)

	input := &dynamodb.QueryInput{
		TableName:              aws.String(s.tableName),
		KeyConditionExpression: aws.String("PK = :pk AND SK > :sk"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":pk": &types.AttributeValueMemberS{Value: pk},
			":sk": &types.AttributeValueMemberS{Value: sortKey(afterVersion)},
		},
		ScanIndexForward: aws.Bool(true), // Ascending order by SK
	}

	result, err := s.client.Query(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("failed to query events: %w", err)
	}

	if len(result.Items) == 0 && afterVersion == 0 {
		return nil, eventstore.ErrAggregateNotFound
	}

	events := make([]eventstore.StoredEvent, 0, len(result.Items))
	for _, item := range result.Items {
		var record eventRecord
		if err := attributevalue.UnmarshalMap(item, &record); err != nil {
			return nil, fmt.Errorf("failed to unmarshal event record: %w", err)
		}

		// Deserialize event data
		eventData, err := s.serializer.Deserialize([]byte(record.EventData), record.EventType)
		if err != nil {
			return nil, fmt.Errorf("failed to deserialize event %s: %w", record.EventID, err)
		}

		events = append(events, eventstore.StoredEvent{
			AggregateID:   record.AggregateID,
			AggregateType: record.AggregateType,
			EventType:     record.EventType,
			EventData:     eventData,
			Version:       record.Version,
			Timestamp:     time.UnixMilli(record.Timestamp),
		})
	}

	return events, nil
}

// getCurrentVersion returns the number of events for an aggregate.
func (s *DynamoDBEventStore) getCurrentVersion(ctx context.Context, pk string) (int, error) {
	input := &dynamodb.QueryInput{
		TableName:              aws.String(s.tableName),
		KeyConditionExpression: aws.String("PK = :pk"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":pk": &types.AttributeValueMemberS{Value: pk},
		},
		Select:           types.SelectCount,
		ScanIndexForward: aws.Bool(false), // We just need count
	}

	result, err := s.client.Query(ctx, input)
	if err != nil {
		return 0, err
	}

	return int(result.Count), nil
}

// CreateTable creates the DynamoDB table for the event store.
// This is primarily for local development and testing.
func (s *DynamoDBEventStore) CreateTable(ctx context.Context) error {
	_, err := s.client.CreateTable(ctx, &dynamodb.CreateTableInput{
		TableName: aws.String(s.tableName),
		KeySchema: []types.KeySchemaElement{
			{AttributeName: aws.String("PK"), KeyType: types.KeyTypeHash},
			{AttributeName: aws.String("SK"), KeyType: types.KeyTypeRange},
		},
		AttributeDefinitions: []types.AttributeDefinition{
			{AttributeName: aws.String("PK"), AttributeType: types.ScalarAttributeTypeS},
			{AttributeName: aws.String("SK"), AttributeType: types.ScalarAttributeTypeS},
		},
		BillingMode: types.BillingModePayPerRequest,
	})
	if err != nil {
		var resourceInUseErr *types.ResourceInUseException
		if errors.As(err, &resourceInUseErr) {
			// Table already exists, that's fine
			return nil
		}
		return fmt.Errorf("failed to create table: %w", err)
	}
	return nil
}

// Ensure DynamoDBEventStore implements eventstore.EventStore
var _ eventstore.EventStore = (*DynamoDBEventStore)(nil)
