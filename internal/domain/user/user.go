package user

import "time"

// UserStatus represents the lifecycle state of a user.
type UserStatus string

const (
	StatusPendingVerification UserStatus = "pending_verification"
	StatusVerified            UserStatus = "verified"
	StatusActive              UserStatus = "active"
	StatusExpired             UserStatus = "expired"
)

// User is the aggregate root for user onboarding.
type User struct {
	id        string
	email     string
	name      string
	accountID string
	status    UserStatus
	version   int
	changes   []Event
}

// --- Accessors ---

func (u *User) ID() string        { return u.id }
func (u *User) Email() string     { return u.email }
func (u *User) Name() string      { return u.name }
func (u *User) AccountID() string { return u.accountID }
func (u *User) Status() UserStatus { return u.status }
func (u *User) Version() int      { return u.version }
func (u *User) Changes() []Event  { return u.changes }

func (u *User) ClearChanges() {
	u.version += len(u.changes)
	u.changes = nil
}

// --- Command Handlers ---

// Register creates a new User in pending_verification status.
func Register(cmd RegisterUser) (*User, error) {
	if err := cmd.Validate(); err != nil {
		return nil, err
	}

	u := &User{}
	u.apply(NewUserRegistered(cmd.UserID, cmd.Email, cmd.Name), true)
	return u, nil
}

// RecordVerificationSent records that a verification email was dispatched.
func (u *User) RecordVerificationSent(cmd SendVerificationEmail) error {
	if err := cmd.Validate(); err != nil {
		return err
	}
	if u.status != StatusPendingVerification {
		return ErrUserNotPending
	}

	expiresAt := time.Now().Add(7 * 24 * time.Hour)
	u.apply(NewVerificationEmailSent(u.id, u.email, expiresAt), true)
	return nil
}

// VerifyEmail marks the user's email as verified.
func (u *User) VerifyEmail(cmd VerifyEmail) error {
	if err := cmd.Validate(); err != nil {
		return err
	}
	if u.status == StatusExpired {
		return ErrUserExpired
	}
	if u.status != StatusPendingVerification {
		return ErrUserAlreadyVerified
	}

	u.apply(NewUserEmailVerified(u.id), true)
	return nil
}

// Activate fully activates the user after email verification and links their account.
func (u *User) Activate(cmd ActivateUser) error {
	if err := cmd.Validate(); err != nil {
		return err
	}
	if u.status == StatusActive {
		return ErrUserAlreadyActivated
	}
	if u.status != StatusVerified {
		return ErrUserNotVerified
	}

	u.apply(NewUserActivated(u.id, cmd.AccountID), true)
	return nil
}

// ExpireVerification marks the user as expired when the verification window closes.
func (u *User) ExpireVerification(cmd ExpireVerification) error {
	if err := cmd.Validate(); err != nil {
		return err
	}
	if u.status != StatusPendingVerification {
		return ErrUserNotPending
	}

	u.apply(NewUserVerificationExpired(u.id), true)
	return nil
}

// --- Event Application ---

func (u *User) apply(event Event, isNew bool) {
	switch e := event.(type) {
	case UserRegistered:
		u.id = e.AggregateID()
		u.email = e.Email()
		u.name = e.Name()
		u.status = StatusPendingVerification
	case VerificationEmailSent:
		// state unchanged — event is purely for audit trail
	case UserEmailVerified:
		u.status = StatusVerified
	case UserVerificationExpired:
		u.status = StatusExpired
	case UserActivated:
		u.accountID = e.AccountID()
		u.status = StatusActive
	}

	if isNew {
		u.changes = append(u.changes, event)
	} else {
		u.version++
	}
}

// LoadFromHistory reconstructs a User from its event history.
func LoadFromHistory(events []Event) *User {
	u := &User{}
	for _, event := range events {
		u.apply(event, false)
	}
	return u
}