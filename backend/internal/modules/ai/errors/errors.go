// Package aierrors defines all sentinel errors for the AI Gateway module.
package aierrors

import "errors"

// ── Provider configuration errors ─────────────────────────────────────────────

var (
	// ErrProviderNotFound is returned when no matching provider row exists.
	ErrProviderNotFound = errors.New("ai provider not found")

	// ErrProviderDisabled is returned when the provider exists but is disabled.
	ErrProviderDisabled = errors.New("ai provider is disabled")

	// ErrProviderAPIKeyNotSet is returned when the provider has no encrypted API key.
	ErrProviderAPIKeyNotSet = errors.New("ai provider api key not configured")

	// ErrUnsupportedProvider is returned when an unknown provider name is supplied.
	ErrUnsupportedProvider = errors.New("unsupported ai provider")
)

// ── Request validation errors ─────────────────────────────────────────────────

var (
	// ErrMissingMessages is returned when the chat request has no messages.
	ErrMissingMessages = errors.New("messages are required")

	// ErrInvalidRole is returned when a message role is not system/user/assistant.
	ErrInvalidRole = errors.New("invalid message role; must be system, user, or assistant")

	// ErrMissingContent is returned when a message has no content.
	ErrMissingContent = errors.New("message content cannot be empty")
)

// ── Rate / limit errors ───────────────────────────────────────────────────────

var (
	// ErrDailyTokenLimitExceeded is returned when the project has hit its daily token cap.
	ErrDailyTokenLimitExceeded = errors.New("daily token limit exceeded")

	// ErrWeeklyTokenLimitExceeded is returned when the project has hit its weekly token cap.
	ErrWeeklyTokenLimitExceeded = errors.New("weekly token limit exceeded")

	// ErrMonthlyTokenLimitExceeded is returned when the project has hit its monthly token cap.
	ErrMonthlyTokenLimitExceeded = errors.New("monthly token limit exceeded")

	// ErrDailyRequestLimitExceeded is returned when the project has hit its daily request cap.
	ErrDailyRequestLimitExceeded = errors.New("daily request limit exceeded")
)

// ── Provider API errors ───────────────────────────────────────────────────────

var (
	// ErrProviderAPIError wraps upstream provider errors (authentication, rate-limit, etc.)
	ErrProviderAPIError = errors.New("ai provider api error")

	// ErrProviderTimeout is returned when the upstream provider does not respond in time.
	ErrProviderTimeout = errors.New("ai provider request timed out")

	// ErrProviderAuthFailed is returned when the provider rejects the API key.
	ErrProviderAuthFailed = errors.New("ai provider authentication failed")

	// ErrProviderRateLimited is returned when the upstream provider rate-limits the request.
	ErrProviderRateLimited = errors.New("ai provider rate limit reached")
)

// ── Limits CRUD errors ────────────────────────────────────────────────────────

var (
	// ErrLimitsNotFound is returned when no usage-limits row exists for a project.
	ErrLimitsNotFound = errors.New("ai usage limits not found")
)
