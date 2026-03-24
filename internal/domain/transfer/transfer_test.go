package transfer_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/YoussefSanad/eventsourcingfinance/internal/domain/shared"
	"github.com/YoussefSanad/eventsourcingfinance/internal/domain/transfer"
)

func validInitiateCommand() transfer.InitiateTransfer {
	return transfer.InitiateTransfer{
		TransferID:           "tx-123",
		SourceAccountID:      "acc-source",
		DestinationAccountID: "acc-dest",
		Amount:               shared.MustNewMoney(5000, shared.USD),
		Description:          "Test transfer",
	}
}

func TestTransfer_Initiate_Success(t *testing.T) {
	cmd := validInitiateCommand()

	xfer, err := transfer.Initiate(cmd)

	require.NoError(t, err)
	assert.Equal(t, "tx-123", xfer.ID())
	assert.Equal(t, "acc-source", xfer.SourceAccountID())
	assert.Equal(t, "acc-dest", xfer.DestinationAccountID())
	assert.Equal(t, int64(5000), xfer.Amount().Cents())
	assert.Equal(t, "Test transfer", xfer.Description())
	assert.Equal(t, transfer.StatusInitiated, xfer.Status())
	assert.Len(t, xfer.Changes(), 1)
}

func TestTransfer_Initiate_EmptyTransferID_ReturnsError(t *testing.T) {
	cmd := validInitiateCommand()
	cmd.TransferID = ""

	_, err := transfer.Initiate(cmd)

	assert.ErrorIs(t, err, transfer.ErrInvalidTransferID)
}

func TestTransfer_Initiate_EmptySourceAccount_ReturnsError(t *testing.T) {
	cmd := validInitiateCommand()
	cmd.SourceAccountID = ""

	_, err := transfer.Initiate(cmd)

	assert.ErrorIs(t, err, transfer.ErrInvalidSourceAccount)
}

func TestTransfer_Initiate_EmptyDestAccount_ReturnsError(t *testing.T) {
	cmd := validInitiateCommand()
	cmd.DestinationAccountID = ""

	_, err := transfer.Initiate(cmd)

	assert.ErrorIs(t, err, transfer.ErrInvalidDestAccount)
}

func TestTransfer_Initiate_SameSourceAndDest_ReturnsError(t *testing.T) {
	cmd := validInitiateCommand()
	cmd.DestinationAccountID = cmd.SourceAccountID

	_, err := transfer.Initiate(cmd)

	assert.ErrorIs(t, err, transfer.ErrSameSourceAndDest)
}

func TestTransfer_MarkSourceDebited_FromInitiated_Succeeds(t *testing.T) {
	xfer, _ := transfer.Initiate(validInitiateCommand())

	err := xfer.MarkSourceDebited("debit-tx-123")

	require.NoError(t, err)
	assert.Equal(t, transfer.StatusSourceDebited, xfer.Status())
	assert.Len(t, xfer.Changes(), 2)
}

func TestTransfer_MarkSourceDebited_FromWrongState_ReturnsError(t *testing.T) {
	xfer, _ := transfer.Initiate(validInitiateCommand())
	xfer.MarkSourceDebited("tx-1")
	xfer.MarkCompleted()

	err := xfer.MarkSourceDebited("tx-2")

	assert.ErrorIs(t, err, transfer.ErrInvalidStateTransition)
}

func TestTransfer_MarkCompleted_FromSourceDebited_Succeeds(t *testing.T) {
	xfer, _ := transfer.Initiate(validInitiateCommand())
	xfer.MarkSourceDebited("debit-tx-123")

	err := xfer.MarkCompleted()

	require.NoError(t, err)
	assert.Equal(t, transfer.StatusCompleted, xfer.Status())
	assert.True(t, xfer.IsTerminal())
}

func TestTransfer_MarkCompleted_FromInitiated_ReturnsError(t *testing.T) {
	xfer, _ := transfer.Initiate(validInitiateCommand())

	err := xfer.MarkCompleted()

	assert.ErrorIs(t, err, transfer.ErrInvalidStateTransition)
}

func TestTransfer_MarkFailed_RecordsReason(t *testing.T) {
	xfer, _ := transfer.Initiate(validInitiateCommand())
	xfer.MarkSourceDebited("debit-tx-123")

	err := xfer.MarkFailed("destination_credit", "account closed")

	require.NoError(t, err)
	assert.Equal(t, transfer.StatusFailed, xfer.Status())
	assert.Equal(t, "account closed", xfer.FailureReason())
}

func TestTransfer_MarkFailed_FromCompleted_ReturnsError(t *testing.T) {
	xfer, _ := transfer.Initiate(validInitiateCommand())
	xfer.MarkSourceDebited("tx-1")
	xfer.MarkCompleted()

	err := xfer.MarkFailed("test", "reason")

	assert.ErrorIs(t, err, transfer.ErrInvalidStateTransition)
}

func TestTransfer_NeedsCompensation_AfterSourceDebited_ReturnsTrue(t *testing.T) {
	xfer, _ := transfer.Initiate(validInitiateCommand())
	xfer.MarkSourceDebited("debit-tx-123")
	xfer.MarkFailed("destination_credit", "account closed")

	assert.True(t, xfer.NeedsCompensation())
}

func TestTransfer_NeedsCompensation_BeforeSourceDebited_ReturnsFalse(t *testing.T) {
	xfer, _ := transfer.Initiate(validInitiateCommand())
	xfer.MarkFailed("source_debit", "insufficient funds")

	assert.False(t, xfer.NeedsCompensation())
}

func TestTransfer_MarkCompensated_FromFailed_Succeeds(t *testing.T) {
	xfer, _ := transfer.Initiate(validInitiateCommand())
	xfer.MarkSourceDebited("debit-tx-123")
	xfer.MarkFailed("destination_credit", "account closed")

	err := xfer.MarkCompensated("comp-tx-456")

	require.NoError(t, err)
	assert.Equal(t, transfer.StatusCompensated, xfer.Status())
	assert.True(t, xfer.IsTerminal())
}

func TestTransfer_MarkCompensated_WithoutNeedingCompensation_ReturnsError(t *testing.T) {
	xfer, _ := transfer.Initiate(validInitiateCommand())
	xfer.MarkFailed("source_debit", "insufficient funds")

	err := xfer.MarkCompensated("comp-tx-456")

	assert.ErrorIs(t, err, transfer.ErrNoCompensationNeeded)
}

func TestTransfer_LoadFromHistory_RebuildsState(t *testing.T) {
	// Create events that represent a completed transfer
	initiated := transfer.NewTransferInitiatedFromData(
		"evt-1", "tx-123", "acc-source", "acc-dest",
		shared.MustNewMoney(5000, shared.USD), "Test",
		fixedTime(),
	)
	debited := transfer.NewSourceAccountDebitedFromData(
		"evt-2", "tx-123", "acc-source",
		shared.MustNewMoney(5000, shared.USD), "debit-tx",
		fixedTime(),
	)
	completed := transfer.NewTransferCompletedFromData("evt-3", "tx-123", fixedTime())

	events := []transfer.Event{initiated, debited, completed}
	xfer := transfer.LoadFromHistory(events)

	assert.Equal(t, "tx-123", xfer.ID())
	assert.Equal(t, "acc-source", xfer.SourceAccountID())
	assert.Equal(t, "acc-dest", xfer.DestinationAccountID())
	assert.Equal(t, transfer.StatusCompleted, xfer.Status())
	assert.Equal(t, 3, xfer.Version())
	assert.Empty(t, xfer.Changes())
}

func TestTransfer_LoadFromHistory_FailedWithCompensation(t *testing.T) {
	initiated := transfer.NewTransferInitiatedFromData(
		"evt-1", "tx-123", "acc-source", "acc-dest",
		shared.MustNewMoney(5000, shared.USD), "Test",
		fixedTime(),
	)
	debited := transfer.NewSourceAccountDebitedFromData(
		"evt-2", "tx-123", "acc-source",
		shared.MustNewMoney(5000, shared.USD), "debit-tx",
		fixedTime(),
	)
	failed := transfer.NewTransferFailedFromData(
		"evt-3", "tx-123", "destination_credit", "account closed",
		fixedTime(),
	)
	compensated := transfer.NewTransferCompensatedFromData(
		"evt-4", "tx-123", "comp-tx",
		fixedTime(),
	)

	events := []transfer.Event{initiated, debited, failed, compensated}
	xfer := transfer.LoadFromHistory(events)

	assert.Equal(t, transfer.StatusCompensated, xfer.Status())
	assert.Equal(t, "account closed", xfer.FailureReason())
	assert.Equal(t, 4, xfer.Version())
	assert.True(t, xfer.IsTerminal())
}

func TestTransfer_ClearChanges_UpdatesVersion(t *testing.T) {
	xfer, _ := transfer.Initiate(validInitiateCommand())
	xfer.MarkSourceDebited("tx-1")
	assert.Equal(t, 0, xfer.Version())
	assert.Len(t, xfer.Changes(), 2)

	xfer.ClearChanges()

	assert.Equal(t, 2, xfer.Version())
	assert.Empty(t, xfer.Changes())
}

func TestTransfer_FullSuccessFlow(t *testing.T) {
	// 1. Initiate
	xfer, err := transfer.Initiate(validInitiateCommand())
	require.NoError(t, err)
	assert.Equal(t, transfer.StatusInitiated, xfer.Status())

	// 2. Source debited
	err = xfer.MarkSourceDebited("debit-tx-123")
	require.NoError(t, err)
	assert.Equal(t, transfer.StatusSourceDebited, xfer.Status())

	// 3. Destination credited (implicit via MarkCompleted)
	err = xfer.MarkCompleted()
	require.NoError(t, err)
	assert.Equal(t, transfer.StatusCompleted, xfer.Status())

	// Verify final state
	assert.True(t, xfer.IsTerminal())
	assert.False(t, xfer.NeedsCompensation())
	assert.Len(t, xfer.Changes(), 3)
}

func TestTransfer_FailureWithCompensationFlow(t *testing.T) {
	// 1. Initiate
	xfer, _ := transfer.Initiate(validInitiateCommand())

	// 2. Source debited
	xfer.MarkSourceDebited("debit-tx-123")

	// 3. Destination credit fails
	xfer.MarkFailed("destination_credit", "account not found")
	assert.True(t, xfer.NeedsCompensation())

	// 4. Compensate (credit source back)
	err := xfer.MarkCompensated("comp-tx-456")
	require.NoError(t, err)

	// Verify final state
	assert.Equal(t, transfer.StatusCompensated, xfer.Status())
	assert.True(t, xfer.IsTerminal())
	assert.Len(t, xfer.Changes(), 4)
}

func TestTransfer_FailureBeforeDebit_NoCompensation(t *testing.T) {
	// 1. Initiate
	xfer, _ := transfer.Initiate(validInitiateCommand())

	// 2. Source debit fails
	xfer.MarkFailed("source_debit", "insufficient funds")

	// Verify no compensation needed
	assert.False(t, xfer.NeedsCompensation())
	assert.Equal(t, transfer.StatusFailed, xfer.Status())
}

// Helper function
func fixedTime() time.Time {
	return time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
}