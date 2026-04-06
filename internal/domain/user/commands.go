package user

// RegisterUser is a command to begin the onboarding process.
type RegisterUser struct {
	UserID string
	Email  string
	Name   string
}

func (c RegisterUser) Validate() error {
	if c.UserID == "" {
		return ErrInvalidUserID
	}
	if c.Email == "" {
		return ErrInvalidEmail
	}
	if c.Name == "" {
		return ErrInvalidName
	}
	return nil
}

// SendVerificationEmail is a command to record that a verification email was dispatched.
type SendVerificationEmail struct {
	UserID string
	Email  string
}

func (c SendVerificationEmail) Validate() error {
	if c.UserID == "" {
		return ErrInvalidUserID
	}
	if c.Email == "" {
		return ErrInvalidEmail
	}
	return nil
}

// VerifyEmail is a command to mark the user's email as verified.
type VerifyEmail struct {
	UserID string
}

func (c VerifyEmail) Validate() error {
	if c.UserID == "" {
		return ErrInvalidUserID
	}
	return nil
}

// ActivateUser is a command to fully activate a verified user and link their account.
type ActivateUser struct {
	UserID    string
	AccountID string
}

func (c ActivateUser) Validate() error {
	if c.UserID == "" {
		return ErrInvalidUserID
	}
	return nil
}

// ExpireVerification is a command to mark a user as expired when the verification window closes.
type ExpireVerification struct {
	UserID string
}

func (c ExpireVerification) Validate() error {
	if c.UserID == "" {
		return ErrInvalidUserID
	}
	return nil
}