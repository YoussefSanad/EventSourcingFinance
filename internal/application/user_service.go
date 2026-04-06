package application

import (
	"context"
	"fmt"

	"github.com/YoussefSanad/eventsourcingfinance/internal/domain/account"
	"github.com/YoussefSanad/eventsourcingfinance/internal/domain/user"
	"github.com/YoussefSanad/eventsourcingfinance/internal/domain/shared"
	"github.com/YoussefSanad/eventsourcingfinance/internal/eventstore"
)

const userAggregateType = "User"

// UserService orchestrates user onboarding operations.
type UserService struct {
	store          eventstore.EventStore
	accountService *AccountService
}

func NewUserService(store eventstore.EventStore, accountService *AccountService) *UserService {
	return &UserService{store: store, accountService: accountService}
}

// Register handles step 1 of onboarding: creates the User only.
// The Account is created later in ActivateUser, after email verification.
func (s *UserService) Register(ctx context.Context, cmd user.RegisterUser) (*user.User, error) {
	u, err := user.Register(cmd)
	if err != nil {
		return nil, fmt.Errorf("registration failed: %w", err)
	}

	if err := s.persistUserChanges(ctx, u, -1); err != nil {
		return nil, err
	}

	return u, nil
}

// RecordVerificationSent records that a verification email was dispatched.
func (s *UserService) RecordVerificationSent(ctx context.Context, userID string) error {
	u, err := s.loadUser(ctx, userID)
	if err != nil {
		return err
	}

	if err := u.RecordVerificationSent(user.SendVerificationEmail{
		UserID: userID,
		Email:  u.Email(),
	}); err != nil {
		return fmt.Errorf("record verification sent failed: %w", err)
	}

	return s.persistUserChanges(ctx, u, u.Version())
}

// VerifyEmail marks the user's email as verified.
func (s *UserService) VerifyEmail(ctx context.Context, userID string) error {
	u, err := s.loadUser(ctx, userID)
	if err != nil {
		return err
	}

	if err := u.VerifyEmail(user.VerifyEmail{UserID: userID}); err != nil {
		return fmt.Errorf("email verification failed: %w", err)
	}

	return s.persistUserChanges(ctx, u, u.Version())
}

// ActivateUser fully activates the user after email verification and creates their Account.
// The account is created active — it exists only once the user is fully verified.
func (s *UserService) ActivateUser(ctx context.Context, userID, accountID string) error {
	u, err := s.loadUser(ctx, userID)
	if err != nil {
		return err
	}

	if err := u.Activate(user.ActivateUser{UserID: userID, AccountID: accountID}); err != nil {
		return fmt.Errorf("user activation failed: %w", err)
	}

	if err := s.persistUserChanges(ctx, u, u.Version()); err != nil {
		return err
	}

	// Create the account now — active immediately, no pending state needed.
	zeroCents, _ := shared.NewMoney(0, shared.Currency("USD"))
	return s.accountService.CreateAccount(ctx, account.CreateAccount{
		AccountID:      accountID,
		OwnerName:      u.Name(),
		InitialDeposit: zeroCents,
	})
}

// ExpireVerification marks the user as expired when the verification window closes.
func (s *UserService) ExpireVerification(ctx context.Context, userID string) error {
	u, err := s.loadUser(ctx, userID)
	if err != nil {
		return err
	}

	if err := u.ExpireVerification(user.ExpireVerification{UserID: userID}); err != nil {
		return fmt.Errorf("expire verification failed: %w", err)
	}

	return s.persistUserChanges(ctx, u, u.Version())
}

// GetUser retrieves the current state of a user.
func (s *UserService) GetUser(ctx context.Context, userID string) (*user.User, error) {
	return s.loadUser(ctx, userID)
}

func (s *UserService) loadUser(ctx context.Context, userID string) (*user.User, error) {
	storedEvents, err := s.store.Load(ctx, userID, userAggregateType)
	if err != nil {
		return nil, fmt.Errorf("failed to load user %s: %w", userID, err)
	}

	events := make([]user.Event, len(storedEvents))
	for i, se := range storedEvents {
		domainEvent, ok := se.EventData.(user.Event)
		if !ok {
			return nil, fmt.Errorf("invalid event data type at version %d", se.Version)
		}
		events[i] = domainEvent
	}

	return user.LoadFromHistory(events), nil
}

func (s *UserService) persistUserChanges(ctx context.Context, u *user.User, expectedVersion int) error {
	changes := u.Changes()
	if len(changes) == 0 {
		return nil
	}

	events := make([]interface{}, len(changes))
	for i, e := range changes {
		events[i] = e
	}

	if err := s.store.Append(ctx, u.ID(), userAggregateType, events, expectedVersion); err != nil {
		return fmt.Errorf("failed to persist user events: %w", err)
	}

	u.ClearChanges()
	return nil
}