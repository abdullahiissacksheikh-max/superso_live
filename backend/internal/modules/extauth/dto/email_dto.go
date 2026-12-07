package dto

// ── Register ──────────────────────────────────────────────────────────────────

// EmailRegisterRequest is the body for POST /v1/auth/email/register.
// Notification decisions (welcome email, verification email) are controlled
// by the project's Notification Policy — no SDK opt-in required.
type EmailRegisterRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// ── Login ─────────────────────────────────────────────────────────────────────

// EmailLoginOptions carries device enrichment hints so the server can generate
// a stable fingerprint and an accurate device name. Login alert decisions are
// controlled by the project's Notification Policy — no SDK opt-in required.
type EmailLoginOptions struct {
	AppVersion string `json:"appVersion,omitempty"`
	SDKVersion string `json:"sdkVersion,omitempty"`
	Platform   string `json:"platform,omitempty"`
	AcceptLang string `json:"acceptLang,omitempty"`
}

// EmailLoginRequest is the body for POST /v1/auth/email/login.
type EmailLoginRequest struct {
	Email    string            `json:"email"`
	Password string            `json:"password"`
	Options  EmailLoginOptions `json:"options"`
}

// ── Verification ──────────────────────────────────────────────────────────────

// SendVerificationRequest triggers re-sending of a verification OTP or link.
type SendVerificationRequest struct {
	Email string `json:"email"`
}

// VerifyEmailRequest completes email verification with the OTP code.
type VerifyEmailRequest struct {
	Email string `json:"email"`
	Code  string `json:"code"`
}

// ── Email change ──────────────────────────────────────────────────────────────

type ChangeEmailRequest struct {
	NewEmail string `json:"new_email"`
	Password string `json:"password"` // require current password for security
}

type ConfirmEmailChangeRequest struct {
	NewEmail string `json:"new_email"`
	Code     string `json:"code"`
}

// ── Password reset ────────────────────────────────────────────────────────────

// ForgotPasswordRequest is the body for POST /v1/auth/email/forgot-password.
// The backend always sends the reset code via email; SMS is governed by the
// project's Notification Policy (NotifEventPasswordReset).
type ForgotPasswordRequest struct {
	Email string `json:"email"`
}

type ResetPasswordRequest struct {
	Email       string `json:"email"`
	Code        string `json:"code"`
	NewPassword string `json:"new_password"`
}

// ── OTP Email ─────────────────────────────────────────────────────────────────

type SendEmailOTPRequest struct {
	Email   string `json:"email"`
	Purpose string `json:"purpose"` // "verify_email" | "email_login" | "reset_password"
}

type VerifyEmailOTPRequest struct {
	Email   string `json:"email"`
	Code    string `json:"code"`
	Purpose string `json:"purpose"`
}
