package model

import (
	"time"

	"github.com/google/uuid"
)

// NotificationEvent represents all auth event types that can trigger notifications.
// These are the canonical event type strings used in auth_notification_policy.
const (
	// Auth lifecycle events
	NotifEventLogin            = "user.login"
	NotifEventRegister         = "user.register"
	NotifEventLogout           = "user.logout"

	// Email / phone verification
	NotifEventEmailVerified    = "user.email_verified"
	NotifEventPhoneVerified    = "user.phone_verified"

	// Password events
	NotifEventPasswordChanged  = "user.password_changed"
	NotifEventPasswordReset    = "user.password_reset"

	// OTP events
	NotifEventOTPSent          = "user.otp_sent"
	NotifEventOTPFailed        = "user.otp_failed"

	// Device events
	NotifEventNewDevice        = "user.new_device"
	NotifEventDeviceTrusted    = "user.device_trusted"
	NotifEventDeviceRemoved    = "user.device_removed"

	// Session events
	NotifEventSessionRevoked   = "user.session_revoked"
	NotifEventSessionCreated   = "user.session_created"

	// Security events
	NotifEventHighRiskLogin     = "user.security.high_risk"
	NotifEventImpossibleTravel  = "user.impossible_travel"
	NotifEventAccountLocked     = "user.account_locked"
	NotifEventAccountDisabled   = "user.account_disabled"
)

// AllNotificationEvents is the canonical ordered list of all event types
// that can be configured in the Notification Policy Center.
var AllNotificationEvents = []string{
	NotifEventLogin,
	NotifEventRegister,
	NotifEventLogout,
	NotifEventEmailVerified,
	NotifEventPhoneVerified,
	NotifEventPasswordChanged,
	NotifEventPasswordReset,
	NotifEventOTPSent,
	NotifEventOTPFailed,
	NotifEventNewDevice,
	NotifEventDeviceTrusted,
	NotifEventDeviceRemoved,
	NotifEventSessionRevoked,
	NotifEventSessionCreated,
	NotifEventHighRiskLogin,
	NotifEventImpossibleTravel,
	NotifEventAccountLocked,
	NotifEventAccountDisabled,
}

// NotificationEventLabel returns a human-readable label for each event type.
var NotificationEventLabel = map[string]string{
	NotifEventLogin:           "User Login",
	NotifEventRegister:        "User Registration",
	NotifEventLogout:          "User Logout",
	NotifEventEmailVerified:   "Email Verified",
	NotifEventPhoneVerified:   "Phone Verified",
	NotifEventPasswordChanged: "Password Changed",
	NotifEventPasswordReset:   "Password Reset",
	NotifEventOTPSent:         "OTP Sent",
	NotifEventOTPFailed:       "OTP Failed",
	NotifEventNewDevice:       "New Device Login",
	NotifEventDeviceTrusted:   "Device Trusted",
	NotifEventDeviceRemoved:   "Device Removed",
	NotifEventSessionRevoked:  "Session Revoked",
	NotifEventSessionCreated:  "Session Created",
	NotifEventHighRiskLogin:   "High Risk Login",
	NotifEventImpossibleTravel:"Impossible Travel",
	NotifEventAccountLocked:   "Account Locked",
	NotifEventAccountDisabled: "Account Disabled",
}

// NotificationPolicy is one row per (project, event_type).
// The backend reads this to decide which channels to notify — SDK never opts in.
type NotificationPolicy struct {
	ID          uuid.UUID `json:"id"`
	ProjectID   uuid.UUID `json:"project_id"`
	EventType   string    `json:"event_type"`
	SendEmail   bool      `json:"send_email"`
	SendSMS     bool      `json:"send_sms"`
	SendPush    bool      `json:"send_push"`
	SendWebhook bool      `json:"send_webhook"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// DefaultNotificationPolicies returns the production-safe defaults for all events.
// Most notifications are off by default; new_device and impossible_travel default on.
func DefaultNotificationPolicies(projectID uuid.UUID) []*NotificationPolicy {
	on := func(event string, email, sms bool) *NotificationPolicy {
		return &NotificationPolicy{ProjectID: projectID, EventType: event, SendEmail: email, SendSMS: sms}
	}
	return []*NotificationPolicy{
		on(NotifEventLogin,            false, false),
		on(NotifEventRegister,         false, false),
		on(NotifEventLogout,           false, false),
		on(NotifEventEmailVerified,    false, false),
		on(NotifEventPhoneVerified,    false, false),
		on(NotifEventPasswordChanged,  true,  false),
		on(NotifEventPasswordReset,    true,  false),
		on(NotifEventOTPSent,          false, false),
		on(NotifEventOTPFailed,        false, false),
		on(NotifEventNewDevice,        true,  false),
		on(NotifEventDeviceTrusted,    false, false),
		on(NotifEventDeviceRemoved,    false, false),
		on(NotifEventSessionRevoked,   false, false),
		on(NotifEventSessionCreated,   false, false),
		on(NotifEventHighRiskLogin,    true,  false),
		on(NotifEventImpossibleTravel, true,  false),
		on(NotifEventAccountLocked,    true,  false),
		on(NotifEventAccountDisabled,  true,  false),
	}
}

// ── Template Resolver ─────────────────────────────────────────────────────────
// Maps (event_type, channel) → TemplateType so nothing is hardcoded in handlers.

// ResolveTemplate returns the TemplateType to use for the given event and channel.
// Returns empty string if no template maps to this combination.
func ResolveTemplate(eventType, channel string) TemplateType {
	type key struct{ event, channel string }
	m := map[key]TemplateType{
		{NotifEventLogin,            "email"}: TemplateLoginAlert,
		{NotifEventLogin,            "sms"}:   TemplateLoginAlertSMS,
		{NotifEventNewDevice,        "email"}: TemplateLoginAlert,
		{NotifEventNewDevice,        "sms"}:   TemplateLoginAlertSMS,
		{NotifEventHighRiskLogin,    "email"}: TemplateLoginAlert,
		{NotifEventHighRiskLogin,    "sms"}:   TemplateLoginAlertSMS,
		{NotifEventImpossibleTravel, "email"}: TemplateLoginAlert,
		{NotifEventImpossibleTravel, "sms"}:   TemplateLoginAlertSMS,
		{NotifEventPasswordChanged,  "email"}: TemplateLoginAlert,    // reuse login alert for now
		{NotifEventPasswordReset,    "email"}: TemplatePasswordReset,
		{NotifEventPasswordReset,    "sms"}:   TemplateForgotPasswordSMS,
		{NotifEventEmailVerified,    "email"}: TemplateEmailVerification,
		{NotifEventRegister,         "email"}: TemplateWelcome,
		{NotifEventRegister,         "sms"}:   TemplateWelcomeSMS,
	}
	return m[key{eventType, channel}]
}
