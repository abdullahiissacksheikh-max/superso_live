package errors

import "errors"

var (
	// Project-level errors
	ErrProjectNotFound = errors.New("project not found")
	ErrNotProjectOwner = errors.New("project does not belong to this developer")

	// Provider errors
	ErrProviderNotFound   = errors.New("provider configuration not found")
	ErrInvalidRedirectURL = errors.New("invalid return URL: use exact https, loopback http or reverse-domain app URLs")
	ErrInvalidProvider    = errors.New("invalid provider type")
	ErrProviderNotEnabled = errors.New("provider is not enabled")
	ErrProviderDecrypt    = errors.New("failed to decrypt provider secret")
	ErrLastLoginMethod    = errors.New("disabling the last configured login method requires confirmation")

	// User errors
	ErrUserNotFound        = errors.New("user not found")
	ErrUserAlreadyExists   = errors.New("user with this email or phone already exists")
	ErrInvalidPhoneFormat  = errors.New("new phone numbers must use international E.164 format")
	ErrSignInIdentityRequired = errors.New("the account's sign-in identity cannot be removed (email for email accounts, phone for phone accounts)")
	ErrInvalidProfileEdit     = errors.New("invalid profile edit")
	ErrUserDisabled        = errors.New("user account is disabled")
	ErrUserAlreadyDisabled = errors.New("user is already disabled")
	ErrUserAlreadyEnabled  = errors.New("user is already enabled")

	// Template errors
	ErrTemplateNotFound = errors.New("template not found")
	ErrInvalidTemplate  = errors.New("invalid template type")

	// Settings errors
	ErrSettingsNotFound = errors.New("auth settings not found")

	// Integration errors
	ErrIntegrationNotFound = errors.New("integration not found")
	ErrInvalidIntegration  = errors.New("invalid integration provider")
	ErrTemplateIntegration = errors.New("the selected integration does not exist in this project or cannot deliver this template's channel")

	// Encryption errors
	ErrEncryptionFailed = errors.New("failed to encrypt secret")
	ErrDecryptionFailed = errors.New("failed to decrypt secret")

	// Generic
	ErrNotFound = errors.New("resource not found")

	// Messaging errors
	ErrMessagingSendFailed        = errors.New("failed to send message")
	ErrPasswordRequired           = errors.New("password is required")
	ErrProviderVerificationFailed = errors.New("provider credentials could not be verified; the integration was saved disabled")
)
