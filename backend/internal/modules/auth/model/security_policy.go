package model

import (
	"time"

	"github.com/google/uuid"
)

// SessionMode controls how many concurrent sessions a user may hold.
type SessionMode string

const (
	SessionModeUnlimited SessionMode = "unlimited"
	SessionModeSingle    SessionMode = "single"
	SessionModeMax2      SessionMode = "max_2"
	SessionModeMax3      SessionMode = "max_3"
	SessionModeCustom    SessionMode = "custom"
)

// SessionLimitBehavior controls what happens when the session cap is reached.
type SessionLimitBehavior string

const (
	SessionLimitReject       SessionLimitBehavior = "reject"
	SessionLimitLogoutOldest SessionLimitBehavior = "logout_oldest"
	SessionLimitAskUser      SessionLimitBehavior = "ask_user"
)

// TrustedDeviceLifetime is how long a trust grant lasts.
type TrustedDeviceLifetime string

const (
	TrustedDevice30Days  TrustedDeviceLifetime = "30_days"
	TrustedDevice60Days  TrustedDeviceLifetime = "60_days"
	TrustedDevice90Days  TrustedDeviceLifetime = "90_days"
	TrustedDeviceForever TrustedDeviceLifetime = "forever"
)

// SecurityPolicy is the comprehensive per-project security configuration.
// One row per project; created automatically on first access.
type SecurityPolicy struct {
	ID        uuid.UUID `json:"id"`
	ProjectID uuid.UUID `json:"project_id"`

	// ── Session Policy ────────────────────────────────────────────────────────
	SessionMode          SessionMode          `json:"session_mode"`
	SessionMaxDevices    *int                 `json:"session_max_devices"`
	SessionLimitBehavior SessionLimitBehavior `json:"session_limit_behavior"`
	SessionLimitMessage  string               `json:"session_limit_message"`

	// ── Password Change Policy ────────────────────────────────────────────────
	PwdChangeLogoutOthers  bool `json:"pwd_change_logout_others"`
	PwdChangeLogoutAll     bool `json:"pwd_change_logout_all"`
	PwdChangeRevokeTokens  bool `json:"pwd_change_revoke_tokens"`
	PwdChangeRemoveTrusted bool `json:"pwd_change_remove_trusted"`
	PwdChangeRequireLogin  bool `json:"pwd_change_require_login"`
	PwdChangeSendEmail     bool `json:"pwd_change_send_email"`
	PwdChangeSendSMS       bool `json:"pwd_change_send_sms"`
	PwdChangeLogEvent      bool `json:"pwd_change_log_event"`

	// ── Trusted Device Policy ─────────────────────────────────────────────────
	TrustedDevicesEnabled        bool                  `json:"trusted_devices_enabled"`
	TrustedDevicesMax            *int                  `json:"trusted_devices_max"`
	TrustedDeviceLifetime        TrustedDeviceLifetime `json:"trusted_device_lifetime"`
	TrustedDeviceRequireOTPNew   bool                  `json:"trusted_device_require_otp_new"`
	TrustedDeviceSkipOTPTrusted  bool                  `json:"trusted_device_skip_otp_trusted"`
	TrustedDeviceRequirePassword bool                  `json:"trusted_device_require_password"`
	TrustedDeviceAllowRemove     bool                  `json:"trusted_device_allow_remove"`
	TrustedDeviceAllowRename     bool                  `json:"trusted_device_allow_rename"`
	TrustedDeviceAdminRevoke     bool                  `json:"trusted_device_admin_revoke"`

	// ── Device Fingerprint Policy ─────────────────────────────────────────────
	FingerprintEnabled         bool `json:"fingerprint_enabled"`
	FingerprintStoreIP         bool `json:"fingerprint_store_ip"`
	FingerprintStoreLocation   bool `json:"fingerprint_store_location"`
	FingerprintStoreSDK        bool `json:"fingerprint_store_sdk"`
	FingerprintSurvivesRefresh bool `json:"fingerprint_survives_refresh"`

	// ── New Device Login ──────────────────────────────────────────────────────
	NewDeviceSendEmail     bool `json:"new_device_send_email"`
	NewDeviceSendSMS       bool `json:"new_device_send_sms"`
	NewDeviceLogEvent      bool `json:"new_device_log_event"`
	NewDeviceMarkUntrusted bool `json:"new_device_mark_untrusted"`

	// ── Impossible Travel Detection ───────────────────────────────────────────
	ImpossibleTravelEnabled        bool `json:"impossible_travel_enabled"`
	ImpossibleTravelWindowMinutes  int  `json:"impossible_travel_window_minutes"`
	ImpossibleTravelSendEmail      bool `json:"impossible_travel_send_email"`
	ImpossibleTravelSendSMS        bool `json:"impossible_travel_send_sms"`
	ImpossibleTravelRequireOTP     bool `json:"impossible_travel_require_otp"`
	ImpossibleTravelRequireReauth  bool `json:"impossible_travel_require_reauth"`

	// ── Risk Engine ───────────────────────────────────────────────────────────
	RiskEngineEnabled  bool `json:"risk_engine_enabled"`
	RiskHighRequireOTP bool `json:"risk_high_require_otp"`
	RiskHighNotifyUser bool `json:"risk_high_notify_user"`
	RiskHighLogEvent   bool `json:"risk_high_log_event"`

	// ── Login Alerts ──────────────────────────────────────────────────────────
	LoginAlertEmail       bool `json:"login_alert_email"`
	LoginAlertSMS         bool `json:"login_alert_sms"`
	LoginAlertTrustedOnly bool `json:"login_alert_trusted_only"`

	// ── Refresh Token Policy ──────────────────────────────────────────────────
	RefreshTokenRotation              bool `json:"refresh_token_rotation"`
	RefreshTokenReuseIntervalSeconds  int  `json:"refresh_token_reuse_interval_seconds"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// DefaultSecurityPolicy returns production-safe defaults for a new project.
func DefaultSecurityPolicy(projectID uuid.UUID) *SecurityPolicy {
	return &SecurityPolicy{
		ProjectID:            projectID,
		SessionMode:          SessionModeUnlimited,
		SessionLimitBehavior: SessionLimitReject,
		SessionLimitMessage:  "Maximum devices reached.",

		PwdChangeLogoutOthers: true,
		PwdChangeRevokeTokens: true,
		PwdChangeSendEmail:    true,
		PwdChangeLogEvent:     true,

		TrustedDevicesEnabled:       true,
		TrustedDeviceLifetime:       TrustedDevice30Days,
		TrustedDeviceSkipOTPTrusted: true,
		TrustedDeviceAllowRemove:    true,
		TrustedDeviceAllowRename:    true,
		TrustedDeviceAdminRevoke:    true,

		FingerprintEnabled:         true,
		FingerprintStoreIP:         true,
		FingerprintStoreLocation:   true,
		FingerprintStoreSDK:        true,
		FingerprintSurvivesRefresh: true,

		NewDeviceSendEmail:     true,
		NewDeviceLogEvent:      true,
		NewDeviceMarkUntrusted: true,

		ImpossibleTravelEnabled:       true,
		ImpossibleTravelWindowMinutes: 90,
		ImpossibleTravelSendEmail:     true,

		RiskHighNotifyUser: true,
		RiskHighLogEvent:   true,

		RefreshTokenRotation: true,
	}
}
