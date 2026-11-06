-- ============================================================
-- Superso Core — Notification Engine: Push Provider Config
-- Migration: notification_002_push_providers
-- ============================================================
-- Stores encrypted FCM (Firebase Cloud Messaging) service account
-- credentials per project. Push belongs entirely to the Notification
-- Engine — never duplicated in Authentication Integrations.
-- ============================================================

CREATE TABLE IF NOT EXISTS notification_push_providers (
    id                  UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id          UUID        NOT NULL UNIQUE REFERENCES projects(id) ON DELETE CASCADE,
    -- Provider name: 'fcm' | future: 'onesignal' | 'apns' | 'huawei'
    provider            VARCHAR(64) NOT NULL DEFAULT 'fcm',
    -- Encrypted FCM service account fields.
    -- private_key_enc is NEVER returned to clients.
    fcm_project_id_enc  TEXT        NOT NULL DEFAULT '',
    client_email_enc    TEXT        NOT NULL DEFAULT '',
    private_key_enc     TEXT        NOT NULL DEFAULT '',
    token_uri_enc       TEXT        NOT NULL DEFAULT '',
    -- Status
    is_active           BOOLEAN     NOT NULL DEFAULT TRUE,
    last_validated_at   TIMESTAMPTZ,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
