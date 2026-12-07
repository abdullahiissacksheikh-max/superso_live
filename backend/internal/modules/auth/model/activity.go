package model

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// EventType is the type of authentication event recorded in the audit log.
type EventType string

const (
	// ── Core auth events ─────────────────────────────────────────────────────
	EventRegister       EventType = "register"
	EventLogin          EventType = "login"
	EventLogout         EventType = "logout"
	EventRefreshToken   EventType = "refresh_token"

	// ── Verification events ───────────────────────────────────────────────────
	EventEmailVerified EventType = "email_verified"
	EventPhoneVerified EventType = "phone_verified"
	EventOTPSent       EventType = "otp_sent"
	EventOTPVerified   EventType = "otp_verified"
	EventVerificationSent EventType = "verification_sent"

	// ── Password events ───────────────────────────────────────────────────────
	EventForgotPassword  EventType = "forgot_password"
	EventPasswordReset   EventType = "password_reset"
	EventPasswordChanged EventType = "password_changed"

	// ── Email / phone change events ───────────────────────────────────────────
	EventEmailChangeInit EventType = "email_change_initiated"
	EventEmailChanged    EventType = "email_changed"
	EventPhoneChangeInit EventType = "phone_change_initiated"
	EventPhoneChanged    EventType = "phone_changed"

	// ── OAuth events ──────────────────────────────────────────────────────────
	EventGoogleLogin   EventType = "google_login"
	EventFacebookLogin EventType = "facebook_login"

	// ── Account lifecycle events ──────────────────────────────────────────────
	EventAccountDisabled EventType = "account_disabled"
	// EventProfileUpdatedByOwner records an owner edit; metadata lists the
	// changed field names and the acting admin, never the values.
	EventProfileUpdatedByOwner EventType = "profile_updated_by_owner"
	EventAccountEnabled  EventType = "account_enabled"

	// ── Session events ────────────────────────────────────────────────────────
	EventSessionRevoked  EventType = "session_revoked"
	EventSessionsRevoked EventType = "sessions_revoked" // bulk revocation

	// ── Device security events ────────────────────────────────────────────────
	EventNewDevice             EventType = "new_device"
	EventTrustedDeviceAdded    EventType = "trusted_device_added"
	EventTrustedDeviceRemoved  EventType = "trusted_device_removed"
	EventImpossibleTravel      EventType = "impossible_travel"
)

// AuthActivity is an immutable audit-log entry for a single authentication event.
type AuthActivity struct {
	ID        uuid.UUID       `json:"id"`
	UserID    uuid.UUID       `json:"user_id"`
	ProjectID uuid.UUID       `json:"project_id"`
	EventType EventType       `json:"event_type"`
	IPAddress string          `json:"ip_address"`
	UserAgent string          `json:"user_agent"`
	Metadata  json.RawMessage `json:"metadata,omitempty"`
	CreatedAt time.Time       `json:"created_at"`
}
