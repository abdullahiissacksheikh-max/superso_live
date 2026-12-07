package model

import (
	"time"

	"github.com/google/uuid"
)

// OTPFormat controls the character set used when generating OTP codes.
type OTPFormat string

const (
	OTPFormatNumeric      OTPFormat = "numeric"
	OTPFormatAlphanumeric OTPFormat = "alphanumeric"
	OTPFormatAlpha        OTPFormat = "alpha" // uppercase letters A–Z only
)

// OTPPolicy contains every project-level setting that governs OTP generation,
// rate-limiting, abuse protection, and user-facing messaging.
// One row per project; created on first access via GetOrCreate.
type OTPPolicy struct {
	ID        uuid.UUID `json:"id"`
	ProjectID uuid.UUID `json:"project_id"`
	// Nil preserves the legacy shared limits for projects created before vNext.
	EmailPolicy *EmailOTPPolicy `json:"email_policy,omitempty"`

	// ── OTP generation ────────────────────────────────────────────────────────
	OTPLength        int       `json:"otp_length"`         // 4–8 digits
	OTPFormat        OTPFormat `json:"otp_format"`         // numeric | alphanumeric
	OTPExpiryMinutes int       `json:"otp_expiry_minutes"` // default 10

	// ── Verification limits ───────────────────────────────────────────────────
	MaxVerificationAttempts int `json:"max_verification_attempts"` // default 5
	LockDurationMinutes     int `json:"lock_duration_minutes"`     // default 30
	PermanentLockThreshold  int `json:"permanent_lock_threshold"`  // default 3 locks

	// ── Send-rate controls ────────────────────────────────────────────────────
	MinResendIntervalSeconds int `json:"min_resend_interval_seconds"` // default 60
	MaxPerMinute             int `json:"max_per_minute"`              // default 3
	MaxPerHour               int `json:"max_per_hour"`                // default 10
	MaxPerDay                int `json:"max_per_day"`                 // default 20

	// ── Per-target rate limits ────────────────────────────────────────────────
	MaxPerIPPerHour     int `json:"max_per_ip_per_hour"`     // default 10
	MaxPerEmailPerHour  int `json:"max_per_email_per_hour"`  // default 5
	MaxPerPhonePerHour  int `json:"max_per_phone_per_hour"`  // default 5
	MaxPerDevicePerHour int `json:"max_per_device_per_hour"` // default 10

	// ── User-facing messages ──────────────────────────────────────────────────
	RateLimitMessage string `json:"rate_limit_message"`
	CooldownMessage  string `json:"cooldown_message"`
	LockMessage      string `json:"lock_message"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// EmailOTPPolicy overrides only email challenge limits. SMS keeps the legacy
// project policy. This is stored with that policy, so no second settings owner
// or conflicting dashboard control exists.
type EmailOTPPolicy struct {
	ProjectHourCap           int `json:"project_hour_cap,omitempty"`
	ProjectDayCap            int `json:"project_day_cap,omitempty"`
	ProjectMonthCap          int `json:"project_month_cap,omitempty"`
	ExpiryMinutes            int `json:"expiry_minutes"`
	MaxVerificationAttempts  int `json:"max_verification_attempts"`
	LockDurationMinutes      int `json:"lock_duration_minutes"`
	MinResendIntervalSeconds int `json:"min_resend_interval_seconds"`
	MaxPerMinute             int `json:"max_per_minute"`
	MaxPerHour               int `json:"max_per_hour"`
	MaxPerDay                int `json:"max_per_day"`
	MaxPerIPPerHour          int `json:"max_per_ip_per_hour"`
	MaxPerEmailPerHour       int `json:"max_per_email_per_hour"`
	MaxPerDevicePerHour      int `json:"max_per_device_per_hour"`
}

func DefaultEmailOTPPolicy() *EmailOTPPolicy {
	return &EmailOTPPolicy{ExpiryMinutes: 10, MaxVerificationAttempts: 5, LockDurationMinutes: 60,
		MinResendIntervalSeconds: 30, MaxPerMinute: 6, MaxPerHour: 30, MaxPerDay: 100,
		MaxPerIPPerHour: 30, MaxPerEmailPerHour: 6, MaxPerDevicePerHour: 30}
}

// ForChannel returns a detached effective policy. Existing projects with no
// email override retain their previous behavior until the owner saves one.
func (p *OTPPolicy) ForChannel(channel string) *OTPPolicy {
	copy := *p
	if channel != "email" || p.EmailPolicy == nil {
		return &copy
	}
	e := p.EmailPolicy
	copy.OTPExpiryMinutes = e.ExpiryMinutes
	copy.MaxVerificationAttempts = e.MaxVerificationAttempts
	copy.LockDurationMinutes = e.LockDurationMinutes
	copy.MinResendIntervalSeconds = e.MinResendIntervalSeconds
	copy.MaxPerMinute = e.MaxPerMinute
	copy.MaxPerHour = e.MaxPerHour
	copy.MaxPerDay = e.MaxPerDay
	copy.MaxPerIPPerHour = e.MaxPerIPPerHour
	copy.MaxPerEmailPerHour = e.MaxPerEmailPerHour
	copy.MaxPerDevicePerHour = e.MaxPerDevicePerHour
	return &copy
}

// DefaultOTPPolicy returns a production-safe OTP policy for a new project.
func DefaultOTPPolicy(projectID uuid.UUID) *OTPPolicy {
	return &OTPPolicy{
		ProjectID:                projectID,
		EmailPolicy:              DefaultEmailOTPPolicy(),
		OTPLength:                6,
		OTPFormat:                OTPFormatNumeric,
		OTPExpiryMinutes:         10,
		MaxVerificationAttempts:  5,
		LockDurationMinutes:      30,
		PermanentLockThreshold:   3,
		MinResendIntervalSeconds: 60,
		MaxPerMinute:             3,
		MaxPerHour:               10,
		MaxPerDay:                20,
		MaxPerIPPerHour:          10,
		MaxPerEmailPerHour:       5,
		MaxPerPhonePerHour:       5,
		MaxPerDevicePerHour:      10,
		RateLimitMessage:         "Too many requests. Please try again later.",
		CooldownMessage:          "Please wait before requesting a new code.",
		LockMessage:              "Too many failed attempts. Please try again later.",
	}
}

// ExpiryDuration returns the OTP expiry as a time.Duration.
func (p *OTPPolicy) ExpiryDuration() time.Duration {
	if p.OTPExpiryMinutes <= 0 {
		return 10 * time.Minute
	}
	return time.Duration(p.OTPExpiryMinutes) * time.Minute
}

// LockDuration returns the temporary lock duration as a time.Duration.
func (p *OTPPolicy) LockDuration() time.Duration {
	if p.LockDurationMinutes <= 0 {
		return 30 * time.Minute
	}
	return time.Duration(p.LockDurationMinutes) * time.Minute
}

// ResendCooldown returns the minimum resend interval as a time.Duration.
func (p *OTPPolicy) ResendCooldown() time.Duration {
	if p.MinResendIntervalSeconds <= 0 {
		return 60 * time.Second
	}
	return time.Duration(p.MinResendIntervalSeconds) * time.Second
}
