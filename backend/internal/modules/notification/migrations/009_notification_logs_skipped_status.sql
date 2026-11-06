-- Migration 009: Add 'skipped' to notification_logs status CHECK constraint.
--
-- The queue worker skips notifications that are blocked by the user preference
-- gate (global switch, quiet hours, category toggle, channel toggle, or device
-- override). Those items must be recorded in notification_logs with
-- status='skipped' so the delivery history is complete and auditable.
--
-- PostgreSQL does not support adding a value to an inline CHECK constraint
-- directly, so we drop the auto-named constraint and re-add it with the full
-- set of allowed values.

ALTER TABLE notification_logs
    DROP CONSTRAINT IF EXISTS notification_logs_status_check;

ALTER TABLE notification_logs
    ADD CONSTRAINT notification_logs_status_check
    CHECK (status IN (
        'queued',
        'sending',
        'sent',
        'delivered',
        'failed',
        'bounced',
        'unsubscribed',
        'skipped'
    ));
