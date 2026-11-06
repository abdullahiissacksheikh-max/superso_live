package model

import (
	"time"

	"github.com/google/uuid"
)

// TemplateType enumerates all supported email and SMS template types.
type TemplateType string

const (
	// ── Email templates ───────────────────────────────────────────────────────
	TemplateEmailVerification TemplateType = "email_verification"
	TemplatePasswordReset     TemplateType = "password_reset"
	TemplateEmailChange       TemplateType = "email_change"
	TemplateWelcome           TemplateType = "welcome"
	TemplateLoginAlert        TemplateType = "login_alert"
	TemplateOTPEmail          TemplateType = "otp_email"

	// ── SMS templates ─────────────────────────────────────────────────────────
	// Only these five SMS template types are supported.
	TemplateOTPSMS           TemplateType = "otp_sms"
	TemplateForgotPasswordSMS TemplateType = "forgot_password_sms"
	TemplatePhoneChangeSMS   TemplateType = "phone_change_sms"
	TemplateWelcomeSMS       TemplateType = "welcome_sms"
	TemplateLoginAlertSMS    TemplateType = "login_alert_sms"
)

// AllTemplateTypes returns every supported template type in display order.
func AllTemplateTypes() []TemplateType {
	return []TemplateType{
		// Email
		TemplateEmailVerification,
		TemplatePasswordReset,
		TemplateEmailChange,
		TemplateWelcome,
		TemplateLoginAlert,
		TemplateOTPEmail,
		// SMS
		TemplateOTPSMS,
		TemplateForgotPasswordSMS,
		TemplatePhoneChangeSMS,
		TemplateWelcomeSMS,
		TemplateLoginAlertSMS,
	}
}

// TemplateLabel returns a human-readable label for a template type.
func TemplateLabel(t TemplateType) string {
	switch t {
	case TemplateEmailVerification:
		return "Email Verification"
	case TemplatePasswordReset:
		return "Password Reset"
	case TemplateEmailChange:
		return "Email Change"
	case TemplateWelcome:
		return "Welcome Email"
	case TemplateLoginAlert:
		return "Login Alert"
	case TemplateOTPEmail:
		return "OTP Email"
	case TemplateOTPSMS:
		return "OTP SMS"
	case TemplateForgotPasswordSMS:
		return "Forgot Password SMS"
	case TemplatePhoneChangeSMS:
		return "Phone Change SMS"
	case TemplateWelcomeSMS:
		return "Welcome SMS"
	case TemplateLoginAlertSMS:
		return "Login Alert SMS"
	default:
		return string(t)
	}
}

// TemplateChannel indicates delivery channel for a given template type.
func TemplateChannel(t TemplateType) string {
	switch t {
	case TemplateOTPSMS,
		TemplateForgotPasswordSMS,
		TemplatePhoneChangeSMS,
		TemplateWelcomeSMS,
		TemplateLoginAlertSMS:
		return "sms"
	default:
		return "email"
	}
}

// AuthTemplate stores a per-project email or SMS template.
type AuthTemplate struct {
	ID            uuid.UUID    `json:"id"`
	ProjectID     uuid.UUID    `json:"project_id"`
	Type          TemplateType `json:"type"`
	Subject       *string      `json:"subject"` // nil for SMS templates
	Body          string       `json:"body"`
	IsCustom      bool         `json:"is_custom"`
	Enabled       bool         `json:"enabled"`
	IntegrationID *uuid.UUID   `json:"integration_id"` // which integration delivers this template
	CreatedAt     time.Time    `json:"created_at"`
	UpdatedAt     time.Time    `json:"updated_at"`
}
