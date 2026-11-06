-- ── auth_security_policy ──────────────────────────────────────────────────────
-- One row per project. Stores all security policy configuration.
-- Created automatically on first GET or PUT via GetOrCreate.

CREATE TABLE IF NOT EXISTS auth_security_policy (
    id         UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID        NOT NULL REFERENCES projects(id) ON DELETE CASCADE,

    -- Session Policy
    session_mode          TEXT    NOT NULL DEFAULT 'unlimited'
        CHECK (session_mode IN ('unlimited', 'single', 'max_2', 'max_3', 'custom')),
    session_max_devices   INTEGER          DEFAULT NULL,
    session_limit_behavior TEXT   NOT NULL DEFAULT 'reject'
        CHECK (session_limit_behavior IN ('reject', 'logout_oldest', 'ask_user')),
    session_limit_message  TEXT   NOT NULL DEFAULT 'Maximum devices reached.',

    -- Password Change Policy
    pwd_change_logout_others  BOOLEAN NOT NULL DEFAULT TRUE,
    pwd_change_logout_all     BOOLEAN NOT NULL DEFAULT FALSE,
    pwd_change_revoke_tokens  BOOLEAN NOT NULL DEFAULT TRUE,
    pwd_change_remove_trusted BOOLEAN NOT NULL DEFAULT FALSE,
    pwd_change_require_login  BOOLEAN NOT NULL DEFAULT FALSE,
    pwd_change_send_email     BOOLEAN NOT NULL DEFAULT TRUE,
    pwd_change_send_sms       BOOLEAN NOT NULL DEFAULT FALSE,
    pwd_change_log_event      BOOLEAN NOT NULL DEFAULT TRUE,

    -- Trusted Device Policy
    trusted_devices_enabled         BOOLEAN NOT NULL DEFAULT TRUE,
    trusted_devices_max             INTEGER          DEFAULT NULL,
    trusted_device_lifetime         TEXT    NOT NULL DEFAULT '30_days'
        CHECK (trusted_device_lifetime IN ('30_days', '60_days', '90_days', 'forever')),
    trusted_device_require_otp_new  BOOLEAN NOT NULL DEFAULT FALSE,
    trusted_device_skip_otp_trusted BOOLEAN NOT NULL DEFAULT TRUE,
    trusted_device_require_password BOOLEAN NOT NULL DEFAULT FALSE,
    trusted_device_allow_remove     BOOLEAN NOT NULL DEFAULT TRUE,
    trusted_device_allow_rename     BOOLEAN NOT NULL DEFAULT TRUE,
    trusted_device_admin_revoke     BOOLEAN NOT NULL DEFAULT TRUE,

    -- Device Fingerprint Policy
    fingerprint_enabled          BOOLEAN NOT NULL DEFAULT TRUE,
    fingerprint_store_ip         BOOLEAN NOT NULL DEFAULT TRUE,
    fingerprint_store_location   BOOLEAN NOT NULL DEFAULT TRUE,
    fingerprint_store_sdk        BOOLEAN NOT NULL DEFAULT TRUE,
    fingerprint_survives_refresh BOOLEAN NOT NULL DEFAULT TRUE,

    -- New Device Login
    new_device_send_email     BOOLEAN NOT NULL DEFAULT TRUE,
    new_device_send_sms       BOOLEAN NOT NULL DEFAULT FALSE,
    new_device_log_event      BOOLEAN NOT NULL DEFAULT TRUE,
    new_device_mark_untrusted BOOLEAN NOT NULL DEFAULT TRUE,

    -- Impossible Travel Detection
    impossible_travel_enabled        BOOLEAN NOT NULL DEFAULT TRUE,
    impossible_travel_window_minutes INTEGER NOT NULL DEFAULT 90,
    impossible_travel_send_email     BOOLEAN NOT NULL DEFAULT TRUE,
    impossible_travel_send_sms       BOOLEAN NOT NULL DEFAULT FALSE,
    impossible_travel_require_otp    BOOLEAN NOT NULL DEFAULT FALSE,
    impossible_travel_require_reauth BOOLEAN NOT NULL DEFAULT FALSE,

    -- Risk Engine
    risk_engine_enabled   BOOLEAN NOT NULL DEFAULT FALSE,
    risk_high_require_otp BOOLEAN NOT NULL DEFAULT FALSE,
    risk_high_notify_user BOOLEAN NOT NULL DEFAULT TRUE,
    risk_high_log_event   BOOLEAN NOT NULL DEFAULT TRUE,

    -- Login Alerts
    login_alert_email        BOOLEAN NOT NULL DEFAULT FALSE,
    login_alert_sms          BOOLEAN NOT NULL DEFAULT FALSE,
    login_alert_trusted_only BOOLEAN NOT NULL DEFAULT FALSE,

    -- Refresh Token Policy
    refresh_token_rotation               BOOLEAN NOT NULL DEFAULT TRUE,
    refresh_token_reuse_interval_seconds INTEGER NOT NULL DEFAULT 0,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT auth_security_policy_project_id_key UNIQUE (project_id)
);

-- ── auth_user_security_overrides ──────────────────────────────────────────────
-- Per-user policy overrides. NULL fields inherit the project security policy.
-- Supports optional expiration — after expires_at the row is treated as deleted.

CREATE TABLE IF NOT EXISTS auth_user_security_overrides (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    UUID NOT NULL REFERENCES auth_users(id) ON DELETE CASCADE,
    project_id UUID NOT NULL REFERENCES projects(id)  ON DELETE CASCADE,

    -- Session overrides (NULL = inherit project policy)
    session_mode        TEXT    DEFAULT NULL
        CHECK (session_mode IS NULL OR session_mode IN ('unlimited', 'single', 'max_2', 'max_3', 'custom')),
    session_max_devices INTEGER DEFAULT NULL,

    -- Trusted device overrides
    trusted_devices_enabled BOOLEAN DEFAULT NULL,
    trusted_devices_max     INTEGER DEFAULT NULL,

    -- Token lifetime overrides
    access_token_minutes    INTEGER DEFAULT NULL,
    refresh_token_days      INTEGER DEFAULT NULL,
    session_timeout_minutes INTEGER DEFAULT NULL,

    -- Behaviour flags
    allow_bypass_otp        BOOLEAN NOT NULL DEFAULT FALSE,
    allow_multiple_sessions BOOLEAN NOT NULL DEFAULT FALSE,

    -- Temporary override expiration (NULL = permanent until deleted)
    expires_at TIMESTAMPTZ DEFAULT NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT auth_user_security_overrides_uq UNIQUE (user_id, project_id)
);
