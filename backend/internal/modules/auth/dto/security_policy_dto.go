package dto

import (
	"time"

	"superso.io/core/internal/modules/auth/model"
)

// ── Security Policy DTOs ──────────────────────────────────────────────────────

// UpdateSecurityPolicyRequest is the payload for PUT /auth/settings/security.
type UpdateSecurityPolicyRequest struct {
	// Session Policy
	SessionMode          string  `json:"session_mode"`
	SessionMaxDevices    *int    `json:"session_max_devices"`
	SessionLimitBehavior string  `json:"session_limit_behavior"`
	SessionLimitMessage  string  `json:"session_limit_message"`

	// Password Change Policy
	PwdChangeLogoutOthers  bool `json:"pwd_change_logout_others"`
	PwdChangeLogoutAll     bool `json:"pwd_change_logout_all"`
	PwdChangeRevokeTokens  bool `json:"pwd_change_revoke_tokens"`
	PwdChangeRemoveTrusted bool `json:"pwd_change_remove_trusted"`
	PwdChangeRequireLogin  bool `json:"pwd_change_require_login"`
	PwdChangeSendEmail     bool `json:"pwd_change_send_email"`
	PwdChangeSendSMS       bool `json:"pwd_change_send_sms"`
	PwdChangeLogEvent      bool `json:"pwd_change_log_event"`

	// Trusted Device Policy
	TrustedDevicesEnabled        bool   `json:"trusted_devices_enabled"`
	TrustedDevicesMax            *int   `json:"trusted_devices_max"`
	TrustedDeviceLifetime        string `json:"trusted_device_lifetime"`
	TrustedDeviceRequireOTPNew   bool   `json:"trusted_device_require_otp_new"`
	TrustedDeviceSkipOTPTrusted  bool   `json:"trusted_device_skip_otp_trusted"`
	TrustedDeviceRequirePassword bool   `json:"trusted_device_require_password"`
	TrustedDeviceAllowRemove     bool   `json:"trusted_device_allow_remove"`
	TrustedDeviceAllowRename     bool   `json:"trusted_device_allow_rename"`
	TrustedDeviceAdminRevoke     bool   `json:"trusted_device_admin_revoke"`

	// Device Fingerprint Policy
	FingerprintEnabled         bool `json:"fingerprint_enabled"`
	FingerprintStoreIP         bool `json:"fingerprint_store_ip"`
	FingerprintStoreLocation   bool `json:"fingerprint_store_location"`
	FingerprintStoreSDK        bool `json:"fingerprint_store_sdk"`
	FingerprintSurvivesRefresh bool `json:"fingerprint_survives_refresh"`

	// New Device Login
	NewDeviceSendEmail     bool `json:"new_device_send_email"`
	NewDeviceSendSMS       bool `json:"new_device_send_sms"`
	NewDeviceLogEvent      bool `json:"new_device_log_event"`
	NewDeviceMarkUntrusted bool `json:"new_device_mark_untrusted"`

	// Impossible Travel
	ImpossibleTravelEnabled        bool `json:"impossible_travel_enabled"`
	ImpossibleTravelWindowMinutes  int  `json:"impossible_travel_window_minutes"`
	ImpossibleTravelSendEmail      bool `json:"impossible_travel_send_email"`
	ImpossibleTravelSendSMS        bool `json:"impossible_travel_send_sms"`
	ImpossibleTravelRequireOTP     bool `json:"impossible_travel_require_otp"`
	ImpossibleTravelRequireReauth  bool `json:"impossible_travel_require_reauth"`

	// Risk Engine
	RiskEngineEnabled  bool `json:"risk_engine_enabled"`
	RiskHighRequireOTP bool `json:"risk_high_require_otp"`
	RiskHighNotifyUser bool `json:"risk_high_notify_user"`
	RiskHighLogEvent   bool `json:"risk_high_log_event"`

	// Login Alerts
	LoginAlertEmail       bool `json:"login_alert_email"`
	LoginAlertSMS         bool `json:"login_alert_sms"`
	LoginAlertTrustedOnly bool `json:"login_alert_trusted_only"`

	// Refresh Token Policy
	RefreshTokenRotation             bool `json:"refresh_token_rotation"`
	RefreshTokenReuseIntervalSeconds int  `json:"refresh_token_reuse_interval_seconds"`
}

// SecurityPolicyResponse is the public API shape of a SecurityPolicy.
type SecurityPolicyResponse struct {
	ID        string `json:"id"`
	ProjectID string `json:"project_id"`

	SessionMode          string `json:"session_mode"`
	SessionMaxDevices    *int   `json:"session_max_devices"`
	SessionLimitBehavior string `json:"session_limit_behavior"`
	SessionLimitMessage  string `json:"session_limit_message"`

	PwdChangeLogoutOthers  bool `json:"pwd_change_logout_others"`
	PwdChangeLogoutAll     bool `json:"pwd_change_logout_all"`
	PwdChangeRevokeTokens  bool `json:"pwd_change_revoke_tokens"`
	PwdChangeRemoveTrusted bool `json:"pwd_change_remove_trusted"`
	PwdChangeRequireLogin  bool `json:"pwd_change_require_login"`
	PwdChangeSendEmail     bool `json:"pwd_change_send_email"`
	PwdChangeSendSMS       bool `json:"pwd_change_send_sms"`
	PwdChangeLogEvent      bool `json:"pwd_change_log_event"`

	TrustedDevicesEnabled        bool   `json:"trusted_devices_enabled"`
	TrustedDevicesMax            *int   `json:"trusted_devices_max"`
	TrustedDeviceLifetime        string `json:"trusted_device_lifetime"`
	TrustedDeviceRequireOTPNew   bool   `json:"trusted_device_require_otp_new"`
	TrustedDeviceSkipOTPTrusted  bool   `json:"trusted_device_skip_otp_trusted"`
	TrustedDeviceRequirePassword bool   `json:"trusted_device_require_password"`
	TrustedDeviceAllowRemove     bool   `json:"trusted_device_allow_remove"`
	TrustedDeviceAllowRename     bool   `json:"trusted_device_allow_rename"`
	TrustedDeviceAdminRevoke     bool   `json:"trusted_device_admin_revoke"`

	FingerprintEnabled         bool `json:"fingerprint_enabled"`
	FingerprintStoreIP         bool `json:"fingerprint_store_ip"`
	FingerprintStoreLocation   bool `json:"fingerprint_store_location"`
	FingerprintStoreSDK        bool `json:"fingerprint_store_sdk"`
	FingerprintSurvivesRefresh bool `json:"fingerprint_survives_refresh"`

	NewDeviceSendEmail     bool `json:"new_device_send_email"`
	NewDeviceSendSMS       bool `json:"new_device_send_sms"`
	NewDeviceLogEvent      bool `json:"new_device_log_event"`
	NewDeviceMarkUntrusted bool `json:"new_device_mark_untrusted"`

	ImpossibleTravelEnabled       bool `json:"impossible_travel_enabled"`
	ImpossibleTravelWindowMinutes int  `json:"impossible_travel_window_minutes"`
	ImpossibleTravelSendEmail     bool `json:"impossible_travel_send_email"`
	ImpossibleTravelSendSMS       bool `json:"impossible_travel_send_sms"`
	ImpossibleTravelRequireOTP    bool `json:"impossible_travel_require_otp"`
	ImpossibleTravelRequireReauth bool `json:"impossible_travel_require_reauth"`

	RiskEngineEnabled  bool `json:"risk_engine_enabled"`
	RiskHighRequireOTP bool `json:"risk_high_require_otp"`
	RiskHighNotifyUser bool `json:"risk_high_notify_user"`
	RiskHighLogEvent   bool `json:"risk_high_log_event"`

	LoginAlertEmail       bool `json:"login_alert_email"`
	LoginAlertSMS         bool `json:"login_alert_sms"`
	LoginAlertTrustedOnly bool `json:"login_alert_trusted_only"`

	RefreshTokenRotation             bool `json:"refresh_token_rotation"`
	RefreshTokenReuseIntervalSeconds int  `json:"refresh_token_reuse_interval_seconds"`

	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// ToSecurityPolicyResponse converts the domain model to the response DTO.
func ToSecurityPolicyResponse(p *model.SecurityPolicy) SecurityPolicyResponse {
	return SecurityPolicyResponse{
		ID:        p.ID.String(),
		ProjectID: p.ProjectID.String(),

		SessionMode:          string(p.SessionMode),
		SessionMaxDevices:    p.SessionMaxDevices,
		SessionLimitBehavior: string(p.SessionLimitBehavior),
		SessionLimitMessage:  p.SessionLimitMessage,

		PwdChangeLogoutOthers:  p.PwdChangeLogoutOthers,
		PwdChangeLogoutAll:     p.PwdChangeLogoutAll,
		PwdChangeRevokeTokens:  p.PwdChangeRevokeTokens,
		PwdChangeRemoveTrusted: p.PwdChangeRemoveTrusted,
		PwdChangeRequireLogin:  p.PwdChangeRequireLogin,
		PwdChangeSendEmail:     p.PwdChangeSendEmail,
		PwdChangeSendSMS:       p.PwdChangeSendSMS,
		PwdChangeLogEvent:      p.PwdChangeLogEvent,

		TrustedDevicesEnabled:        p.TrustedDevicesEnabled,
		TrustedDevicesMax:            p.TrustedDevicesMax,
		TrustedDeviceLifetime:        string(p.TrustedDeviceLifetime),
		TrustedDeviceRequireOTPNew:   p.TrustedDeviceRequireOTPNew,
		TrustedDeviceSkipOTPTrusted:  p.TrustedDeviceSkipOTPTrusted,
		TrustedDeviceRequirePassword: p.TrustedDeviceRequirePassword,
		TrustedDeviceAllowRemove:     p.TrustedDeviceAllowRemove,
		TrustedDeviceAllowRename:     p.TrustedDeviceAllowRename,
		TrustedDeviceAdminRevoke:     p.TrustedDeviceAdminRevoke,

		FingerprintEnabled:         p.FingerprintEnabled,
		FingerprintStoreIP:         p.FingerprintStoreIP,
		FingerprintStoreLocation:   p.FingerprintStoreLocation,
		FingerprintStoreSDK:        p.FingerprintStoreSDK,
		FingerprintSurvivesRefresh: p.FingerprintSurvivesRefresh,

		NewDeviceSendEmail:     p.NewDeviceSendEmail,
		NewDeviceSendSMS:       p.NewDeviceSendSMS,
		NewDeviceLogEvent:      p.NewDeviceLogEvent,
		NewDeviceMarkUntrusted: p.NewDeviceMarkUntrusted,

		ImpossibleTravelEnabled:       p.ImpossibleTravelEnabled,
		ImpossibleTravelWindowMinutes: p.ImpossibleTravelWindowMinutes,
		ImpossibleTravelSendEmail:     p.ImpossibleTravelSendEmail,
		ImpossibleTravelSendSMS:       p.ImpossibleTravelSendSMS,
		ImpossibleTravelRequireOTP:    p.ImpossibleTravelRequireOTP,
		ImpossibleTravelRequireReauth: p.ImpossibleTravelRequireReauth,

		RiskEngineEnabled:  p.RiskEngineEnabled,
		RiskHighRequireOTP: p.RiskHighRequireOTP,
		RiskHighNotifyUser: p.RiskHighNotifyUser,
		RiskHighLogEvent:   p.RiskHighLogEvent,

		LoginAlertEmail:       p.LoginAlertEmail,
		LoginAlertSMS:         p.LoginAlertSMS,
		LoginAlertTrustedOnly: p.LoginAlertTrustedOnly,

		RefreshTokenRotation:             p.RefreshTokenRotation,
		RefreshTokenReuseIntervalSeconds: p.RefreshTokenReuseIntervalSeconds,

		CreatedAt: p.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt: p.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

// ── User Security Override DTOs ───────────────────────────────────────────────

// UpsertUserSecurityOverrideRequest is the payload for PUT /auth/users/:userId/security.
type UpsertUserSecurityOverrideRequest struct {
	SessionMode           *string `json:"session_mode"`
	SessionMaxDevices     *int    `json:"session_max_devices"`
	TrustedDevicesEnabled *bool   `json:"trusted_devices_enabled"`
	TrustedDevicesMax     *int    `json:"trusted_devices_max"`
	AccessTokenMinutes    *int    `json:"access_token_minutes"`
	RefreshTokenDays      *int    `json:"refresh_token_days"`
	SessionTimeoutMinutes *int    `json:"session_timeout_minutes"`
	AllowBypassOTP        bool    `json:"allow_bypass_otp"`
	AllowMultipleSessions bool    `json:"allow_multiple_sessions"`
	// ExpiresAt in RFC3339. Empty string or omitted = permanent.
	ExpiresAt *string `json:"expires_at"`
}

// UserSecurityOverrideResponse is the public API shape.
type UserSecurityOverrideResponse struct {
	ID        string `json:"id"`
	UserID    string `json:"user_id"`
	ProjectID string `json:"project_id"`

	SessionMode           *string `json:"session_mode"`
	SessionMaxDevices     *int    `json:"session_max_devices"`
	TrustedDevicesEnabled *bool   `json:"trusted_devices_enabled"`
	TrustedDevicesMax     *int    `json:"trusted_devices_max"`
	AccessTokenMinutes    *int    `json:"access_token_minutes"`
	RefreshTokenDays      *int    `json:"refresh_token_days"`
	SessionTimeoutMinutes *int    `json:"session_timeout_minutes"`
	AllowBypassOTP        bool    `json:"allow_bypass_otp"`
	AllowMultipleSessions bool    `json:"allow_multiple_sessions"`
	ExpiresAt             *string `json:"expires_at"`
	Expired               bool    `json:"expired"`

	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// ToUserSecurityOverrideResponse converts the domain model to the response DTO.
func ToUserSecurityOverrideResponse(o *model.UserSecurityOverride) UserSecurityOverrideResponse {
	r := UserSecurityOverrideResponse{
		ID:        o.ID.String(),
		UserID:    o.UserID.String(),
		ProjectID: o.ProjectID.String(),

		SessionMode:           o.SessionMode,
		SessionMaxDevices:     o.SessionMaxDevices,
		TrustedDevicesEnabled: o.TrustedDevicesEnabled,
		TrustedDevicesMax:     o.TrustedDevicesMax,
		AccessTokenMinutes:    o.AccessTokenMinutes,
		RefreshTokenDays:      o.RefreshTokenDays,
		SessionTimeoutMinutes: o.SessionTimeoutMinutes,
		AllowBypassOTP:        o.AllowBypassOTP,
		AllowMultipleSessions: o.AllowMultipleSessions,
		Expired:               o.IsExpired(),

		CreatedAt: o.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt: o.UpdatedAt.UTC().Format(time.RFC3339),
	}
	if o.ExpiresAt != nil {
		s := o.ExpiresAt.UTC().Format(time.RFC3339)
		r.ExpiresAt = &s
	}
	return r
}
