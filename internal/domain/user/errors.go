package user

import "errors"

var (
	// Command validation errors
	ErrInvalidUserID    = errors.New("user ID is required")
	ErrInvalidEmail     = errors.New("email is required")
	ErrInvalidName      = errors.New("name is required")

	// Business rule violations
	ErrUserAlreadyVerified   = errors.New("user email is already verified")
	ErrUserNotVerified       = errors.New("user email is not verified")
	ErrUserNotPending        = errors.New("user is not in pending status")
	ErrUserAlreadyActivated  = errors.New("user is already activated")
	ErrUserExpired           = errors.New("user verification has expired")
	ErrUserNotFound          = errors.New("user not found")
)