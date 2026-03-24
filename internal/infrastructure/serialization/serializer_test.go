package serialization

import (
	"testing"
	"time"

	"github.com/YoussefSanad/eventsourcingfinance/internal/domain/account"
	"github.com/YoussefSanad/eventsourcingfinance/internal/domain/shared"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSerializer_RoundTrip_AccountCreated(t *testing.T) {
	serializer := NewEventSerializer()
	original := account.NewAccountCreated("acc-123", "John Doe", shared.MustNewMoney(10000, shared.USD))

	// Serialize
	data, err := serializer.Serialize(original)
	require.NoError(t, err)
	require.NotEmpty(t, data)

	// Deserialize
	restored, err := serializer.Deserialize(data, "AccountCreated")
	require.NoError(t, err)

	// Cast and verify
	event, ok := restored.(account.AccountCreated)
	require.True(t, ok, "should deserialize to AccountCreated")

	assert.Equal(t, original.EventID(), event.EventID())
	assert.Equal(t, original.AggregateID(), event.AggregateID())
	assert.Equal(t, original.OwnerName(), event.OwnerName())
	assert.True(t, original.InitialBalance().Equals(event.InitialBalance()))
	assert.Equal(t, original.EventType(), event.EventType())
}

func TestSerializer_RoundTrip_AccountCredited(t *testing.T) {
	serializer := NewEventSerializer()
	original := account.NewAccountCredited("acc-123", shared.MustNewMoney(5000, shared.USD), "tx-001", "Paycheck")

	// Serialize
	data, err := serializer.Serialize(original)
	require.NoError(t, err)

	// Deserialize
	restored, err := serializer.Deserialize(data, "AccountCredited")
	require.NoError(t, err)

	event, ok := restored.(account.AccountCredited)
	require.True(t, ok)

	assert.Equal(t, original.EventID(), event.EventID())
	assert.Equal(t, original.AggregateID(), event.AggregateID())
	assert.True(t, original.Amount().Equals(event.Amount()))
	assert.Equal(t, original.TransactionID(), event.TransactionID())
	assert.Equal(t, original.Description(), event.Description())
}

func TestSerializer_RoundTrip_AccountDebited(t *testing.T) {
	serializer := NewEventSerializer()
	original := account.NewAccountDebited("acc-123", shared.MustNewMoney(3000, shared.USD), "tx-002", "ATM")

	// Serialize
	data, err := serializer.Serialize(original)
	require.NoError(t, err)

	// Deserialize
	restored, err := serializer.Deserialize(data, "AccountDebited")
	require.NoError(t, err)

	event, ok := restored.(account.AccountDebited)
	require.True(t, ok)

	assert.Equal(t, original.EventID(), event.EventID())
	assert.Equal(t, original.AggregateID(), event.AggregateID())
	assert.True(t, original.Amount().Equals(event.Amount()))
	assert.Equal(t, original.TransactionID(), event.TransactionID())
	assert.Equal(t, original.Description(), event.Description())
}

func TestSerializer_Deserialize_UnknownType_ReturnsError(t *testing.T) {
	serializer := NewEventSerializer()

	_, err := serializer.Deserialize([]byte(`{}`), "UnknownEventType")

	require.Error(t, err)
	assert.ErrorIs(t, err, ErrUnknownEventType)
}

func TestSerializer_Serialize_PreservesTimestamp(t *testing.T) {
	serializer := NewEventSerializer()
	original := account.NewAccountCreated("acc-123", "John Doe", shared.ZeroMoney(shared.USD))
	originalTime := original.OccurredAt()

	data, err := serializer.Serialize(original)
	require.NoError(t, err)

	restored, err := serializer.Deserialize(data, "AccountCreated")
	require.NoError(t, err)

	event := restored.(account.AccountCreated)
	// Allow small time difference due to serialization precision
	assert.WithinDuration(t, originalTime, event.OccurredAt(), time.Millisecond)
}

func TestSerializer_JSON_Format(t *testing.T) {
	serializer := NewEventSerializer()
	event := account.NewAccountCreated("acc-123", "John Doe", shared.MustNewMoney(10000, shared.USD))

	data, err := serializer.Serialize(event)
	require.NoError(t, err)

	// Should be valid JSON containing expected fields
	jsonStr := string(data)
	assert.Contains(t, jsonStr, `"event_id"`)
	assert.Contains(t, jsonStr, `"account_id"`)
	assert.Contains(t, jsonStr, `"owner_name"`)
	assert.Contains(t, jsonStr, `"John Doe"`)
}
