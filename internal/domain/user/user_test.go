package user_test

import (
	"testing"

	"github.com/YoussefSanad/eventsourcingfinance/internal/domain/user"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func registerUser(t *testing.T) *user.User {
	t.Helper()
	u, err := user.Register(user.RegisterUser{
		UserID: "user-1",
		Email:  "alice@example.com",
		Name:   "Alice",
	})
	require.NoError(t, err)
	return u
}

func TestRegister(t *testing.T) {
	u := registerUser(t)

	assert.Equal(t, "user-1", u.ID())
	assert.Equal(t, "alice@example.com", u.Email())
	assert.Equal(t, "Alice", u.Name())
	assert.Equal(t, user.StatusPendingVerification, u.Status())
	assert.Len(t, u.Changes(), 1)
	assert.Equal(t, "UserRegistered", u.Changes()[0].EventType())
}

func TestRegister_Validation(t *testing.T) {
	tests := []struct {
		name string
		cmd  user.RegisterUser
		err  error
	}{
		{"missing user ID", user.RegisterUser{Email: "a@b.com", Name: "A"}, user.ErrInvalidUserID},
		{"missing email", user.RegisterUser{UserID: "u1", Name: "A"}, user.ErrInvalidEmail},
		{"missing name", user.RegisterUser{UserID: "u1", Email: "a@b.com"}, user.ErrInvalidName},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := user.Register(tt.cmd)
			assert.ErrorIs(t, err, tt.err)
		})
	}
}

func TestRecordVerificationSent(t *testing.T) {
	u := registerUser(t)
	u.ClearChanges()

	err := u.RecordVerificationSent(user.SendVerificationEmail{UserID: "user-1", Email: "alice@example.com"})
	require.NoError(t, err)

	assert.Equal(t, user.StatusPendingVerification, u.Status())
	assert.Len(t, u.Changes(), 1)
	assert.Equal(t, "VerificationEmailSent", u.Changes()[0].EventType())
}

func TestVerifyEmail(t *testing.T) {
	u := registerUser(t)
	u.ClearChanges()

	err := u.VerifyEmail(user.VerifyEmail{UserID: "user-1"})
	require.NoError(t, err)

	assert.Equal(t, user.StatusVerified, u.Status())
	assert.Equal(t, "UserEmailVerified", u.Changes()[0].EventType())
}

func TestVerifyEmail_AlreadyVerified(t *testing.T) {
	u := registerUser(t)
	require.NoError(t, u.VerifyEmail(user.VerifyEmail{UserID: "user-1"}))

	err := u.VerifyEmail(user.VerifyEmail{UserID: "user-1"})
	assert.ErrorIs(t, err, user.ErrUserAlreadyVerified)
}

func TestActivateUser(t *testing.T) {
	u := registerUser(t)
	require.NoError(t, u.VerifyEmail(user.VerifyEmail{UserID: "user-1"}))
	u.ClearChanges()

	err := u.Activate(user.ActivateUser{UserID: "user-1", AccountID: "acc-1"})
	require.NoError(t, err)

	assert.Equal(t, user.StatusActive, u.Status())
	assert.Equal(t, "acc-1", u.AccountID())
	assert.Equal(t, "UserActivated", u.Changes()[0].EventType())
}

func TestActivateUser_NotVerified(t *testing.T) {
	u := registerUser(t)

	err := u.Activate(user.ActivateUser{UserID: "user-1", AccountID: "acc-1"})
	assert.ErrorIs(t, err, user.ErrUserNotVerified)
}

func TestExpireVerification(t *testing.T) {
	u := registerUser(t)
	u.ClearChanges()

	err := u.ExpireVerification(user.ExpireVerification{UserID: "user-1"})
	require.NoError(t, err)

	assert.Equal(t, user.StatusExpired, u.Status())
	assert.Equal(t, "UserVerificationExpired", u.Changes()[0].EventType())
}

func TestExpireVerification_CannotVerifyAfterExpiry(t *testing.T) {
	u := registerUser(t)
	require.NoError(t, u.ExpireVerification(user.ExpireVerification{UserID: "user-1"}))

	err := u.VerifyEmail(user.VerifyEmail{UserID: "user-1"})
	assert.ErrorIs(t, err, user.ErrUserExpired)
}

func TestLoadFromHistory(t *testing.T) {
	original := registerUser(t)
	require.NoError(t, original.VerifyEmail(user.VerifyEmail{UserID: "user-1"}))
	require.NoError(t, original.Activate(user.ActivateUser{UserID: "user-1", AccountID: "acc-1"}))

	events := original.Changes()
	restored := user.LoadFromHistory(events)

	assert.Equal(t, original.ID(), restored.ID())
	assert.Equal(t, original.Email(), restored.Email())
	assert.Equal(t, original.AccountID(), restored.AccountID())
	assert.Equal(t, original.Status(), restored.Status())
}