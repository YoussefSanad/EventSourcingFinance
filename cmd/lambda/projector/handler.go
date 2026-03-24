package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strconv"
	"time"

	"github.com/aws/aws-lambda-go/events"

	"github.com/YoussefSanad/eventsourcingfinance/internal/domain/account"
	"github.com/YoussefSanad/eventsourcingfinance/internal/infrastructure/serialization"
	"github.com/YoussefSanad/eventsourcingfinance/internal/projections"
)

// Handler processes DynamoDB Stream events and updates projections.
type Handler struct {
	repo       projections.AccountRepository
	serializer *serialization.EventSerializer
}

// NewHandler creates a new stream event handler.
func NewHandler(repo projections.AccountRepository, serializer *serialization.EventSerializer) *Handler {
	return &Handler{
		repo:       repo,
		serializer: serializer,
	}
}

// Handle processes a batch of DynamoDB Stream records.
func (h *Handler) Handle(ctx context.Context, event events.DynamoDBEvent) error {
	for _, record := range event.Records {
		// Only process INSERT events (new events added to event store)
		if record.EventName != "INSERT" {
			continue
		}

		if err := h.processRecord(ctx, record); err != nil {
			log.Printf("Error processing record %s: %v", record.EventID, err)
			// Return error to trigger Lambda retry for the batch
			return err
		}
	}
	return nil
}

// processRecord handles a single DynamoDB Stream record.
func (h *Handler) processRecord(ctx context.Context, record events.DynamoDBEventRecord) error {
	// Extract event metadata from the stream record
	newImage := record.Change.NewImage

	eventType := getStringValue(newImage, "EventType")
	eventData := getStringValue(newImage, "EventData")
	aggregateID := getStringValue(newImage, "AggregateID")
	version := getIntValue(newImage, "Version")

	if eventType == "" || eventData == "" || aggregateID == "" {
		log.Printf("Skipping record with missing fields: eventType=%s, aggregateID=%s", eventType, aggregateID)
		return nil
	}

	// Deserialize the domain event
	domainEvent, err := h.serializer.Deserialize([]byte(eventData), eventType)
	if err != nil {
		return fmt.Errorf("deserialize event %s: %w", eventType, err)
	}

	// Apply event to projection
	return h.applyEvent(ctx, aggregateID, domainEvent, version)
}

// applyEvent updates the account projection based on the domain event.
func (h *Handler) applyEvent(ctx context.Context, accountID string, event interface{}, version int) error {
	// Get current projection (or create new if not exists)
	acct, err := h.repo.Get(ctx, accountID)
	if errors.Is(err, projections.ErrAccountNotFound) {
		acct = &projections.Account{AccountID: accountID}
	} else if err != nil {
		return fmt.Errorf("get projection: %w", err)
	}

	// Apply the event based on its type
	now := time.Now()
	switch e := event.(type) {
	case account.AccountCreated:
		acct.Owner = e.OwnerName()
		acct.BalanceCents = e.InitialBalance().Cents()
		acct.Currency = string(e.InitialBalance().Currency())
		acct.Status = "active"
		acct.CreatedAt = e.OccurredAt()
	case account.AccountCredited:
		acct.BalanceCents += e.Amount().Cents()
	case account.AccountDebited:
		acct.BalanceCents -= e.Amount().Cents()
	default:
		log.Printf("Unknown event type: %T", event)
		return nil
	}

	acct.UpdatedAt = now
	acct.Version = version

	// Save with idempotency check
	if err := h.repo.Save(ctx, acct); err != nil {
		if errors.Is(err, projections.ErrStaleVersion) {
			// Already processed - this is expected during retries
			log.Printf("Skipping already processed event version %d for account %s", version, accountID)
			return nil
		}
		return fmt.Errorf("save projection: %w", err)
	}

	log.Printf("Projected event %T for account %s (version %d)", event, accountID, version)
	return nil
}

// getStringValue extracts a string value from a DynamoDB attribute map.
func getStringValue(attrs map[string]events.DynamoDBAttributeValue, key string) string {
	if attr, ok := attrs[key]; ok {
		return attr.String()
	}
	return ""
}

// getIntValue extracts an integer value from a DynamoDB attribute map.
func getIntValue(attrs map[string]events.DynamoDBAttributeValue, key string) int {
	if attr, ok := attrs[key]; ok {
		// DynamoDB numbers come as strings
		numStr := attr.Number()
		if numStr != "" {
			val, _ := strconv.Atoi(numStr)
			return val
		}
		// Try parsing from the raw value for older SDK versions
		var result int
		if err := json.Unmarshal([]byte(attr.String()), &result); err == nil {
			return result
		}
	}
	return 0
}
