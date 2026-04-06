package application

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/YoussefSanad/eventsourcingfinance/internal/domain/user"
	"github.com/YoussefSanad/eventsourcingfinance/internal/eventstore"
)

func newUserService() (*UserService, *AccountService) {
	store := eventstore.NewInMemoryEventStore()
	accountService := NewAccountService(store)
	userService := NewUserService(store, accountService)
	return userService, accountService
}

func TestUserService_Register(t *testing.T) {
	svc, _ := newUserService()
	ctx := context.Background()

	u, err := svc.Register(ctx, user.RegisterUser{
		UserID: "user-1",
		Email:  "alice@example.com",
		Name:   "Alice",
	})

	require.NoError(t, err)
	assert.Equal(t, "user-1", u.ID())
	assert.Equal(t, user.StatusPendingVerification, u.Status())
}

func TestUserService_Register_ValidationError(t *testing.T) {
	svc, _ := newUserService()
	ctx := context.Background()

	_, err := svc.Register(ctx, user.RegisterUser{
		UserID: "user-1",
		Email:  "", // missing
		Name:   "Alice",
	})

	require.Error(t, err)
	assert.ErrorIs(t, err, user.ErrInvalidEmail)
}

func TestUserService_RecordVerificationSent(t *testing.T) {
	svc, _ := newUserService()
	ctx := context.Background()

	_, err := svc.Register(ctx, user.RegisterUser{UserID: "user-1", Email: "alice@example.com", Name: "Alice"})
	require.NoError(t, err)

	err = svc.RecordVerificationSent(ctx, "user-1")
	require.NoError(t, err)

	u, err := svc.GetUser(ctx, "user-1")
	require.NoError(t, err)
	assert.Equal(t, user.StatusPendingVerification, u.Status())
}

func TestUserService_VerifyEmail(t *testing.T) {
	svc, _ := newUserService()
	ctx := context.Background()

	_, err := svc.Register(ctx, user.RegisterUser{UserID: "user-1", Email: "alice@example.com", Name: "Alice"})
	require.NoError(t, err)

	err = svc.VerifyEmail(ctx, "user-1")
	require.NoError(t, err)

	u, err := svc.GetUser(ctx, "user-1")
	require.NoError(t, err)
	assert.Equal(t, user.StatusVerified, u.Status())
}

func TestUserService_VerifyEmail_AlreadyVerified(t *testing.T) {
	svc, _ := newUserService()
	ctx := context.Background()

	_, err := svc.Register(ctx, user.RegisterUser{UserID: "user-1", Email: "alice@example.com", Name: "Alice"})
	require.NoError(t, err)
	require.NoError(t, svc.VerifyEmail(ctx, "user-1"))

	err = svc.VerifyEmail(ctx, "user-1")
	require.Error(t, err)
	assert.ErrorIs(t, err, user.ErrUserAlreadyVerified)
}

func TestUserService_ActivateUser_CreatesAccount(t *testing.T) {
	svc, accountSvc := newUserService()
	ctx := context.Background()

	_, err := svc.Register(ctx, user.RegisterUser{UserID: "user-1", Email: "alice@example.com", Name: "Alice"})
	require.NoError(t, err)
	require.NoError(t, svc.VerifyEmail(ctx, "user-1"))

	err = svc.ActivateUser(ctx, "user-1", "acc-1")
	require.NoError(t, err)

	// User should be active with account linked
	u, err := svc.GetUser(ctx, "user-1")
	require.NoError(t, err)
	assert.Equal(t, user.StatusActive, u.Status())
	assert.Equal(t, "acc-1", u.AccountID())

	// Account should have been created
	acct, err := accountSvc.GetAccount(ctx, "acc-1")
	require.NoError(t, err)
	assert.Equal(t, "acc-1", acct.ID())
	assert.Equal(t, "Alice", acct.Owner())
}

func TestUserService_ActivateUser_NotVerified(t *testing.T) {
	svc, _ := newUserService()
	ctx := context.Background()

	_, err := svc.Register(ctx, user.RegisterUser{UserID: "user-1", Email: "alice@example.com", Name: "Alice"})
	require.NoError(t, err)

	// Try to activate without verifying first
	err = svc.ActivateUser(ctx, "user-1", "acc-1")
	require.Error(t, err)
	assert.ErrorIs(t, err, user.ErrUserNotVerified)
}

func TestUserService_ExpireVerification(t *testing.T) {
	svc, _ := newUserService()
	ctx := context.Background()

	_, err := svc.Register(ctx, user.RegisterUser{UserID: "user-1", Email: "alice@example.com", Name: "Alice"})
	require.NoError(t, err)

	err = svc.ExpireVerification(ctx, "user-1")
	require.NoError(t, err)

	u, err := svc.GetUser(ctx, "user-1")
	require.NoError(t, err)
	assert.Equal(t, user.StatusExpired, u.Status())
}

func TestUserService_FullOnboardingFlow(t *testing.T) {
	svc, accountSvc := newUserService()
	ctx := context.Background()

	// Step 1: Register
	u, err := svc.Register(ctx, user.RegisterUser{UserID: "user-1", Email: "alice@example.com", Name: "Alice"})
	require.NoError(t, err)
	assert.Equal(t, user.StatusPendingVerification, u.Status())

	// Step 2: Record verification sent
	require.NoError(t, svc.RecordVerificationSent(ctx, "user-1"))

	// Step 3: Verify email (user clicks link)
	require.NoError(t, svc.VerifyEmail(ctx, "user-1"))

	// Step 4: Activate user + create account
	require.NoError(t, svc.ActivateUser(ctx, "user-1", "acc-1"))

	// Final state checks
	u, err = svc.GetUser(ctx, "user-1")
	require.NoError(t, err)
	assert.Equal(t, user.StatusActive, u.Status())
	assert.Equal(t, "acc-1", u.AccountID())

	acct, err := accountSvc.GetAccount(ctx, "acc-1")
	require.NoError(t, err)
	assert.Equal(t, "Alice", acct.Owner())
}

func TestUserService_GetUser_NonExistent(t *testing.T) {
	svc, _ := newUserService()
	ctx := context.Background()

	_, err := svc.GetUser(ctx, "non-existent")

	require.Error(t, err)
	assert.ErrorIs(t, err, eventstore.ErrAggregateNotFound)
}