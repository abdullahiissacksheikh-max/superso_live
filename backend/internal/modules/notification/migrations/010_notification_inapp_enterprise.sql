-- Migration 010: Enterprise Inbox columns for notification_inapp.
--
-- Extends notification_inapp with:
--   priority   — message importance tier (low | normal | high | urgent)
--   is_starred — user-pinned/starred flag
--   starred_at — timestamp of the star action
--   clicked    — whether the user clicked the notification CTA
--   clicked_at — timestamp of the click action
--   deleted_at — soft-delete tombstone (NULL = active)
--   updated_at — row-level last-modified timestamp
--
-- Partial indexes are added for high-cardinality access patterns:
--   active items (deleted_at IS NULL)
--   starred items
--   category filtering
--
-- All new columns carry NOT NULL defaults where appropriate so that
-- existing rows are immediately valid after ALTER TABLE runs.

ALTER TABLE notification_inapp
    ADD COLUMN IF NOT EXISTS priority    VARCHAR(32)  NOT NULL DEFAULT 'normal',
    ADD COLUMN IF NOT EXISTS is_starred  BOOLEAN      NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS starred_at  TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS clicked     BOOLEAN      NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS clicked_at  TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS deleted_at  TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS updated_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW();

-- Partial index: active (non-deleted) items ordered for inbox queries.
CREATE INDEX IF NOT EXISTS idx_notification_inapp_active
    ON notification_inapp (project_id, user_id, created_at DESC)
    WHERE deleted_at IS NULL;

-- Partial index: starred items only.
CREATE INDEX IF NOT EXISTS idx_notification_inapp_starred
    ON notification_inapp (project_id, user_id, starred_at DESC)
    WHERE is_starred = TRUE AND deleted_at IS NULL;

-- Index: category filtering.
CREATE INDEX IF NOT EXISTS idx_notification_inapp_category
    ON notification_inapp (project_id, user_id, category)
    WHERE deleted_at IS NULL;
