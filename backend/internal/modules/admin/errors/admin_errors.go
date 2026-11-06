package errors

import "errors"

// Domain errors for the admin module.
// Handlers map these to appropriate HTTP status codes.
var (
	// Auth
	ErrAdminNotFound         = errors.New("admin not found")
	ErrEmailAlreadyExists    = errors.New("email already exists")
	ErrUsernameAlreadyExists = errors.New("username already exists")
	ErrInvalidCredentials    = errors.New("invalid email or password")
	ErrAdminInactive         = errors.New("admin account is inactive")
	ErrAdminBanned           = errors.New("admin account has been banned")

	// Account management
	ErrCurrentPasswordIncorrect = errors.New("current password is incorrect")
)
