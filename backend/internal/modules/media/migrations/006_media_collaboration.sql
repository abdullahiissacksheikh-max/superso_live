-- Enable pgcrypto for gen_random_bytes() — required for token/secret column defaults.
-- Safe on Neon and all standard PostgreSQL 13+ deployments.
CREATE EXTENSION IF NOT EXISTS pgcrypto;

-- ── Media Engine V6 — Enterprise Collaboration Platform ───────────────────────
--
-- Extends the media engine with:
--   1. Live participant state columns (camera, mic, screen, video, pin, spotlight)
--   2. Session join token + guest access control
--   3. session_invitations — full invite workflow
--   4. session_links       — typed share links (join/viewer/host/moderator/guest)
--   5. session_webhooks    — per-project webhook registrations
--   6. session_webhook_deliveries — delivery log
--
-- All ALTERs use IF NOT EXISTS so the migration is re-runnable.
-- Runs after 005_media_voice_rooms.sql.

-- ── live_participants: collaboration media state ───────────────────────────────

ALTER TABLE live_participants
    -- Current media device state (updated via telemetry push or moderation actions)
    ADD COLUMN IF NOT EXISTS camera_enabled      BOOLEAN     NOT NULL DEFAULT TRUE,
    ADD COLUMN IF NOT EXISTS microphone_enabled  BOOLEAN     NOT NULL DEFAULT TRUE,
    ADD COLUMN IF NOT EXISTS screen_share_active BOOLEAN     NOT NULL DEFAULT FALSE,

    -- Moderation state (set by host/moderator actions)
    ADD COLUMN IF NOT EXISTS video_hidden        BOOLEAN     NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS is_pinned           BOOLEAN     NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS is_spotlighted      BOOLEAN     NOT NULL DEFAULT FALSE,

    -- Last meaningful interaction timestamp
    ADD COLUMN IF NOT EXISTS last_activity_at    TIMESTAMPTZ;

-- ── live_sessions: public join token + guest policy ───────────────────────────

ALTER TABLE live_sessions
    -- Auto-generated unique token for public/invite join URLs.
    -- Format: /join/<token>  →  resolves session, validates visibility policy.
    ADD COLUMN IF NOT EXISTS join_token          TEXT        UNIQUE DEFAULT encode(gen_random_bytes(20), 'hex'),

    -- Whether unauthenticated (guest) users are allowed to join.
    -- Ignored when visibility = 'private' (auth always required).
    ADD COLUMN IF NOT EXISTS guest_allowed       BOOLEAN     NOT NULL DEFAULT TRUE;

-- ── session_invitations ───────────────────────────────────────────────────────
--
-- Tracks per-session invitations. Supports user, guest, email, SMS, and
-- open-link invite types with optional expiry and one-time-use enforcement.

CREATE TABLE IF NOT EXISTS session_invitations (
    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    session_id      UUID        NOT NULL REFERENCES live_sessions(id) ON DELETE CASCADE,
    project_id      UUID        NOT NULL,

    -- Who sent the invite (NULL = SDK / system-generated)
    invited_by      UUID,

    -- Type determines delivery channel and token behaviour
    invite_type     TEXT        NOT NULL DEFAULT 'link',
    -- Values: link | user | guest | email | sms

    -- Current lifecycle status
    status          TEXT        NOT NULL DEFAULT 'pending',
    -- Values: pending | accepted | declined | expired | revoked

    -- Channel-specific destination
    email           TEXT,
    phone           TEXT,

    -- Specific user being invited (optional; used for invite_type = 'user')
    invited_user_id UUID,

    -- Cryptographic token embedded in the invite URL
    token           TEXT        NOT NULL UNIQUE DEFAULT encode(gen_random_bytes(24), 'hex'),

    -- Use counting (max_uses = 0 means unlimited)
    max_uses        INTEGER     NOT NULL DEFAULT 1,
    uses_count      INTEGER     NOT NULL DEFAULT 0,

    -- Lifecycle timestamps
    expires_at      TIMESTAMPTZ,
    accepted_at     TIMESTAMPTZ,
    declined_at     TIMESTAMPTZ,
    revoked_at      TIMESTAMPTZ,

    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_session_invitations_session
    ON session_invitations (session_id, status);

CREATE INDEX IF NOT EXISTS idx_session_invitations_token
    ON session_invitations (token);

CREATE INDEX IF NOT EXISTS idx_session_invitations_project
    ON session_invitations (project_id, created_at DESC);

-- ── session_links ─────────────────────────────────────────────────────────────
--
-- Typed share links for a session. Each link type carries different implied
-- permissions (host > moderator > join > viewer > guest).

CREATE TABLE IF NOT EXISTS session_links (
    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    session_id      UUID        NOT NULL REFERENCES live_sessions(id) ON DELETE CASCADE,
    project_id      UUID        NOT NULL,

    -- Link type determines which role the bearer receives on join
    link_type       TEXT        NOT NULL DEFAULT 'join',
    -- Values: join | viewer | host | moderator | guest

    -- URL-safe token embedded in the share URL
    token           TEXT        NOT NULL UNIQUE DEFAULT encode(gen_random_bytes(20), 'hex'),

    -- Human-readable label (e.g. "Reviewer access", "Team link")
    label           TEXT,

    is_active       BOOLEAN     NOT NULL DEFAULT TRUE,

    -- Use counting (0 = unlimited)
    max_uses        INTEGER     NOT NULL DEFAULT 0,
    uses_count      INTEGER     NOT NULL DEFAULT 0,

    expires_at      TIMESTAMPTZ,

    created_by      UUID,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_session_links_session
    ON session_links (session_id, is_active);

CREATE INDEX IF NOT EXISTS idx_session_links_token
    ON session_links (token);

-- ── session_webhooks ──────────────────────────────────────────────────────────
--
-- Per-project webhook endpoint registrations. Events are filtered per webhook.
-- Payloads are HMAC-SHA256 signed using the stored secret.

CREATE TABLE IF NOT EXISTS session_webhooks (
    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id      UUID        NOT NULL,

    -- The HTTPS endpoint that receives POST requests
    url             TEXT        NOT NULL,

    -- HMAC-SHA256 signing secret (hex, 32 random bytes)
    secret          TEXT        NOT NULL DEFAULT encode(gen_random_bytes(32), 'hex'),

    -- Subscribed event types (empty = all events)
    events          TEXT[]      NOT NULL DEFAULT '{}',

    is_active       BOOLEAN     NOT NULL DEFAULT TRUE,

    -- Optional human-readable label
    description     TEXT,

    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_session_webhooks_project
    ON session_webhooks (project_id, is_active);

-- ── session_webhook_deliveries ────────────────────────────────────────────────
--
-- Immutable delivery log. One row per dispatch attempt.

CREATE TABLE IF NOT EXISTS session_webhook_deliveries (
    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    webhook_id      UUID        NOT NULL REFERENCES session_webhooks(id) ON DELETE CASCADE,

    event_type      TEXT        NOT NULL,
    session_id      UUID,

    -- Full JSON payload sent to the endpoint
    payload         JSONB       NOT NULL DEFAULT '{}',

    -- HTTP response received
    response_status INTEGER,
    response_body   TEXT,

    attempt         INTEGER     NOT NULL DEFAULT 1,
    success         BOOLEAN     NOT NULL DEFAULT FALSE,

    delivered_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_webhook_deliveries_webhook
    ON session_webhook_deliveries (webhook_id, delivered_at DESC);

CREATE INDEX IF NOT EXISTS idx_webhook_deliveries_session
    ON session_webhook_deliveries (session_id, event_type);

-- ── live_participants indexes ─────────────────────────────────────────────────

-- Pinned and spotlighted participants for fast dashboard query
CREATE INDEX IF NOT EXISTS idx_live_participants_pinned
    ON live_participants (session_id, is_pinned)
    WHERE is_pinned = TRUE;

CREATE INDEX IF NOT EXISTS idx_live_participants_spotlighted
    ON live_participants (session_id, is_spotlighted)
    WHERE is_spotlighted = TRUE;

-- Active speakers (camera on, not hidden, currently joined)
CREATE INDEX IF NOT EXISTS idx_live_participants_camera
    ON live_participants (session_id, camera_enabled, video_hidden)
    WHERE status = 'joined';

-- ── live_sessions index ───────────────────────────────────────────────────────

CREATE INDEX IF NOT EXISTS idx_live_sessions_join_token
    ON live_sessions (join_token)
    WHERE join_token IS NOT NULL;
