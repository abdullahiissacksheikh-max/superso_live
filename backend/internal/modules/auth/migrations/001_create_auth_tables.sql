-- ── auth_provider_configs ─────────────────────────────────────────────────────
-- Stores per-project configuration for each authentication provider.
-- Non-sensitive config is stored in 'config' JSONB.
-- Encrypted secrets are stored in 'secrets' JSONB (AES-256-GCM, base64-encoded).
CREATE TABLE IF NOT EXISTS auth_provider_configs (
    id         UUID        NOT NULL DEFAULT gen_random_uuid() PRIMARY KEY,
    project_id UUID        NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    provider   TEXT        NOT NULL, -- 'email' | 'google' | 'facebook' | 'phone'
    is_enabled BOOLEAN     NOT NULL DEFAULT FALSE,
    config     JSONB       NOT NULL DEFAULT '{}',
    secrets    JSONB       NOT NULL DEFAULT '{}',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT auth_provider_configs_project_provider_unique UNIQUE (project_id, provider),
    CONSTRAINT auth_provider_configs_provider_check CHECK (provider IN ('email', 'google', 'facebook', 'phone'))
);

CREATE INDEX IF NOT EXISTS idx_auth_provider_configs_project_id ON auth_provider_configs (project_id);
CREATE INDEX IF NOT EXISTS idx_auth_provider_configs_project_provider ON auth_provider_configs (project_id, provider);

-- ── auth_users ────────────────────────────────────────────────────────────────
-- End users registered through the authentication system.
-- Scoped to a project. password_hash is excluded from JSON serialization in Go.
CREATE TABLE IF NOT EXISTS auth_users (
    id                   UUID        NOT NULL DEFAULT gen_random_uuid() PRIMARY KEY,
    project_id           UUID        NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    email                TEXT,
    phone                TEXT,
    password_hash        TEXT,
    provider             TEXT        NOT NULL DEFAULT 'email', -- 'email' | 'google' | 'facebook' | 'phone'
    provider_uid         TEXT,
    full_name            TEXT        NOT NULL DEFAULT '',
    avatar_url           TEXT,
    country              TEXT,
    timezone             TEXT,
    verified             BOOLEAN     NOT NULL DEFAULT FALSE,
    verification_token   TEXT,
    verification_sent_at TIMESTAMPTZ,
    phone_verified       BOOLEAN     NOT NULL DEFAULT FALSE,
    disabled             BOOLEAN     NOT NULL DEFAULT FALSE,
    last_login_at        TIMESTAMPTZ,
    last_ip              TEXT,
    deleted_at           TIMESTAMPTZ,
    created_at           TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at           TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT auth_users_provider_check CHECK (provider IN ('email', 'google', 'facebook', 'phone'))
);

CREATE INDEX IF NOT EXISTS idx_auth_users_project_id        ON auth_users (project_id);
CREATE INDEX IF NOT EXISTS idx_auth_users_email             ON auth_users (project_id, email) WHERE email IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_auth_users_phone             ON auth_users (project_id, phone) WHERE phone IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_auth_users_provider_uid      ON auth_users (project_id, provider, provider_uid) WHERE provider_uid IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_auth_users_created_at        ON auth_users (project_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_auth_users_last_login        ON auth_users (project_id, last_login_at DESC NULLS LAST);
CREATE INDEX IF NOT EXISTS idx_auth_users_deleted_at        ON auth_users (deleted_at) WHERE deleted_at IS NOT NULL;

-- ── auth_sessions ─────────────────────────────────────────────────────────────
-- Refresh token tracking. Only the hash is stored.
CREATE TABLE IF NOT EXISTS auth_sessions (
    id                  UUID        NOT NULL DEFAULT gen_random_uuid() PRIMARY KEY,
    user_id             UUID        NOT NULL REFERENCES auth_users(id) ON DELETE CASCADE,
    project_id          UUID        NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    refresh_token_hash  TEXT        NOT NULL,
    ip_address          TEXT,
    user_agent          TEXT,
    expires_at          TIMESTAMPTZ NOT NULL,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT auth_sessions_refresh_token_hash_unique UNIQUE (refresh_token_hash)
);

CREATE INDEX IF NOT EXISTS idx_auth_sessions_user_id    ON auth_sessions (user_id);
CREATE INDEX IF NOT EXISTS idx_auth_sessions_project_id ON auth_sessions (project_id);
CREATE INDEX IF NOT EXISTS idx_auth_sessions_expires_at ON auth_sessions (expires_at);

-- ── auth_templates ────────────────────────────────────────────────────────────
-- Per-project email and SMS templates.
-- type: 'email_verification' | 'password_reset' | 'email_change' | 'welcome' |
--        'login_alert' | 'otp_email' | 'otp_sms'
CREATE TABLE IF NOT EXISTS auth_templates (
    id         UUID        NOT NULL DEFAULT gen_random_uuid() PRIMARY KEY,
    project_id UUID        NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    type       TEXT        NOT NULL,
    subject    TEXT,
    body       TEXT        NOT NULL DEFAULT '',
    is_custom  BOOLEAN     NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT auth_templates_project_type_unique UNIQUE (project_id, type),
    CONSTRAINT auth_templates_type_check CHECK (type IN (
        'email_verification', 'password_reset', 'email_change',
        'welcome', 'login_alert', 'otp_email', 'otp_sms'
    ))
);

CREATE INDEX IF NOT EXISTS idx_auth_templates_project_id ON auth_templates (project_id);

-- ── auth_settings ─────────────────────────────────────────────────────────────
-- Per-project authentication settings (one row per project).
CREATE TABLE IF NOT EXISTS auth_settings (
    id                        UUID        NOT NULL DEFAULT gen_random_uuid() PRIMARY KEY,
    project_id                UUID        NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    jwt_expiration_minutes    INTEGER     NOT NULL DEFAULT 60,
    refresh_token_days        INTEGER     NOT NULL DEFAULT 30,
    require_email_verification BOOLEAN    NOT NULL DEFAULT TRUE,
    require_phone_verification BOOLEAN    NOT NULL DEFAULT FALSE,
    min_password_length       INTEGER     NOT NULL DEFAULT 8,
    password_policy           TEXT        NOT NULL DEFAULT 'standard',
    allow_password_reset      BOOLEAN     NOT NULL DEFAULT TRUE,
    session_timeout_minutes   INTEGER     NOT NULL DEFAULT 1440,
    rate_limit_attempts       INTEGER     NOT NULL DEFAULT 5,
    allowed_origins           JSONB       NOT NULL DEFAULT '[]',
    created_at                TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at                TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT auth_settings_project_id_unique UNIQUE (project_id),
    CONSTRAINT auth_settings_password_policy_check CHECK (password_policy IN ('standard', 'strong'))
);

CREATE INDEX IF NOT EXISTS idx_auth_settings_project_id ON auth_settings (project_id);
