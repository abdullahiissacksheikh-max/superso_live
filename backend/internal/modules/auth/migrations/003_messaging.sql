-- ── 003_messaging.sql ─────────────────────────────────────────────────────────
-- Expands the integration system into a platform-wide messaging infrastructure.
-- Adds Hormuud SMS as a second SMS provider, message delivery logging, and
-- extended SMS template types for general-purpose messaging.

-- ── auth_integrations: add Hormuud, add status ────────────────────────────────
-- Drop and recreate the provider check to include 'hormuud'.
ALTER TABLE auth_integrations
    DROP CONSTRAINT IF EXISTS auth_integrations_provider_check;

ALTER TABLE auth_integrations
    ADD CONSTRAINT auth_integrations_provider_check
    CHECK (provider IN ('resend', 'africastalking', 'hormuud', 'google', 'facebook'));

-- Status tracks the operational health of an integration.
ALTER TABLE auth_integrations
    ADD COLUMN IF NOT EXISTS status TEXT NOT NULL DEFAULT 'active';

ALTER TABLE auth_integrations
    ADD CONSTRAINT auth_integrations_status_check
    CHECK (status IN ('active', 'inactive', 'error'));

-- ── message_logs ──────────────────────────────────────────────────────────────
-- Tracks every outgoing email and SMS message with delivery status.
-- Used for delivery reports, debugging, and usage analytics.
CREATE TABLE IF NOT EXISTS message_logs (
    id                  UUID        NOT NULL DEFAULT gen_random_uuid() PRIMARY KEY,
    project_id          UUID        NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    integration_id      UUID        REFERENCES auth_integrations(id) ON DELETE SET NULL,
    provider            TEXT        NOT NULL,                   -- 'resend' | 'africastalking' | 'hormuud' | ...
    message_type        TEXT        NOT NULL,                   -- 'sms' | 'email'
    template_type       TEXT,                                   -- e.g. 'otp_sms', 'welcome_sms'
    user_id             UUID        REFERENCES auth_users(id) ON DELETE SET NULL,
    recipient           TEXT        NOT NULL,                   -- email address or phone number
    message             TEXT        NOT NULL,                   -- rendered message body
    status              TEXT        NOT NULL DEFAULT 'pending', -- 'pending' | 'sent' | 'delivered' | 'failed'
    provider_message_id TEXT,                                   -- ID returned by the gateway
    error               TEXT,                                   -- error message on failure
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    delivered_at        TIMESTAMPTZ,                            -- set when provider confirms delivery
    CONSTRAINT message_logs_message_type_check CHECK (message_type IN ('sms', 'email')),
    CONSTRAINT message_logs_status_check       CHECK (status        IN ('pending', 'sent', 'delivered', 'failed'))
);

CREATE INDEX IF NOT EXISTS idx_message_logs_project_id  ON message_logs (project_id);
CREATE INDEX IF NOT EXISTS idx_message_logs_provider    ON message_logs (project_id, provider);
CREATE INDEX IF NOT EXISTS idx_message_logs_status      ON message_logs (project_id, status);
CREATE INDEX IF NOT EXISTS idx_message_logs_created_at  ON message_logs (project_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_message_logs_user_id     ON message_logs (user_id) WHERE user_id IS NOT NULL;
