-- ── Media Engine V2 — SDK-First Architecture ─────────────────────────────────
--
-- Removes OBS/RTMP/Recording artifacts; adds SDK-first publisher/participant
-- concepts. Runs after 001_media_core.sql.
--
-- Guiding principle: every ALTER uses IF EXISTS / IF NOT EXISTS so this
-- migration is re-runnable and works on both fresh and existing databases.

-- ── Drop removed tables ────────────────────────────────────────────────────────

DROP TABLE IF EXISTS live_recordings CASCADE;
DROP TABLE IF EXISTS live_stream_keys CASCADE;

-- Drop associated indexes (idempotent)
DROP INDEX IF EXISTS idx_live_recordings_session;
DROP INDEX IF EXISTS idx_live_recordings_project;
DROP INDEX IF EXISTS idx_live_stream_keys_project;

-- ── media_settings ─────────────────────────────────────────────────────────────
-- Remove broadcasting/recording columns; add SDK-first publisher capacity and
-- voice room settings.

ALTER TABLE media_settings
    DROP COLUMN IF EXISTS rtmp_enabled,
    DROP COLUMN IF EXISTS hls_enabled,
    DROP COLUMN IF EXISTS recording_enabled,
    DROP COLUMN IF EXISTS recording_storage,
    DROP COLUMN IF EXISTS recording_format,
    DROP COLUMN IF EXISTS recording_max_duration_sec,
    DROP COLUMN IF EXISTS recording_auto_start,
    DROP COLUMN IF EXISTS chat_default,
    DROP COLUMN IF EXISTS reactions_default,
    ADD COLUMN IF NOT EXISTS voice_rooms_enabled       BOOLEAN NOT NULL DEFAULT TRUE,
    ADD COLUMN IF NOT EXISTS max_publishers_per_session  INTEGER NOT NULL DEFAULT 10,
    ADD COLUMN IF NOT EXISTS max_participants_per_session INTEGER NOT NULL DEFAULT 1000,
    ADD COLUMN IF NOT EXISTS connection_timeout_sec      INTEGER NOT NULL DEFAULT 30;

-- Migrate max_broadcasters_per_session → max_publishers_per_session
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_name = 'media_settings'
          AND column_name = 'max_broadcasters_per_session'
    ) THEN
        UPDATE media_settings
        SET max_publishers_per_session = max_broadcasters_per_session;
        ALTER TABLE media_settings DROP COLUMN max_broadcasters_per_session;
    END IF;
END $$;

-- Migrate max_viewers_per_session → max_participants_per_session
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_name = 'media_settings'
          AND column_name = 'max_viewers_per_session'
    ) THEN
        UPDATE media_settings
        SET max_participants_per_session = max_viewers_per_session;
        ALTER TABLE media_settings DROP COLUMN max_viewers_per_session;
    END IF;
END $$;

-- ── live_sessions ──────────────────────────────────────────────────────────────
-- Replace broadcaster/viewer capacity with publisher/participant model.
-- Remove chat/reactions/recording/stream-key columns.

ALTER TABLE live_sessions
    DROP COLUMN IF EXISTS recording_enabled,
    DROP COLUMN IF EXISTS stream_key_id,
    DROP COLUMN IF EXISTS chat_enabled,
    DROP COLUMN IF EXISTS reactions_enabled,
    ADD COLUMN IF NOT EXISTS voice_room        BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS max_publishers    INTEGER NOT NULL DEFAULT 10,
    ADD COLUMN IF NOT EXISTS max_participants  INTEGER NOT NULL DEFAULT 1000,
    ADD COLUMN IF NOT EXISTS peak_publishers   INTEGER NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS peak_participants INTEGER NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS total_participants INTEGER NOT NULL DEFAULT 0;

-- Migrate max_broadcasters → max_publishers
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_name = 'live_sessions' AND column_name = 'max_broadcasters'
    ) THEN
        UPDATE live_sessions SET max_publishers = max_broadcasters;
        ALTER TABLE live_sessions DROP COLUMN max_broadcasters;
    END IF;
END $$;

-- Migrate max_viewers → max_participants
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_name = 'live_sessions' AND column_name = 'max_viewers'
    ) THEN
        UPDATE live_sessions SET max_participants = max_viewers;
        ALTER TABLE live_sessions DROP COLUMN max_viewers;
    END IF;
END $$;

-- Migrate peak_viewers → peak_participants
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_name = 'live_sessions' AND column_name = 'peak_viewers'
    ) THEN
        UPDATE live_sessions SET peak_participants = peak_viewers;
        ALTER TABLE live_sessions DROP COLUMN peak_viewers;
    END IF;
END $$;

-- Migrate total_viewers → total_participants
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_name = 'live_sessions' AND column_name = 'total_viewers'
    ) THEN
        UPDATE live_sessions SET total_participants = total_viewers;
        ALTER TABLE live_sessions DROP COLUMN total_viewers;
    END IF;
END $$;

-- ── live_participants ──────────────────────────────────────────────────────────
-- Add SDK-first connection and publisher state columns.

ALTER TABLE live_participants
    ADD COLUMN IF NOT EXISTS is_publisher     BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS connection_state TEXT    NOT NULL DEFAULT 'connected',
    ADD COLUMN IF NOT EXISTS network_quality  TEXT    NOT NULL DEFAULT 'unknown';

-- Rename broadcaster role to publisher
UPDATE live_participants SET role = 'publisher' WHERE role = 'broadcaster';
-- Rename viewer role to subscriber
UPDATE live_participants SET role = 'subscriber' WHERE role = 'viewer';

-- ── live_usage ─────────────────────────────────────────────────────────────────
-- Replace broadcaster/viewer/recording counters with publisher/participant model.

ALTER TABLE live_usage
    DROP COLUMN IF EXISTS total_recordings,
    DROP COLUMN IF EXISTS total_recording_size_bytes,
    ADD COLUMN IF NOT EXISTS total_publishers             BIGINT  NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS total_participants           BIGINT  NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS peak_concurrent_publishers   INTEGER NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS peak_concurrent_participants INTEGER NOT NULL DEFAULT 0;

-- Migrate total_broadcasters → total_publishers
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_name = 'live_usage' AND column_name = 'total_broadcasters'
    ) THEN
        UPDATE live_usage SET total_publishers = total_broadcasters;
        ALTER TABLE live_usage DROP COLUMN total_broadcasters;
    END IF;
END $$;

-- Migrate total_viewers → total_participants
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_name = 'live_usage' AND column_name = 'total_viewers'
    ) THEN
        UPDATE live_usage SET total_participants = total_viewers;
        ALTER TABLE live_usage DROP COLUMN total_viewers;
    END IF;
END $$;

-- Migrate peak_concurrent_viewers → peak_concurrent_participants
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_name = 'live_usage' AND column_name = 'peak_concurrent_viewers'
    ) THEN
        UPDATE live_usage SET peak_concurrent_participants = peak_concurrent_viewers;
        ALTER TABLE live_usage DROP COLUMN peak_concurrent_viewers;
    END IF;
END $$;

-- ── New Indexes ────────────────────────────────────────────────────────────────

CREATE INDEX IF NOT EXISTS idx_live_participants_publisher
    ON live_participants (session_id, is_publisher, status);

CREATE INDEX IF NOT EXISTS idx_live_sessions_voice_room
    ON live_sessions (project_id, voice_room, status);

CREATE INDEX IF NOT EXISTS idx_live_participants_project_publisher
    ON live_participants (project_id, is_publisher, joined_at DESC);
