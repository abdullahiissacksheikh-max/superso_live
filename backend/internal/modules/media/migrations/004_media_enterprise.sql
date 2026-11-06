-- ── Media Engine V4 — Enterprise Metadata, Telemetry & Analytics ──────────────
--
-- Extends participant records with identity, SDK, telemetry, and quality data.
-- Adds live_tracks for per-track analytics and live_session_events for timelines.
-- All new columns are nullable/defaulted so existing rows are unaffected.

-- ── live_participants: enterprise fields ────────────────────────────────────────

ALTER TABLE live_participants
    -- Identity
    ADD COLUMN IF NOT EXISTS guest_id           TEXT,          -- guest_<8-char prefix>, set when is_guest=true

    -- SDK metadata (supplied via query params at connect time)
    ADD COLUMN IF NOT EXISTS sdk_version        TEXT,          -- '1.2.3' or 'superso-js/1.0.0'
    ADD COLUMN IF NOT EXISTS app_version        TEXT,          -- client application version
    ADD COLUMN IF NOT EXISTS platform           TEXT,          -- 'web' | 'ios' | 'android' | 'desktop' | 'server'

    -- WebRTC state (set via telemetry push, not from SFU directly)
    ADD COLUMN IF NOT EXISTS ice_state          TEXT,          -- 'connected' | 'failed' | 'disconnected' | etc.
    ADD COLUMN IF NOT EXISTS dtls_state         TEXT,          -- 'connected' | 'failed' | 'closed' | etc.

    -- Session outcome
    ADD COLUMN IF NOT EXISTS disconnect_reason  TEXT,          -- 'normal' | 'kicked' | 'timeout' | 'network_error'
    ADD COLUMN IF NOT EXISTS reconnect_count    INTEGER NOT NULL DEFAULT 0,

    -- Telemetry (updated via PATCH /participants/:id/telemetry)
    ADD COLUMN IF NOT EXISTS jitter_ms          NUMERIC(7,3),

    -- Connection quality score 0-100 (computed on each telemetry update)
    ADD COLUMN IF NOT EXISTS connection_score   INTEGER,       -- 0=unusable, 100=perfect

    -- Geo
    ADD COLUMN IF NOT EXISTS country            TEXT;          -- ISO 3166-1 alpha-2, e.g. 'US', 'GB'

-- Back-fill guest_id for existing guest rows
UPDATE live_participants
SET guest_id = 'guest_' || LEFT(id::text, 8)
WHERE is_guest = TRUE AND guest_id IS NULL;

-- ── live_tracks ────────────────────────────────────────────────────────────────
-- Records each media track published by a participant.
-- Rows are created when a publisher leaves (derived from had_camera/had_microphone/had_screen).
-- Can also be created via the telemetry push endpoint for real-time accuracy.

CREATE TABLE IF NOT EXISTS live_tracks (
    id              UUID    PRIMARY KEY DEFAULT gen_random_uuid(),
    session_id      UUID    NOT NULL REFERENCES live_sessions(id) ON DELETE CASCADE,
    project_id      UUID    NOT NULL,
    participant_id  UUID    NOT NULL REFERENCES live_participants(id) ON DELETE CASCADE,

    -- Track identity
    track_id        TEXT    NOT NULL,    -- SDK track ID or generated
    kind            TEXT    NOT NULL,    -- 'audio' | 'video'
    source          TEXT    NOT NULL,    -- 'camera' | 'microphone' | 'screen'

    -- Codec & encoding
    codec           TEXT,               -- 'VP8' | 'VP9' | 'H264' | 'AV1' | 'OPUS' | 'G711'
    ssrc            BIGINT,             -- original browser SSRC
    rid             TEXT,               -- simulcast RID
    mid             TEXT,               -- SDP MID

    -- State
    muted           BOOLEAN NOT NULL DEFAULT FALSE,
    enabled         BOOLEAN NOT NULL DEFAULT TRUE,

    -- Metrics (last known values)
    bitrate_kbps    INTEGER,
    width           INTEGER,
    height          INTEGER,
    fps             INTEGER,
    keyframe_count  INTEGER NOT NULL DEFAULT 0,
    packets_sent    BIGINT  NOT NULL DEFAULT 0,
    bytes_sent      BIGINT  NOT NULL DEFAULT 0,

    -- Lifetime
    started_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    ended_at        TIMESTAMPTZ,
    duration_sec    INTEGER NOT NULL DEFAULT 0,

    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- ── live_session_events ────────────────────────────────────────────────────────
-- Ordered timeline of significant events within a session.
-- Used to render the Session Timeline view in the dashboard.

CREATE TABLE IF NOT EXISTS live_session_events (
    id              UUID    PRIMARY KEY DEFAULT gen_random_uuid(),
    session_id      UUID    NOT NULL REFERENCES live_sessions(id) ON DELETE CASCADE,
    project_id      UUID    NOT NULL,
    participant_id  UUID    REFERENCES live_participants(id) ON DELETE SET NULL,

    -- Event classification
    event_type      TEXT    NOT NULL,   -- see constants below
    -- event_type values:
    --   session.created  session.started   session.ended
    --   participant.joined  participant.left  participant.kicked
    --   publisher.joined    publisher.left
    --   subscriber.joined   subscriber.left
    --   track.started       track.ended
    --   screen.started      screen.stopped
    --   connection.lost     connection.recovered
    --   ice.restart

    -- Contextual data (JSON)
    data            JSONB   NOT NULL DEFAULT '{}',

    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- ── Indexes ────────────────────────────────────────────────────────────────────

CREATE INDEX IF NOT EXISTS idx_live_participants_guest_id
    ON live_participants (guest_id)
    WHERE guest_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_live_participants_platform
    ON live_participants (project_id, platform)
    WHERE platform IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_live_participants_quality
    ON live_participants (project_id, connection_score DESC)
    WHERE connection_score IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_live_tracks_session
    ON live_tracks (session_id, kind);

CREATE INDEX IF NOT EXISTS idx_live_tracks_participant
    ON live_tracks (participant_id);

CREATE INDEX IF NOT EXISTS idx_live_tracks_project
    ON live_tracks (project_id, started_at DESC);

CREATE INDEX IF NOT EXISTS idx_live_session_events_session
    ON live_session_events (session_id, created_at ASC);

CREATE INDEX IF NOT EXISTS idx_live_session_events_participant
    ON live_session_events (participant_id, created_at ASC)
    WHERE participant_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_live_session_events_project
    ON live_session_events (project_id, created_at DESC);
