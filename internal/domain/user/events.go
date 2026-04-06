package user

import (
	"time"

	"github.com/google/uuid"
)

// Event is a marker interface for user domain events.
type Event interface {
	EventID() string
	EventType() string
	OccurredAt() time.Time
	AggregateID() string
}

// UserRegistered is raised when a new user completes initial registration.
type UserRegistered struct {
	eventID    string
	userID     string
	email      string
	name       string
	occurredAt time.Time
}

func NewUserRegistered(userID, email, name string) UserRegistered {
	return UserRegistered{
		eventID:    uuid.New().String(),
		userID:     userID,
		email:      email,
		name:       name,
		occurredAt: time.Now(),
	}
}

func NewUserRegisteredFromData(eventID, userID, email, name string, occurredAt time.Time) UserRegistered {
	return UserRegistered{eventID: eventID, userID: userID, email: email, name: name, occurredAt: occurredAt}
}

func (e UserRegistered) EventID() string    { return e.eventID }
func (e UserRegistered) EventType() string  { return "UserRegistered" }
func (e UserRegistered) OccurredAt() time.Time { return e.occurredAt }
func (e UserRegistered) AggregateID() string { return e.userID }
func (e UserRegistered) Email() string      { return e.email }
func (e UserRegistered) Name() string       { return e.name }

// VerificationEmailSent is raised when a verification email is dispatched.
type VerificationEmailSent struct {
	eventID    string
	userID     string
	email      string
	expiresAt  time.Time
	occurredAt time.Time
}

func NewVerificationEmailSent(userID, email string, expiresAt time.Time) VerificationEmailSent {
	return VerificationEmailSent{
		eventID:    uuid.New().String(),
		userID:     userID,
		email:      email,
		expiresAt:  expiresAt,
		occurredAt: time.Now(),
	}
}

func NewVerificationEmailSentFromData(eventID, userID, email string, expiresAt, occurredAt time.Time) VerificationEmailSent {
	return VerificationEmailSent{eventID: eventID, userID: userID, email: email, expiresAt: expiresAt, occurredAt: occurredAt}
}

func (e VerificationEmailSent) EventID() string     { return e.eventID }
func (e VerificationEmailSent) EventType() string   { return "VerificationEmailSent" }
func (e VerificationEmailSent) OccurredAt() time.Time { return e.occurredAt }
func (e VerificationEmailSent) AggregateID() string { return e.userID }
func (e VerificationEmailSent) Email() string       { return e.email }
func (e VerificationEmailSent) ExpiresAt() time.Time { return e.expiresAt }

// UserEmailVerified is raised when the user clicks the verification link.
type UserEmailVerified struct {
	eventID    string
	userID     string
	verifiedAt time.Time
	occurredAt time.Time
}

func NewUserEmailVerified(userID string) UserEmailVerified {
	now := time.Now()
	return UserEmailVerified{eventID: uuid.New().String(), userID: userID, verifiedAt: now, occurredAt: now}
}

func NewUserEmailVerifiedFromData(eventID, userID string, verifiedAt, occurredAt time.Time) UserEmailVerified {
	return UserEmailVerified{eventID: eventID, userID: userID, verifiedAt: verifiedAt, occurredAt: occurredAt}
}

func (e UserEmailVerified) EventID() string     { return e.eventID }
func (e UserEmailVerified) EventType() string   { return "UserEmailVerified" }
func (e UserEmailVerified) OccurredAt() time.Time { return e.occurredAt }
func (e UserEmailVerified) AggregateID() string { return e.userID }
func (e UserEmailVerified) VerifiedAt() time.Time { return e.verifiedAt }

// UserVerificationExpired is raised when the 7-day verification window closes.
type UserVerificationExpired struct {
	eventID    string
	userID     string
	expiredAt  time.Time
	occurredAt time.Time
}

func NewUserVerificationExpired(userID string) UserVerificationExpired {
	now := time.Now()
	return UserVerificationExpired{eventID: uuid.New().String(), userID: userID, expiredAt: now, occurredAt: now}
}

func NewUserVerificationExpiredFromData(eventID, userID string, expiredAt, occurredAt time.Time) UserVerificationExpired {
	return UserVerificationExpired{eventID: eventID, userID: userID, expiredAt: expiredAt, occurredAt: occurredAt}
}

func (e UserVerificationExpired) EventID() string     { return e.eventID }
func (e UserVerificationExpired) EventType() string   { return "UserVerificationExpired" }
func (e UserVerificationExpired) OccurredAt() time.Time { return e.occurredAt }
func (e UserVerificationExpired) AggregateID() string { return e.userID }
func (e UserVerificationExpired) ExpiredAt() time.Time { return e.expiredAt }

// UserActivated is raised when a user is fully onboarded after email verification.
type UserActivated struct {
	eventID     string
	userID      string
	accountID   string
	activatedAt time.Time
	occurredAt  time.Time
}

func NewUserActivated(userID, accountID string) UserActivated {
	now := time.Now()
	return UserActivated{eventID: uuid.New().String(), userID: userID, accountID: accountID, activatedAt: now, occurredAt: now}
}

func NewUserActivatedFromData(eventID, userID, accountID string, activatedAt, occurredAt time.Time) UserActivated {
	return UserActivated{eventID: eventID, userID: userID, accountID: accountID, activatedAt: activatedAt, occurredAt: occurredAt}
}

func (e UserActivated) EventID() string      { return e.eventID }
func (e UserActivated) EventType() string    { return "UserActivated" }
func (e UserActivated) OccurredAt() time.Time { return e.occurredAt }
func (e UserActivated) AggregateID() string  { return e.userID }
func (e UserActivated) AccountID() string    { return e.accountID }
func (e UserActivated) ActivatedAt() time.Time { return e.activatedAt }