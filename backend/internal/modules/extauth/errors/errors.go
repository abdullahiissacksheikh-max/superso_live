// Package errors defines typed errors for the external auth API.
// Every error carries a machine-readable Code that SDKs can switch on.
package errors

import (
	"errors"
	"fmt"
)

var ErrPasswordPolicy = errors.New("password does not meet the project password policy")

const (
	CodeMissingAPIKey = "MISSING_API_KEY"
	// #nosec G101 -- error codes, column lists, header names, URLs or JSON key names; no secret value
	CodeInvalidAPIKey            = "INVALID_API_KEY"
	CodeInsufficientPerms        = "INSUFFICIENT_PERMISSIONS"
	CodeIPNotAllowed             = "IP_NOT_ALLOWED"
	CodeOriginNotAllowed         = "ORIGIN_NOT_ALLOWED"
	CodeProjectInactive          = "PROJECT_INACTIVE"
	CodeProviderDisabled         = "AUTH_PROVIDER_DISABLED"
	CodeInvalidOTPPurpose        = "INVALID_OTP_PURPOSE"
	CodeReauthenticationRequired = "REAUTHENTICATION_REQUIRED"
	CodeRegistrationDisabled     = "REGISTRATION_DISABLED"

	CodeMissingAccessToken   = "MISSING_ACCESS_TOKEN"
	CodeInvalidAccessToken   = "INVALID_ACCESS_TOKEN"
	CodeTokenProjectMismatch = "TOKEN_PROJECT_MISMATCH"

	// #nosec G101 -- error codes, column lists, header names, URLs or JSON key names; no secret value
	CodeInvalidCredentials = "INVALID_CREDENTIALS"
	CodeAccountDisabled    = "ACCOUNT_DISABLED"
	CodeAccountNotFound    = "ACCOUNT_NOT_FOUND"
	CodeEmailAlreadyExists = "EMAIL_ALREADY_EXISTS"
	CodePhoneAlreadyExists = "PHONE_ALREADY_EXISTS"
	CodeEmailNotEnabled    = "EMAIL_AUTH_NOT_ENABLED"
	CodePhoneNotEnabled    = "PHONE_AUTH_NOT_ENABLED"
	CodeEmailNotVerified   = "EMAIL_NOT_VERIFIED"
	CodePhoneNotVerified   = "PHONE_NOT_VERIFIED"

	CodeSessionNotFound    = "SESSION_NOT_FOUND"
	CodeSessionExpired     = "SESSION_EXPIRED"
	CodeSessionRevoked     = "SESSION_REVOKED"
	CodeDeviceLimitReached = "DEVICE_LIMIT_REACHED"
	// #nosec G101 -- error codes, column lists, header names, URLs or JSON key names; no secret value
	CodeRefreshTokenReplayed = "REFRESH_TOKEN_REPLAYED"

	CodeOTPNotFound    = "OTP_NOT_FOUND"
	CodeOTPExpired     = "OTP_EXPIRED"
	CodeOTPInvalid     = "OTP_INVALID"
	CodeOTPMaxAttempts = "OTP_MAX_ATTEMPTS"
	CodeOTPCooldown    = "OTP_COOLDOWN"
	CodeOTPRateLimit   = "OTP_RATE_LIMIT"
	CodeOTPLocked      = "OTP_LOCKED"
	CodeLoginRateLimit = "LOGIN_RATE_LIMIT"

	CodeDeviceNotTrusted = "DEVICE_NOT_TRUSTED"

	CodeHighRiskLogin    = "HIGH_RISK_LOGIN"
	CodeImpossibleTravel = "IMPOSSIBLE_TRAVEL"
	CodeAccountLocked    = "ACCOUNT_LOCKED"

	CodePasswordResetRequired = "PASSWORD_RESET_REQUIRED"
	CodePasswordChanged       = "PASSWORD_CHANGED"

	CodeOTPProviderMissing = "OTP_PROVIDER_MISSING"

	// Messaging pipeline errors — surfaced by pkg/event.Engine when a
	// notification (OTP, verification, password reset, phone/email change,
	// login alert, welcome) cannot actually be delivered. Before these
	// existed, every one of these failure modes reached handler.domainError
	// as an unrecognized wrapped error and fell through to a bare
	// "an internal error occurred" 500 — the exact symptom reported for
	// POST /v1/auth/phone/change and every other notification-driven flow.
	CodeTemplateNotConfigured    = "TEMPLATE_NOT_CONFIGURED"
	CodeIntegrationNotConfigured = "INTEGRATION_NOT_CONFIGURED"
	CodeDeliveryFailed           = "DELIVERY_FAILED"
)

// AuthError carries a machine-readable Code, human Message, optional RetryAfter.
type AuthError struct {
	Code       string         `json:"code"`
	Message    string         `json:"message"`
	RetryAfter int            `json:"retry_after,omitempty"`
	Policy     map[string]any `json:"policy,omitempty"`
}

func (e *AuthError) Error() string {
	if e.RetryAfter > 0 {
		return fmt.Sprintf("%s: %s (retry after %ds)", e.Code, e.Message, e.RetryAfter)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func New(code, message string) *AuthError {
	return &AuthError{Code: code, Message: message}
}

func NewCooldown(message string, retryAfterSeconds int) *AuthError {
	return &AuthError{Code: CodeOTPCooldown, Message: message, RetryAfter: retryAfterSeconds}
}

func NewRateLimit(message string) *AuthError {
	return &AuthError{Code: CodeOTPRateLimit, Message: message}
}

func NewLoginRateLimit(retryAfterSeconds int) *AuthError {
	return &AuthError{Code: CodeLoginRateLimit, Message: "Too many sign-in attempts. Please try again later.", RetryAfter: retryAfterSeconds}
}

func NewDeviceLimit(message string, maxDevices int) *AuthError {
	return &AuthError{
		Code:    CodeDeviceLimitReached,
		Message: message,
		Policy:  map[string]any{"max_devices": maxDevices},
	}
}

func IsAuthError(err error) (*AuthError, bool) {
	var ae *AuthError
	if errors.As(err, &ae) {
		return ae, true
	}
	return nil, false
}

var (
	ErrMissingAPIKey     = New(CodeMissingAPIKey, "Missing API key")
	ErrInvalidAPIKey     = New(CodeInvalidAPIKey, "Invalid or expired API key")
	ErrInsufficientPerms = New(CodeInsufficientPerms, "API key does not have the required permission")
	ErrIPNotAllowed      = New(CodeIPNotAllowed, "Requests from this IP address are not allowed for this API key")
	ErrOriginNotAllowed  = New(CodeOriginNotAllowed, "Requests from this origin are not allowed for this API key")
	ErrProjectInactive   = New(CodeProjectInactive, "This project is archived or suspended")

	// Used by UserAuthMiddleware/OptionalUserAuthMiddleware (userauth.go) —
	// these three previously constructed a bare *fiber.Error at the call
	// site, which stopped compiling once respondUnauthorized/respondForbidden
	// (apikey.go) were changed to take *AuthError so their machine-readable
	// Code could be threaded through response.AuthError. Same 401 status and
	// message text as before; now with a real, switchable error.code.
	ErrMissingAccessToken   = New(CodeMissingAccessToken, "missing access token")
	ErrInvalidAccessToken   = New(CodeInvalidAccessToken, "invalid or expired access token")
	ErrTokenProjectMismatch = New(CodeTokenProjectMismatch, "token project mismatch")

	ErrEmailNotEnabled    = New(CodeEmailNotEnabled, "Email authentication is not enabled for this project")
	ErrPhoneNotEnabled    = New(CodePhoneNotEnabled, "Phone authentication is not enabled for this project")
	ErrEmailAlreadyExists = New(CodeEmailAlreadyExists, "An account with this email already exists")
	ErrPhoneAlreadyExists = New(CodePhoneAlreadyExists, "An account with this phone number already exists")
	ErrInvalidCredentials = New(CodeInvalidCredentials, "Invalid email or password")
	ErrAccountDisabled    = New(CodeAccountDisabled, "This account has been disabled")
	ErrAccountNotFound    = New(CodeAccountNotFound, "Account not found")
	ErrEmailNotVerified   = New(CodeEmailNotVerified, "Email address has not been verified")
	ErrPhoneNotVerified   = New(CodePhoneNotVerified, "Phone number has not been verified")

	ErrOTPNotFound              = New(CodeOTPNotFound, "OTP not found or already used")
	ErrInvalidOTPPurpose        = New(CodeInvalidOTPPurpose, "Unsupported OTP purpose for this channel")
	ErrReauthenticationRequired = New(CodeReauthenticationRequired, "Sign in again before changing this contact")
	ErrRegistrationDisabled     = New(CodeRegistrationDisabled, "Registration is disabled for this project")
	ErrOTPExpired               = New(CodeOTPExpired, "OTP has expired")
	ErrOTPInvalid               = New(CodeOTPInvalid, "OTP code is invalid")
	ErrOTPMaxAttempts           = New(CodeOTPMaxAttempts, "Too many incorrect attempts — request a new code")
	ErrOTPProviderMissing       = New(CodeOTPProviderMissing, "No active SMS/email integration configured for this project")

	ErrSessionNotFound = New(CodeSessionNotFound, "Session not found or expired")
	ErrSessionExpired  = New(CodeSessionExpired, "Refresh token has expired")
	ErrSessionRevoked  = New(CodeSessionRevoked, "Session has been revoked")

	ErrUserNotFound      = New(CodeAccountNotFound, "User not found")
	ErrOAuthNotSupported = New("OAUTH_NOT_CONFIGURED", "OAuth provider not yet configured")

	ErrHighRiskLogin    = New(CodeHighRiskLogin, "Login blocked due to high risk score")
	ErrImpossibleTravel = New(CodeImpossibleTravel, "Impossible travel detected — please verify your identity")

	// ── Messaging pipeline (see CodeTemplateNotConfigured etc. above) ──────────
	ErrTemplateNotConfigured    = New(CodeTemplateNotConfigured, "This notification is not configured for this project — the template is missing or disabled")
	ErrIntegrationNotConfigured = New(CodeIntegrationNotConfigured, "No active email/SMS integration configured for this project")
	ErrDeliveryFailed           = New(CodeDeliveryFailed, "The message could not be delivered by the configured provider")
)
