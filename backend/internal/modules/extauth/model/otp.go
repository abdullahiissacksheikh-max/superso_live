package model

import (
	"time"

	"github.com/google/uuid"
)

// OTPChannel is either email or sms.
type OTPChannel string

const (
	OTPChannelEmail OTPChannel = "email"
	OTPChannelSMS   OTPChannel = "sms"
)

// OTPPurpose identifies what the OTP is used for.
type OTPPurpose string

const (
	OTPPurposeVerifyEmail    OTPPurpose = "verify_email"
	OTPPurposeVerifyPhone    OTPPurpose = "verify_phone"
	OTPPurposeEmailLogin     OTPPurpose = "email_login"
	OTPPurposePhoneLogin     OTPPurpose = "phone_login"
	OTPPurposeResetPassword  OTPPurpose = "reset_password"
	OTPPurposeChangeEmail    OTPPurpose = "change_email"
	OTPPurposeChangePhone    OTPPurpose = "change_phone"
)

// AuthOTP is a one-time password record.
//
// CodeHash is always bcrypt(plaintext_code) — every purpose in this table is
// OTP-based (Enterprise v0.3.1 retired the link-based verification flow).
// TokenHash is legacy: it backed the retired link-token flow (sha256 of a
// URL-safe token) and is kept only because the column still exists in
// deployed databases. Nothing writes it going forward; it is always nil for
// records created after this version.
type AuthOTP struct {
	ID        uuid.UUID  `json:"id"`
	ProjectID uuid.UUID  `json:"project_id"`
	UserID    *uuid.UUID `json:"user_id"`
	Target    string     `json:"target"`    // email or phone
	Channel   OTPChannel `json:"channel"`
	CodeHash  string     `json:"-"`         // bcrypt(plaintext_code)
	TokenHash *string    `json:"-"`         // legacy — always nil going forward, see doc comment above
	Purpose   OTPPurpose `json:"purpose"`
	Attempts  int        `json:"attempts"`
	ExpiresAt time.Time  `json:"expires_at"`
	UsedAt    *time.Time `json:"used_at"`
	CreatedAt time.Time  `json:"created_at"`
}

// IsExpired reports whether the OTP has passed its expiry time.
func (o *AuthOTP) IsExpired() bool { return time.Now().UTC().After(o.ExpiresAt) }

// IsUsed reports whether the OTP has already been consumed.
func (o *AuthOTP) IsUsed() bool { return o.UsedAt != nil }
