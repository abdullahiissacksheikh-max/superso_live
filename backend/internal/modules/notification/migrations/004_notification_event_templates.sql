-- ============================================================
-- Superso Core — Notification Engine
-- Migration: notification_004_event_templates
-- Upgrades notification_events to multi-channel model.
-- Adds notification_event_templates join table so one event
-- can deliver to email, push, sms, and inapp simultaneously.
-- ============================================================

-- Allow channel to be NULL for new multi-channel events.
-- Legacy single-channel events retain their channel value.
ALTER TABLE notification_events
    ALTER COLUMN channel DROP NOT NULL;

-- Drop the inline single-channel CHECK constraint (auto-named by Postgres).
ALTER TABLE notification_events
    DROP CONSTRAINT IF EXISTS notification_events_channel_check;

-- Restore a permissive check: NULL is allowed for multi-channel events.
ALTER TABLE notification_events
    ADD CONSTRAINT notification_events_channel_valid
        CHECK (channel IS NULL OR channel IN ('inapp','push','email','sms'));

-- Add human-readable metadata columns.
ALTER TABLE notification_events
    ADD COLUMN IF NOT EXISTS description TEXT,
    ADD COLUMN IF NOT EXISTS category    VARCHAR(64);

-- Drop the old unique constraint that enforced one row per (project, key, channel).
-- Postgres auto-names this as: notification_events_project_id_event_key_channel_key
ALTER TABLE notification_events
    DROP CONSTRAINT IF EXISTS notification_events_project_id_event_key_channel_key;

-- Add new unique constraint: one event_key per project.
-- Channel assignments now live in notification_event_templates.
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'notification_events_project_event_key_unique'
          AND conrelid = 'notification_events'::regclass
    ) THEN
        ALTER TABLE notification_events
            ADD CONSTRAINT notification_events_project_event_key_unique
                UNIQUE (project_id, event_key);
    END IF;
END
$$;

-- ── notification_event_templates ──────────────────────────────
-- Per-channel template assignments for an event.
-- SDK consumers identify templates by template_slug (human-readable, stable).
-- template_id is resolved internally at write time and stored for engine efficiency.
CREATE TABLE IF NOT EXISTS notification_event_templates (
    id              UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    event_id        UUID         NOT NULL REFERENCES notification_events(id) ON DELETE CASCADE,
    channel         VARCHAR(32)  NOT NULL CHECK (channel IN ('inapp','push','email','sms')),
    template_slug   VARCHAR(255) NOT NULL,
    template_id     UUID         REFERENCES notification_templates(id) ON DELETE SET NULL,
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    UNIQUE (event_id, channel)
);

CREATE INDEX IF NOT EXISTS idx_event_templates_event   ON notification_event_templates(event_id);
CREATE INDEX IF NOT EXISTS idx_event_templates_channel ON notification_event_templates(event_id, channel);
