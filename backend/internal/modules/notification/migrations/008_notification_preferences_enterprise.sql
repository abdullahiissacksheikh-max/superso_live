-- ============================================================
-- Superso Core — Notification Engine
-- Migration: notification_008_preferences_enterprise
-- ============================================================
-- Upgrades notification_preferences with enterprise settings:
-- global switch, quiet hours, timezone, delivery frequency,
-- preferred language, sub-channel preferences (email/sms/push),
-- sound settings, badge, device overrides, and audit trail.
--
-- All additions use ADD COLUMN IF NOT EXISTS — safe to re-run.
-- ============================================================

ALTER TABLE notification_preferences
    -- Global switch: if FALSE, engine skips all delivery for this user
    ADD COLUMN IF NOT EXISTS receive_notifications BOOLEAN     NOT NULL DEFAULT TRUE,

    -- Quiet hours: engine skips delivery when current time is in window
    ADD COLUMN IF NOT EXISTS quiet_hours_enabled   BOOLEAN     NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS quiet_hours_start     VARCHAR(5)  NOT NULL DEFAULT '22:00',
    ADD COLUMN IF NOT EXISTS quiet_hours_end       VARCHAR(5)  NOT NULL DEFAULT '07:00',

    -- IANA timezone name used for quiet hours calculation
    ADD COLUMN IF NOT EXISTS timezone              VARCHAR(64) NOT NULL DEFAULT 'UTC',

    -- Delivery frequency: immediately | hourly_digest | daily_digest | weekly_digest
    ADD COLUMN IF NOT EXISTS delivery_frequency    VARCHAR(32) NOT NULL DEFAULT 'immediately',

    -- ISO 639-1 language code: en | so | ar | sw | fr
    ADD COLUMN IF NOT EXISTS preferred_language    VARCHAR(8)  NOT NULL DEFAULT 'en',

    -- Sub-channel preferences (per-type ON/OFF within each channel)
    ADD COLUMN IF NOT EXISTS email_preferences     JSONB       NOT NULL DEFAULT '{"marketing":true,"security":true,"invoices":true,"receipts":true,"otp":true,"newsletter":true}',
    ADD COLUMN IF NOT EXISTS sms_preferences       JSONB       NOT NULL DEFAULT '{"otp":true,"security":true,"transactions":true,"marketing":true}',
    ADD COLUMN IF NOT EXISTS push_preferences      JSONB       NOT NULL DEFAULT '{"critical_alerts":true,"normal_notifications":true,"promotions":true,"reminders":true}',

    -- Device / notification settings
    ADD COLUMN IF NOT EXISTS sound_settings        VARCHAR(32) NOT NULL DEFAULT 'default',
    ADD COLUMN IF NOT EXISTS badge_enabled         BOOLEAN     NOT NULL DEFAULT TRUE,

    -- Per-device push override: map[device_token → enabled]
    ADD COLUMN IF NOT EXISTS device_overrides      JSONB       NOT NULL DEFAULT '{}',

    -- Audit: who last modified this preference record
    ADD COLUMN IF NOT EXISTS updated_by            TEXT;

CREATE INDEX IF NOT EXISTS idx_notification_preferences_project
    ON notification_preferences(project_id);
