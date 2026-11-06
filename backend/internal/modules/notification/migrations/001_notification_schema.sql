-- ============================================================
-- Superso Core — Notification Engine Schema
-- Migration: notification_001_schema
-- ============================================================

-- ── notification_settings ────────────────────────────────────
-- Per-project global settings for the notification engine.
CREATE TABLE IF NOT EXISTS notification_settings (
    id                  UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id          UUID        NOT NULL UNIQUE REFERENCES projects(id) ON DELETE CASCADE,
    -- channels enabled
    inapp_enabled       BOOLEAN     NOT NULL DEFAULT TRUE,
    push_enabled        BOOLEAN     NOT NULL DEFAULT FALSE,
    email_enabled       BOOLEAN     NOT NULL DEFAULT FALSE,
    sms_enabled         BOOLEAN     NOT NULL DEFAULT FALSE,
    -- provider selections (references auth_integrations indirectly by provider name)
    email_provider      VARCHAR(64),   -- e.g. 'resend'
    sms_provider        VARCHAR(64),   -- e.g. 'africastalking' | 'hormuud'
    push_provider       VARCHAR(64),   -- e.g. 'fcm'
    -- defaults
    default_from_name   VARCHAR(255),
    default_from_email  VARCHAR(255),
    default_from_phone  VARCHAR(64),
    -- rate limiting
    rate_limit_per_min  INTEGER     NOT NULL DEFAULT 60,
    rate_limit_per_hour INTEGER     NOT NULL DEFAULT 1000,
    rate_limit_per_day  INTEGER     NOT NULL DEFAULT 10000,
    -- queue settings
    queue_enabled       BOOLEAN     NOT NULL DEFAULT TRUE,
    max_retries         INTEGER     NOT NULL DEFAULT 3,
    retry_delay_secs    INTEGER     NOT NULL DEFAULT 60,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- ── notification_templates ────────────────────────────────────
-- Reusable notification content templates (NOT the auth OTP templates).
CREATE TABLE IF NOT EXISTS notification_templates (
    id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id  UUID        NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    name        VARCHAR(255) NOT NULL,
    slug        VARCHAR(255) NOT NULL,
    channel     VARCHAR(32)  NOT NULL CHECK (channel IN ('inapp','push','email','sms')),
    subject     TEXT,                  -- email subject line / push title
    body        TEXT         NOT NULL, -- template body with {{variable}} placeholders
    variables   JSONB        NOT NULL DEFAULT '[]',  -- [{name, required, default}]
    metadata    JSONB        NOT NULL DEFAULT '{}',
    is_active   BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    UNIQUE (project_id, slug, channel)
);

-- ── notification_logs ─────────────────────────────────────────
-- Immutable delivery audit trail for every notification attempt.
CREATE TABLE IF NOT EXISTS notification_logs (
    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id      UUID        NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    template_id     UUID        REFERENCES notification_templates(id) ON DELETE SET NULL,
    batch_id        UUID,
    channel         VARCHAR(32)  NOT NULL CHECK (channel IN ('inapp','push','email','sms')),
    provider        VARCHAR(64),
    recipient_id    TEXT,        -- end-user ID (from extauth users)
    recipient_ref   TEXT,        -- email / phone / device token
    subject         TEXT,
    body            TEXT,
    status          VARCHAR(32)  NOT NULL DEFAULT 'sent'
                        CHECK (status IN ('queued','sending','sent','delivered','failed','bounced','unsubscribed')),
    error_message   TEXT,
    provider_id     TEXT,        -- provider-assigned message ID
    metadata        JSONB        NOT NULL DEFAULT '{}',
    sent_at         TIMESTAMPTZ,
    delivered_at    TIMESTAMPTZ,
    failed_at       TIMESTAMPTZ,
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_notification_logs_project ON notification_logs(project_id);
CREATE INDEX IF NOT EXISTS idx_notification_logs_channel ON notification_logs(project_id, channel);
CREATE INDEX IF NOT EXISTS idx_notification_logs_status  ON notification_logs(project_id, status);
CREATE INDEX IF NOT EXISTS idx_notification_logs_recipient ON notification_logs(project_id, recipient_id);
CREATE INDEX IF NOT EXISTS idx_notification_logs_created ON notification_logs(project_id, created_at DESC);

-- ── notification_queue ────────────────────────────────────────
-- Async delivery queue with retry tracking.
CREATE TABLE IF NOT EXISTS notification_queue (
    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id      UUID        NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    log_id          UUID        REFERENCES notification_logs(id) ON DELETE SET NULL,
    channel         VARCHAR(32)  NOT NULL CHECK (channel IN ('inapp','push','email','sms')),
    provider        VARCHAR(64),
    recipient_ref   TEXT        NOT NULL,
    subject         TEXT,
    body            TEXT        NOT NULL,
    metadata        JSONB        NOT NULL DEFAULT '{}',
    status          VARCHAR(32)  NOT NULL DEFAULT 'pending'
                        CHECK (status IN ('pending','processing','completed','failed','cancelled')),
    attempts        INTEGER     NOT NULL DEFAULT 0,
    max_attempts    INTEGER     NOT NULL DEFAULT 3,
    next_attempt_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_error      TEXT,
    scheduled_for   TIMESTAMPTZ,
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_notification_queue_project ON notification_queue(project_id);
CREATE INDEX IF NOT EXISTS idx_notification_queue_pending ON notification_queue(project_id, status, next_attempt_at)
    WHERE status IN ('pending','processing');

-- ── notification_analytics ────────────────────────────────────
-- Daily aggregated statistics per project per channel.
CREATE TABLE IF NOT EXISTS notification_analytics (
    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id      UUID        NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    date            DATE        NOT NULL,
    channel         VARCHAR(32)  NOT NULL CHECK (channel IN ('inapp','push','email','sms')),
    sent_count      BIGINT      NOT NULL DEFAULT 0,
    delivered_count BIGINT      NOT NULL DEFAULT 0,
    failed_count    BIGINT      NOT NULL DEFAULT 0,
    opened_count    BIGINT      NOT NULL DEFAULT 0,
    clicked_count   BIGINT      NOT NULL DEFAULT 0,
    bounced_count   BIGINT      NOT NULL DEFAULT 0,
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    UNIQUE (project_id, date, channel)
);
CREATE INDEX IF NOT EXISTS idx_notification_analytics_project ON notification_analytics(project_id, date DESC);

-- ── notification_preferences ──────────────────────────────────
-- Per-user opt-in / opt-out preferences per channel.
CREATE TABLE IF NOT EXISTS notification_preferences (
    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id      UUID        NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    user_id         TEXT        NOT NULL,  -- extauth user ID (text, not FK — cross-module reference)
    inapp_enabled   BOOLEAN     NOT NULL DEFAULT TRUE,
    push_enabled    BOOLEAN     NOT NULL DEFAULT TRUE,
    email_enabled   BOOLEAN     NOT NULL DEFAULT TRUE,
    sms_enabled     BOOLEAN     NOT NULL DEFAULT TRUE,
    categories      JSONB       NOT NULL DEFAULT '{}', -- {"marketing": false, "transactional": true}
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    UNIQUE (project_id, user_id)
);

-- ── notification_devices ──────────────────────────────────────
-- Push notification device tokens (FCM, APNs).
CREATE TABLE IF NOT EXISTS notification_devices (
    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id      UUID        NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    user_id         TEXT        NOT NULL,
    device_token    TEXT        NOT NULL,
    platform        VARCHAR(32)  NOT NULL CHECK (platform IN ('android','ios','web')),
    provider        VARCHAR(32)  NOT NULL DEFAULT 'fcm' CHECK (provider IN ('fcm','apns')),
    app_version     VARCHAR(64),
    device_model    VARCHAR(128),
    is_active       BOOLEAN     NOT NULL DEFAULT TRUE,
    last_seen_at    TIMESTAMPTZ,
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    UNIQUE (project_id, device_token)
);
CREATE INDEX IF NOT EXISTS idx_notification_devices_user ON notification_devices(project_id, user_id);

-- ── notification_webhooks ─────────────────────────────────────
-- Webhook endpoints to receive notification delivery events.
CREATE TABLE IF NOT EXISTS notification_webhooks (
    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id      UUID        NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    name            VARCHAR(255) NOT NULL,
    url             TEXT        NOT NULL,
    secret          TEXT,
    events          TEXT[]      NOT NULL DEFAULT '{}',
    is_active       BOOLEAN     NOT NULL DEFAULT TRUE,
    last_triggered_at TIMESTAMPTZ,
    failure_count   INTEGER     NOT NULL DEFAULT 0,
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

-- ── notification_schedules ────────────────────────────────────
-- Scheduled and recurring notification definitions.
CREATE TABLE IF NOT EXISTS notification_schedules (
    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id      UUID        NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    template_id     UUID        REFERENCES notification_templates(id) ON DELETE SET NULL,
    name            VARCHAR(255) NOT NULL,
    channel         VARCHAR(32)  NOT NULL CHECK (channel IN ('inapp','push','email','sms')),
    recipient_type  VARCHAR(32)  NOT NULL CHECK (recipient_type IN ('user','segment','broadcast')),
    recipient_ref   TEXT,        -- user_id or segment name
    variables       JSONB       NOT NULL DEFAULT '{}',
    schedule_type   VARCHAR(32)  NOT NULL CHECK (schedule_type IN ('once','recurring')),
    cron_expression VARCHAR(128),
    next_run_at     TIMESTAMPTZ,
    last_run_at     TIMESTAMPTZ,
    run_count       INTEGER     NOT NULL DEFAULT 0,
    max_runs        INTEGER,
    status          VARCHAR(32)  NOT NULL DEFAULT 'active'
                        CHECK (status IN ('active','paused','completed','cancelled')),
    metadata        JSONB       NOT NULL DEFAULT '{}',
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_notification_schedules_project ON notification_schedules(project_id, status);
CREATE INDEX IF NOT EXISTS idx_notification_schedules_next ON notification_schedules(next_run_at)
    WHERE status = 'active';

-- ── notification_batches ──────────────────────────────────────
-- Batch (broadcast / campaign) metadata and delivery tracking.
CREATE TABLE IF NOT EXISTS notification_batches (
    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id      UUID        NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    template_id     UUID        REFERENCES notification_templates(id) ON DELETE SET NULL,
    name            VARCHAR(255) NOT NULL,
    channel         VARCHAR(32)  NOT NULL CHECK (channel IN ('inapp','push','email','sms')),
    status          VARCHAR(32)  NOT NULL DEFAULT 'draft'
                        CHECK (status IN ('draft','queued','processing','completed','failed','cancelled')),
    total_count     INTEGER     NOT NULL DEFAULT 0,
    sent_count      INTEGER     NOT NULL DEFAULT 0,
    failed_count    INTEGER     NOT NULL DEFAULT 0,
    metadata        JSONB       NOT NULL DEFAULT '{}',
    started_at      TIMESTAMPTZ,
    completed_at    TIMESTAMPTZ,
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

-- ── notification_inapp ────────────────────────────────────────
-- Persistent in-app notification inbox per user.
CREATE TABLE IF NOT EXISTS notification_inapp (
    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id      UUID        NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    user_id         TEXT        NOT NULL,
    log_id          UUID        REFERENCES notification_logs(id) ON DELETE SET NULL,
    batch_id        UUID,
    title           TEXT        NOT NULL,
    body            TEXT        NOT NULL,
    action_url      TEXT,
    image_url       TEXT,
    icon            TEXT,
    category        VARCHAR(128),
    is_read         BOOLEAN     NOT NULL DEFAULT FALSE,
    read_at         TIMESTAMPTZ,
    is_archived     BOOLEAN     NOT NULL DEFAULT FALSE,
    archived_at     TIMESTAMPTZ,
    metadata        JSONB       NOT NULL DEFAULT '{}',
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_notification_inapp_user ON notification_inapp(project_id, user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_notification_inapp_unread ON notification_inapp(project_id, user_id, is_read)
    WHERE is_read = FALSE;

-- ── notification_events ────────────────────────────────────────
-- Event trigger definitions: send notification when X happens.
CREATE TABLE IF NOT EXISTS notification_events (
    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id      UUID        NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    template_id     UUID        REFERENCES notification_templates(id) ON DELETE SET NULL,
    name            VARCHAR(255) NOT NULL,
    event_key       VARCHAR(255) NOT NULL,  -- e.g. 'user.signup', 'order.shipped'
    channel         VARCHAR(32)  NOT NULL CHECK (channel IN ('inapp','push','email','sms')),
    is_active       BOOLEAN     NOT NULL DEFAULT TRUE,
    variables_map   JSONB       NOT NULL DEFAULT '{}',  -- {template_var: event_payload_path}
    metadata        JSONB       NOT NULL DEFAULT '{}',
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    UNIQUE (project_id, event_key, channel)
);
