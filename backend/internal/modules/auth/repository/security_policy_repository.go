package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
	authErrors "superso.io/core/internal/modules/auth/errors"
	"superso.io/core/internal/modules/auth/model"
)

// SecurityPolicyRepository defines persistence for the project security policy.
type SecurityPolicyRepository interface {
	// GetOrCreate returns the policy for a project, inserting defaults if absent.
	GetOrCreate(ctx context.Context, projectID uuid.UUID) (*model.SecurityPolicy, error)
	// Update replaces the policy for a project (must already exist).
	Update(ctx context.Context, projectID uuid.UUID, p *model.SecurityPolicy) (*model.SecurityPolicy, error)
}

type securityPolicyRepository struct {
	db *database.DB
}

// NewSecurityPolicyRepository constructs a PostgreSQL-backed SecurityPolicyRepository.
func NewSecurityPolicyRepository(db *database.DB) SecurityPolicyRepository {
	return &securityPolicyRepository{db: db}
}

// policyColumns is the ordered column list used in all SELECT / RETURNING clauses.
const policyColumns = `
	id, project_id,
	session_mode, session_max_devices, session_limit_behavior, session_limit_message,
	pwd_change_logout_others, pwd_change_logout_all, pwd_change_revoke_tokens,
	pwd_change_remove_trusted, pwd_change_require_login, pwd_change_send_email,
	pwd_change_send_sms, pwd_change_log_event,
	trusted_devices_enabled, trusted_devices_max, trusted_device_lifetime,
	trusted_device_require_otp_new, trusted_device_skip_otp_trusted,
	trusted_device_require_password, trusted_device_allow_remove,
	trusted_device_allow_rename, trusted_device_admin_revoke,
	fingerprint_enabled, fingerprint_store_ip, fingerprint_store_location,
	fingerprint_store_sdk, fingerprint_survives_refresh,
	new_device_send_email, new_device_send_sms, new_device_log_event,
	new_device_mark_untrusted,
	impossible_travel_enabled, impossible_travel_window_minutes,
	impossible_travel_send_email, impossible_travel_send_sms,
	impossible_travel_require_otp, impossible_travel_require_reauth,
	risk_engine_enabled, risk_high_require_otp, risk_high_notify_user, risk_high_log_event,
	login_alert_email, login_alert_sms, login_alert_trusted_only,
	refresh_token_rotation, refresh_token_reuse_interval_seconds,
	created_at, updated_at
`

func scanPolicy(row interface{ Scan(...interface{}) error }) (*model.SecurityPolicy, error) {
	p := &model.SecurityPolicy{}
	var sessionMode, sessionLimitBehavior, trustedDeviceLifetime string
	err := row.Scan(
		&p.ID, &p.ProjectID,
		&sessionMode, &p.SessionMaxDevices, &sessionLimitBehavior, &p.SessionLimitMessage,
		&p.PwdChangeLogoutOthers, &p.PwdChangeLogoutAll, &p.PwdChangeRevokeTokens,
		&p.PwdChangeRemoveTrusted, &p.PwdChangeRequireLogin, &p.PwdChangeSendEmail,
		&p.PwdChangeSendSMS, &p.PwdChangeLogEvent,
		&p.TrustedDevicesEnabled, &p.TrustedDevicesMax, &trustedDeviceLifetime,
		&p.TrustedDeviceRequireOTPNew, &p.TrustedDeviceSkipOTPTrusted,
		&p.TrustedDeviceRequirePassword, &p.TrustedDeviceAllowRemove,
		&p.TrustedDeviceAllowRename, &p.TrustedDeviceAdminRevoke,
		&p.FingerprintEnabled, &p.FingerprintStoreIP, &p.FingerprintStoreLocation,
		&p.FingerprintStoreSDK, &p.FingerprintSurvivesRefresh,
		&p.NewDeviceSendEmail, &p.NewDeviceSendSMS, &p.NewDeviceLogEvent,
		&p.NewDeviceMarkUntrusted,
		&p.ImpossibleTravelEnabled, &p.ImpossibleTravelWindowMinutes,
		&p.ImpossibleTravelSendEmail, &p.ImpossibleTravelSendSMS,
		&p.ImpossibleTravelRequireOTP, &p.ImpossibleTravelRequireReauth,
		&p.RiskEngineEnabled, &p.RiskHighRequireOTP, &p.RiskHighNotifyUser, &p.RiskHighLogEvent,
		&p.LoginAlertEmail, &p.LoginAlertSMS, &p.LoginAlertTrustedOnly,
		&p.RefreshTokenRotation, &p.RefreshTokenReuseIntervalSeconds,
		&p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	p.SessionMode = model.SessionMode(sessionMode)
	p.SessionLimitBehavior = model.SessionLimitBehavior(sessionLimitBehavior)
	p.TrustedDeviceLifetime = model.TrustedDeviceLifetime(trustedDeviceLifetime)
	return p, nil
}

func (r *securityPolicyRepository) GetOrCreate(ctx context.Context, projectID uuid.UUID) (*model.SecurityPolicy, error) {
	d := model.DefaultSecurityPolicy(projectID)

	query := fmt.Sprintf(`
		INSERT INTO auth_security_policy (
			project_id,
			session_mode, session_max_devices, session_limit_behavior, session_limit_message,
			pwd_change_logout_others, pwd_change_logout_all, pwd_change_revoke_tokens,
			pwd_change_remove_trusted, pwd_change_require_login, pwd_change_send_email,
			pwd_change_send_sms, pwd_change_log_event,
			trusted_devices_enabled, trusted_devices_max, trusted_device_lifetime,
			trusted_device_require_otp_new, trusted_device_skip_otp_trusted,
			trusted_device_require_password, trusted_device_allow_remove,
			trusted_device_allow_rename, trusted_device_admin_revoke,
			fingerprint_enabled, fingerprint_store_ip, fingerprint_store_location,
			fingerprint_store_sdk, fingerprint_survives_refresh,
			new_device_send_email, new_device_send_sms, new_device_log_event,
			new_device_mark_untrusted,
			impossible_travel_enabled, impossible_travel_window_minutes,
			impossible_travel_send_email, impossible_travel_send_sms,
			impossible_travel_require_otp, impossible_travel_require_reauth,
			risk_engine_enabled, risk_high_require_otp, risk_high_notify_user, risk_high_log_event,
			login_alert_email, login_alert_sms, login_alert_trusted_only,
			refresh_token_rotation, refresh_token_reuse_interval_seconds
		) VALUES (
			$1,
			$2,$3,$4,$5,
			$6,$7,$8,$9,$10,$11,$12,$13,
			$14,$15,$16,$17,$18,$19,$20,$21,$22,
			$23,$24,$25,$26,$27,
			$28,$29,$30,$31,
			$32,$33,$34,$35,$36,$37,
			$38,$39,$40,$41,
			$42,$43,$44,
			$45,$46
		)
		ON CONFLICT (project_id) DO NOTHING
		RETURNING %s`, policyColumns)

	row := r.db.QueryRowContext(ctx, query,
		projectID,
		string(d.SessionMode), d.SessionMaxDevices, string(d.SessionLimitBehavior), d.SessionLimitMessage,
		d.PwdChangeLogoutOthers, d.PwdChangeLogoutAll, d.PwdChangeRevokeTokens,
		d.PwdChangeRemoveTrusted, d.PwdChangeRequireLogin, d.PwdChangeSendEmail,
		d.PwdChangeSendSMS, d.PwdChangeLogEvent,
		d.TrustedDevicesEnabled, d.TrustedDevicesMax, string(d.TrustedDeviceLifetime),
		d.TrustedDeviceRequireOTPNew, d.TrustedDeviceSkipOTPTrusted,
		d.TrustedDeviceRequirePassword, d.TrustedDeviceAllowRemove,
		d.TrustedDeviceAllowRename, d.TrustedDeviceAdminRevoke,
		d.FingerprintEnabled, d.FingerprintStoreIP, d.FingerprintStoreLocation,
		d.FingerprintStoreSDK, d.FingerprintSurvivesRefresh,
		d.NewDeviceSendEmail, d.NewDeviceSendSMS, d.NewDeviceLogEvent,
		d.NewDeviceMarkUntrusted,
		d.ImpossibleTravelEnabled, d.ImpossibleTravelWindowMinutes,
		d.ImpossibleTravelSendEmail, d.ImpossibleTravelSendSMS,
		d.ImpossibleTravelRequireOTP, d.ImpossibleTravelRequireReauth,
		d.RiskEngineEnabled, d.RiskHighRequireOTP, d.RiskHighNotifyUser, d.RiskHighLogEvent,
		d.LoginAlertEmail, d.LoginAlertSMS, d.LoginAlertTrustedOnly,
		d.RefreshTokenRotation, d.RefreshTokenReuseIntervalSeconds,
	)

	p, err := scanPolicy(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return r.findByProject(ctx, projectID)
		}
		return nil, fmt.Errorf("securityPolicyRepository.GetOrCreate: %w", err)
	}
	return p, nil
}

func (r *securityPolicyRepository) findByProject(ctx context.Context, projectID uuid.UUID) (*model.SecurityPolicy, error) {
	query := fmt.Sprintf(`SELECT %s FROM auth_security_policy WHERE project_id = $1`, policyColumns)
	p, err := scanPolicy(r.db.QueryRowContext(ctx, query, projectID))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, authErrors.ErrSettingsNotFound
		}
		return nil, fmt.Errorf("securityPolicyRepository.findByProject: %w", err)
	}
	return p, nil
}

func (r *securityPolicyRepository) Update(ctx context.Context, projectID uuid.UUID, p *model.SecurityPolicy) (*model.SecurityPolicy, error) {
	query := fmt.Sprintf(`
		UPDATE auth_security_policy SET
			session_mode=$1, session_max_devices=$2, session_limit_behavior=$3, session_limit_message=$4,
			pwd_change_logout_others=$5, pwd_change_logout_all=$6, pwd_change_revoke_tokens=$7,
			pwd_change_remove_trusted=$8, pwd_change_require_login=$9, pwd_change_send_email=$10,
			pwd_change_send_sms=$11, pwd_change_log_event=$12,
			trusted_devices_enabled=$13, trusted_devices_max=$14, trusted_device_lifetime=$15,
			trusted_device_require_otp_new=$16, trusted_device_skip_otp_trusted=$17,
			trusted_device_require_password=$18, trusted_device_allow_remove=$19,
			trusted_device_allow_rename=$20, trusted_device_admin_revoke=$21,
			fingerprint_enabled=$22, fingerprint_store_ip=$23, fingerprint_store_location=$24,
			fingerprint_store_sdk=$25, fingerprint_survives_refresh=$26,
			new_device_send_email=$27, new_device_send_sms=$28, new_device_log_event=$29,
			new_device_mark_untrusted=$30,
			impossible_travel_enabled=$31, impossible_travel_window_minutes=$32,
			impossible_travel_send_email=$33, impossible_travel_send_sms=$34,
			impossible_travel_require_otp=$35, impossible_travel_require_reauth=$36,
			risk_engine_enabled=$37, risk_high_require_otp=$38,
			risk_high_notify_user=$39, risk_high_log_event=$40,
			login_alert_email=$41, login_alert_sms=$42, login_alert_trusted_only=$43,
			refresh_token_rotation=$44, refresh_token_reuse_interval_seconds=$45,
			updated_at=$46
		WHERE project_id=$47
		RETURNING %s`, policyColumns)

	updated, err := scanPolicy(r.db.QueryRowContext(ctx, query,
		string(p.SessionMode), p.SessionMaxDevices, string(p.SessionLimitBehavior), p.SessionLimitMessage,
		p.PwdChangeLogoutOthers, p.PwdChangeLogoutAll, p.PwdChangeRevokeTokens,
		p.PwdChangeRemoveTrusted, p.PwdChangeRequireLogin, p.PwdChangeSendEmail,
		p.PwdChangeSendSMS, p.PwdChangeLogEvent,
		p.TrustedDevicesEnabled, p.TrustedDevicesMax, string(p.TrustedDeviceLifetime),
		p.TrustedDeviceRequireOTPNew, p.TrustedDeviceSkipOTPTrusted,
		p.TrustedDeviceRequirePassword, p.TrustedDeviceAllowRemove,
		p.TrustedDeviceAllowRename, p.TrustedDeviceAdminRevoke,
		p.FingerprintEnabled, p.FingerprintStoreIP, p.FingerprintStoreLocation,
		p.FingerprintStoreSDK, p.FingerprintSurvivesRefresh,
		p.NewDeviceSendEmail, p.NewDeviceSendSMS, p.NewDeviceLogEvent,
		p.NewDeviceMarkUntrusted,
		p.ImpossibleTravelEnabled, p.ImpossibleTravelWindowMinutes,
		p.ImpossibleTravelSendEmail, p.ImpossibleTravelSendSMS,
		p.ImpossibleTravelRequireOTP, p.ImpossibleTravelRequireReauth,
		p.RiskEngineEnabled, p.RiskHighRequireOTP,
		p.RiskHighNotifyUser, p.RiskHighLogEvent,
		p.LoginAlertEmail, p.LoginAlertSMS, p.LoginAlertTrustedOnly,
		p.RefreshTokenRotation, p.RefreshTokenReuseIntervalSeconds,
		time.Now().UTC(),
		projectID,
	))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, authErrors.ErrSettingsNotFound
		}
		return nil, fmt.Errorf("securityPolicyRepository.Update: %w", err)
	}
	return updated, nil
}
