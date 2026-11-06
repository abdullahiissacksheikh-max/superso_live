-- Migration 011: Establish notification_inbox as the canonical in-app inbox table.
--
-- Background
-- ----------
-- Earlier code referenced a table named notification_inapp. The correct name is
-- notification_inbox, which is consistent with the Inbox architecture.
-- This migration handles all three possible states of the database:
--
--   A) notification_inapp exists, notification_inbox does NOT exist
--      → rename notification_inapp → notification_inbox, add new columns.
--
--   B) notification_inbox already exists (e.g. a fresh install that ran this
--      migration as part of a combined schema bootstrap)
--      → add any missing enterprise columns (idempotent via ADD COLUMN IF NOT EXISTS).
--
--   C) Neither table exists (first time this notification module is installed)
--      → CREATE TABLE IF NOT EXISTS notification_inbox with all columns.
--
-- All three paths end with the same final schema.

-- ── Step 1: rename notification_inapp → notification_inbox if needed ──────────

DO $$
BEGIN
  IF EXISTS (
    SELECT FROM information_schema.tables
    WHERE table_schema = 'public' AND table_name = 'notification_inapp'
  )
  AND NOT EXISTS (
    SELECT FROM information_schema.tables
    WHERE table_schema = 'public' AND table_name = 'notification_inbox'
  )
  THEN
    ALTER TABLE notification_inapp RENAME TO notification_inbox;

    -- Rename the two indexes created in migration 001
    IF EXISTS (SELECT FROM pg_indexes WHERE indexname = 'idx_notification_inapp_user') THEN
      ALTER INDEX idx_notification_inapp_user RENAME TO idx_notification_inbox_user;
    END IF;
    IF EXISTS (SELECT FROM pg_indexes WHERE indexname = 'idx_notification_inapp_unread') THEN
      ALTER INDEX idx_notification_inapp_unread RENAME TO idx_notification_inbox_unread;
    END IF;

    -- Rename enterprise indexes that may have been created by migration 010
    IF EXISTS (SELECT FROM pg_indexes WHERE indexname = 'idx_notification_inapp_active') THEN
      ALTER INDEX idx_notification_inapp_active RENAME TO idx_notification_inbox_active;
    END IF;
    IF EXISTS (SELECT FROM pg_indexes WHERE indexname = 'idx_notification_inapp_starred') THEN
      ALTER INDEX idx_notification_inapp_starred RENAME TO idx_notification_inbox_starred;
    END IF;
    IF EXISTS (SELECT FROM pg_indexes WHERE indexname = 'idx_notification_inapp_category') THEN
      ALTER INDEX idx_notification_inapp_category RENAME TO idx_notification_inbox_category;
    END IF;
  END IF;
END $$;

-- ── Step 2: create from scratch if neither table existed ──────────────────────

CREATE TABLE IF NOT EXISTS notification_inbox (
    id              UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id      UUID         NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    user_id         TEXT         NOT NULL,
    log_id          UUID         REFERENCES notification_logs(id) ON DELETE SET NULL,
    batch_id        UUID,
    title           TEXT         NOT NULL,
    body            TEXT         NOT NULL,
    action_url      TEXT,
    image_url       TEXT,
    icon            TEXT,
    category        VARCHAR(128),
    priority        VARCHAR(32)  NOT NULL DEFAULT 'normal',
    is_read         BOOLEAN      NOT NULL DEFAULT FALSE,
    read_at         TIMESTAMPTZ,
    is_archived     BOOLEAN      NOT NULL DEFAULT FALSE,
    archived_at     TIMESTAMPTZ,
    is_starred      BOOLEAN      NOT NULL DEFAULT FALSE,
    starred_at      TIMESTAMPTZ,
    clicked         BOOLEAN      NOT NULL DEFAULT FALSE,
    clicked_at      TIMESTAMPTZ,
    deleted_at      TIMESTAMPTZ,
    metadata        JSONB        NOT NULL DEFAULT '{}',
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

-- ── Step 3: add enterprise columns that may be missing (idempotent) ───────────
-- Needed for path A (renamed from notification_inapp which only had base columns).

ALTER TABLE notification_inbox ADD COLUMN IF NOT EXISTS priority    VARCHAR(32)  NOT NULL DEFAULT 'normal';
ALTER TABLE notification_inbox ADD COLUMN IF NOT EXISTS is_starred  BOOLEAN      NOT NULL DEFAULT FALSE;
ALTER TABLE notification_inbox ADD COLUMN IF NOT EXISTS starred_at  TIMESTAMPTZ;
ALTER TABLE notification_inbox ADD COLUMN IF NOT EXISTS clicked     BOOLEAN      NOT NULL DEFAULT FALSE;
ALTER TABLE notification_inbox ADD COLUMN IF NOT EXISTS clicked_at  TIMESTAMPTZ;
ALTER TABLE notification_inbox ADD COLUMN IF NOT EXISTS deleted_at  TIMESTAMPTZ;
ALTER TABLE notification_inbox ADD COLUMN IF NOT EXISTS updated_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW();

-- ── Step 4: ensure all required indexes exist ─────────────────────────────────

CREATE INDEX IF NOT EXISTS idx_notification_inbox_user
    ON notification_inbox (project_id, user_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_notification_inbox_unread
    ON notification_inbox (project_id, user_id, is_read)
    WHERE is_read = FALSE;

CREATE INDEX IF NOT EXISTS idx_notification_inbox_active
    ON notification_inbox (project_id, user_id, created_at DESC)
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_notification_inbox_starred
    ON notification_inbox (project_id, user_id, starred_at DESC)
    WHERE is_starred = TRUE AND deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_notification_inbox_category
    ON notification_inbox (project_id, user_id, category)
    WHERE deleted_at IS NULL;
