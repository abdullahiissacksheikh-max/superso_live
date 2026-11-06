-- 007_notification_queue_enterprise.sql
-- Upgrades notification_queue with enterprise tracking, source attribution,
-- worker state, and exponential-backoff retry columns.
-- All additions use ADD COLUMN IF NOT EXISTS so this is safe to re-run.

ALTER TABLE notification_queue
    ADD COLUMN IF NOT EXISTS recipient_id       TEXT,
    ADD COLUMN IF NOT EXISTS template_id        UUID REFERENCES notification_templates(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS template_name      TEXT,
    ADD COLUMN IF NOT EXISTS template_slug      TEXT,
    ADD COLUMN IF NOT EXISTS event_id           UUID,
    ADD COLUMN IF NOT EXISTS event_key          TEXT,
    ADD COLUMN IF NOT EXISTS schedule_id        UUID,
    ADD COLUMN IF NOT EXISTS broadcast_id       UUID,
    ADD COLUMN IF NOT EXISTS source             VARCHAR(32) NOT NULL DEFAULT 'api'
        CHECK (source IN ('manual','broadcast','event','schedule','sdk','api','system')),
    ADD COLUMN IF NOT EXISTS payload            JSONB NOT NULL DEFAULT '{}',
    ADD COLUMN IF NOT EXISTS started_at         TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS completed_at       TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS worker_id          TEXT,
    ADD COLUMN IF NOT EXISTS execution_time_ms  BIGINT,
    ADD COLUMN IF NOT EXISTS provider_response  TEXT,
    ADD COLUMN IF NOT EXISTS retry_delay_secs   INTEGER NOT NULL DEFAULT 60;

CREATE INDEX IF NOT EXISTS idx_notification_queue_source
    ON notification_queue(project_id, source);

CREATE INDEX IF NOT EXISTS idx_notification_queue_status_time
    ON notification_queue(status, next_attempt_at)
    WHERE status IN ('pending','processing');
