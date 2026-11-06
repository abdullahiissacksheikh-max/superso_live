-- Migration 006: Session/Device/Activity tracking
-- Extends auth_sessions with rich device+tracking fields.
-- Creates auth_devices (deduped per user/project/ua fingerprint).
-- Creates auth_activity (immutable audit log).

-- ── Extend auth_sessions ──────────────────────────────────────────────────────
ALTER TABLE auth_sessions
    ADD COLUMN IF NOT EXISTS device_name   TEXT,
    ADD COLUMN IF NOT EXISTS browser       TEXT,
    ADD COLUMN IF NOT EXISTS os            TEXT,
    ADD COLUMN IF NOT EXISTS country       TEXT,
    ADD COLUMN IF NOT EXISTS last_seen_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    ADD COLUMN IF NOT EXISTS revoked_at    TIMESTAMPTZ;

CREATE INDEX IF NOT EXISTS idx_auth_sessions_user
    ON auth_sessions (user_id, project_id, created_at DESC);

-- ── auth_devices ──────────────────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS auth_devices (
    id           UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id      UUID        NOT NULL REFERENCES auth_users(id)  ON DELETE CASCADE,
    project_id   UUID        NOT NULL REFERENCES projects(id)    ON DELETE CASCADE,
    device_name  TEXT        NOT NULL DEFAULT '',
    device_type  TEXT        NOT NULL DEFAULT 'unknown',   -- desktop | mobile | tablet | unknown
    browser      TEXT        NOT NULL DEFAULT '',
    os           TEXT        NOT NULL DEFAULT '',
    user_agent   TEXT        NOT NULL DEFAULT '',
    trusted      BOOLEAN     NOT NULL DEFAULT FALSE,
    first_seen_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_seen_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Deduplicate: one row per (user, project, user_agent fingerprint).
CREATE UNIQUE INDEX IF NOT EXISTS idx_auth_devices_fingerprint
    ON auth_devices (user_id, project_id, user_agent);

CREATE INDEX IF NOT EXISTS idx_auth_devices_user
    ON auth_devices (user_id, project_id, last_seen_at DESC);

-- ── auth_activity ─────────────────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS auth_activity (
    id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     UUID        NOT NULL REFERENCES auth_users(id)  ON DELETE CASCADE,
    project_id  UUID        NOT NULL REFERENCES projects(id)    ON DELETE CASCADE,
    event_type  TEXT        NOT NULL,
    ip_address  TEXT,
    user_agent  TEXT,
    metadata    JSONB,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_auth_activity_user
    ON auth_activity (user_id, project_id, created_at DESC);
