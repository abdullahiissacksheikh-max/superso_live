-- ── auth_integrations ─────────────────────────────────────────────────────────
-- Stores per-project third-party service credentials (Resend, Africa's Talking,
-- Google OAuth, Facebook OAuth). Credentials are AES-256-GCM encrypted.
-- Providers and Templates reference integrations by ID — they never store secrets.
CREATE TABLE IF NOT EXISTS auth_integrations (
    id          UUID        NOT NULL DEFAULT gen_random_uuid() PRIMARY KEY,
    project_id  UUID        NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    type        TEXT        NOT NULL, -- 'email' | 'sms' | 'oauth'
    provider    TEXT        NOT NULL, -- 'resend' | 'africastalking' | 'google' | 'facebook'
    credentials JSONB       NOT NULL DEFAULT '{}', -- AES-256-GCM encrypted values
    enabled     BOOLEAN     NOT NULL DEFAULT FALSE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT auth_integrations_project_provider_unique UNIQUE (project_id, provider),
    CONSTRAINT auth_integrations_type_check    CHECK (type     IN ('email', 'sms', 'oauth')),
    CONSTRAINT auth_integrations_provider_check CHECK (provider IN ('resend', 'africastalking', 'google', 'facebook'))
);

CREATE INDEX IF NOT EXISTS idx_auth_integrations_project_id   ON auth_integrations (project_id);
CREATE INDEX IF NOT EXISTS idx_auth_integrations_project_type ON auth_integrations (project_id, type);

-- ── Alter auth_provider_configs ───────────────────────────────────────────────
-- Add reference to the integration that provides credentials for this provider.
-- Remove the secrets column — all credentials now live in auth_integrations.
ALTER TABLE auth_provider_configs
    ADD COLUMN IF NOT EXISTS integration_id UUID REFERENCES auth_integrations(id) ON DELETE SET NULL;

ALTER TABLE auth_provider_configs
    DROP COLUMN IF EXISTS secrets;

-- ── Alter auth_users ──────────────────────────────────────────────────────────
-- public_id: human-readable identifier exposed in APIs (format: usr_xxxxxxxxxxxxxxxx).
-- username:  optional display name / handle.
ALTER TABLE auth_users
    ADD COLUMN IF NOT EXISTS public_id TEXT,
    ADD COLUMN IF NOT EXISTS username  TEXT;

CREATE UNIQUE INDEX IF NOT EXISTS idx_auth_users_public_id ON auth_users (public_id) WHERE public_id IS NOT NULL;
CREATE INDEX        IF NOT EXISTS idx_auth_users_username  ON auth_users (project_id, username) WHERE username IS NOT NULL;

-- ── Alter auth_templates ──────────────────────────────────────────────────────
-- Add reference to the integration used for delivery (Resend for email, AT for SMS).
-- Add enabled flag so individual templates can be toggled.
ALTER TABLE auth_templates
    ADD COLUMN IF NOT EXISTS integration_id UUID    REFERENCES auth_integrations(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS enabled        BOOLEAN NOT NULL DEFAULT TRUE;
