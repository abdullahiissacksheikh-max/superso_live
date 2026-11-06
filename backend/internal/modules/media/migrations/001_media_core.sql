-- ── Media Engine — Core Schema ────────────────────────────────────────────────
--
-- The Media Engine persists only durable metadata here:
--   • media_settings   — per-project configuration
--   • live_sessions    — session lifecycle and metadata
--   • live_participants— broadcaster and viewer records
--   • live_recordings  — recording metadata and playback URLs
--   • live_stream_keys — RTMP ingestion credentials
--   • live_usage       — daily aggregated usage counters
--   • live_logs        — immutable audit trail
--
-- Active SFU rooms, peer connections, and ICE state are maintained entirely
-- in the engine process (pion/webrtc) and are NOT persisted.

-- ── media_settings ────────────────────────────────────────────────────────────
-- One row per project. Created on first dashboard visit or first API call.

CREATE TABLE IF NOT EXISTS media_settings (
    id                              UUID        NOT NULL DEFAULT gen_random_uuid(),
    project_id                      UUID        NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    enabled                         BOOLEAN     NOT NULL DEFAULT TRUE,
    -- Limits
    max_sessions                    INTEGER     NOT NULL DEFAULT 0,   -- 0 = unlimited
    max_broadcasters_per_session    INTEGER     NOT NULL DEFAULT 10,
    max_viewers_per_session         INTEGER     NOT NULL DEFAULT 1000,
    max_session_duration_sec        INTEGER     NOT NULL DEFAULT 0,   -- 0 = unlimited
    -- Transport
    webrtc_enabled                  BOOLEAN     NOT NULL DEFAULT TRUE,
    rtmp_enabled                    BOOLEAN     NOT NULL DEFAULT TRUE,
    hls_enabled                     BOOLEAN     NOT NULL DEFAULT TRUE,
    -- WebRTC / ICE
    stun_urls                       JSONB       NOT NULL DEFAULT '["stun:stun.l.google.com:19302"]',
    turn_enabled                    BOOLEAN     NOT NULL DEFAULT FALSE,
    turn_url                        TEXT,
    turn_username                   TEXT,
    turn_credential                 TEXT,
    -- Media quality
    simulcast_enabled               BOOLEAN     NOT NULL DEFAULT TRUE,
    adaptive_bitrate_enabled        BOOLEAN     NOT NULL DEFAULT TRUE,
    max_video_bitrate_kbps          INTEGER     NOT NULL DEFAULT 2500,
    max_audio_bitrate_kbps          INTEGER     NOT NULL DEFAULT 128,
    default_resolution              TEXT        NOT NULL DEFAULT '720p',
    default_fps                     INTEGER     NOT NULL DEFAULT 30,
    noise_suppression               BOOLEAN     NOT NULL DEFAULT TRUE,
    echo_cancellation               BOOLEAN     NOT NULL DEFAULT TRUE,
    -- Recording
    recording_enabled               BOOLEAN     NOT NULL DEFAULT FALSE,
    recording_storage               TEXT        NOT NULL DEFAULT 'local',  -- local|s3|gcs
    recording_format                TEXT        NOT NULL DEFAULT 'mp4',
    recording_max_duration_sec      INTEGER     NOT NULL DEFAULT 0,        -- 0 = unlimited
    recording_auto_start            BOOLEAN     NOT NULL DEFAULT FALSE,
    -- Session defaults
    waiting_room_default            BOOLEAN     NOT NULL DEFAULT FALSE,
    chat_default                    BOOLEAN     NOT NULL DEFAULT TRUE,
    reactions_default               BOOLEAN     NOT NULL DEFAULT TRUE,
    screen_share_default            BOOLEAN     NOT NULL DEFAULT TRUE,
    -- Moderation
    moderation_enabled              BOOLEAN     NOT NULL DEFAULT TRUE,
    -- Analytics / Audit
    analytics_enabled               BOOLEAN     NOT NULL DEFAULT TRUE,
    audit_enabled                   BOOLEAN     NOT NULL DEFAULT TRUE,
    created_at                      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at                      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (id),
    UNIQUE (project_id)
);

-- ── live_sessions ─────────────────────────────────────────────────────────────
-- One row per live session. Persists across its full lifecycle.

CREATE TABLE IF NOT EXISTS live_sessions (
    id                  UUID        NOT NULL DEFAULT gen_random_uuid(),
    project_id          UUID        NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    title               TEXT        NOT NULL,
    description         TEXT,
    type                TEXT        NOT NULL DEFAULT 'video',     -- video|audio|screen
    status              TEXT        NOT NULL DEFAULT 'scheduled', -- scheduled|waiting|live|paused|ended|cancelled
    visibility          TEXT        NOT NULL DEFAULT 'public',    -- public|private|password_protected|invite_only
    password_hash       TEXT,
    -- Capacity
    max_broadcasters    INTEGER     NOT NULL DEFAULT 10,
    max_viewers         INTEGER     NOT NULL DEFAULT 1000,
    -- Features
    recording_enabled   BOOLEAN     NOT NULL DEFAULT FALSE,
    waiting_room        BOOLEAN     NOT NULL DEFAULT FALSE,
    room_locked         BOOLEAN     NOT NULL DEFAULT FALSE,
    chat_enabled        BOOLEAN     NOT NULL DEFAULT TRUE,
    reactions_enabled   BOOLEAN     NOT NULL DEFAULT TRUE,
    screen_share_enabled BOOLEAN    NOT NULL DEFAULT TRUE,
    -- Stream key reference
    stream_key_id       UUID,
    -- Metadata
    metadata            JSONB       NOT NULL DEFAULT '{}',
    -- Timestamps
    scheduled_at        TIMESTAMPTZ,
    started_at          TIMESTAMPTZ,
    paused_at           TIMESTAMPTZ,
    ended_at            TIMESTAMPTZ,
    expires_at          TIMESTAMPTZ,
    -- Counters (denormalised for fast reads)
    peak_viewers        INTEGER     NOT NULL DEFAULT 0,
    total_viewers       INTEGER     NOT NULL DEFAULT 0,
    duration_sec        INTEGER     NOT NULL DEFAULT 0,
    -- Ownership
    created_by          UUID        NOT NULL,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (id)
);

-- ── live_participants ─────────────────────────────────────────────────────────
-- One row per join event. A user who joins, leaves, and rejoins produces two rows.

CREATE TABLE IF NOT EXISTS live_participants (
    id              UUID        NOT NULL DEFAULT gen_random_uuid(),
    session_id      UUID        NOT NULL REFERENCES live_sessions(id) ON DELETE CASCADE,
    project_id      UUID        NOT NULL,
    user_id         UUID,
    role            TEXT        NOT NULL DEFAULT 'viewer',  -- broadcaster|viewer|moderator
    display_name    TEXT,
    status          TEXT        NOT NULL DEFAULT 'joined',  -- joined|left|kicked|banned
    -- Media state at time of departure (snapshot)
    had_camera      BOOLEAN     NOT NULL DEFAULT FALSE,
    had_microphone  BOOLEAN     NOT NULL DEFAULT FALSE,
    had_screen      BOOLEAN     NOT NULL DEFAULT FALSE,
    was_muted       BOOLEAN     NOT NULL DEFAULT FALSE,
    -- Identity
    ip_address      TEXT,
    user_agent      TEXT,
    -- Timing
    joined_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    left_at         TIMESTAMPTZ,
    duration_sec    INTEGER     NOT NULL DEFAULT 0,
    PRIMARY KEY (id)
);

-- ── live_recordings ───────────────────────────────────────────────────────────
-- Recording metadata. Actual media files are managed by the recording subsystem.

CREATE TABLE IF NOT EXISTS live_recordings (
    id                  UUID        NOT NULL DEFAULT gen_random_uuid(),
    session_id          UUID        NOT NULL REFERENCES live_sessions(id) ON DELETE CASCADE,
    project_id          UUID        NOT NULL,
    status              TEXT        NOT NULL DEFAULT 'recording', -- recording|processing|ready|failed
    file_path           TEXT,
    file_size_bytes     BIGINT      NOT NULL DEFAULT 0,
    duration_sec        INTEGER     NOT NULL DEFAULT 0,
    format              TEXT        NOT NULL DEFAULT 'mp4',
    resolution          TEXT,
    bitrate_kbps        INTEGER,
    thumbnail_url       TEXT,
    playback_url        TEXT,
    metadata            JSONB       NOT NULL DEFAULT '{}',
    started_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    ended_at            TIMESTAMPTZ,
    processed_at        TIMESTAMPTZ,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (id)
);

-- ── live_stream_keys ──────────────────────────────────────────────────────────
-- RTMP stream credentials. Plaintext keys are never stored — only the SHA-256 hash.

CREATE TABLE IF NOT EXISTS live_stream_keys (
    id              UUID        NOT NULL DEFAULT gen_random_uuid(),
    project_id      UUID        NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    label           TEXT        NOT NULL DEFAULT 'Default',
    key_hash        TEXT        NOT NULL,   -- SHA-256(plaintext_key)
    key_prefix      TEXT        NOT NULL,   -- first 8 chars — shown in dashboard
    rtmp_url        TEXT        NOT NULL,   -- full RTMP ingest URL
    is_active       BOOLEAN     NOT NULL DEFAULT TRUE,
    last_used_at    TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (id),
    UNIQUE (key_hash)
);

-- ── live_usage ────────────────────────────────────────────────────────────────
-- Daily usage aggregates. Incremented atomically via ON CONFLICT DO UPDATE.

CREATE TABLE IF NOT EXISTS live_usage (
    id                              UUID    NOT NULL DEFAULT gen_random_uuid(),
    project_id                      UUID    NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    date                            DATE    NOT NULL DEFAULT CURRENT_DATE,
    total_sessions                  BIGINT  NOT NULL DEFAULT 0,
    total_broadcasters              BIGINT  NOT NULL DEFAULT 0,
    total_viewers                   BIGINT  NOT NULL DEFAULT 0,
    peak_concurrent_viewers         INTEGER NOT NULL DEFAULT 0,
    total_duration_sec              BIGINT  NOT NULL DEFAULT 0,
    total_recordings                BIGINT  NOT NULL DEFAULT 0,
    total_recording_size_bytes      BIGINT  NOT NULL DEFAULT 0,
    total_bandwidth_bytes           BIGINT  NOT NULL DEFAULT 0,
    total_errors                    BIGINT  NOT NULL DEFAULT 0,
    updated_at                      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (id),
    UNIQUE (project_id, date)
);

-- ── live_logs ─────────────────────────────────────────────────────────────────
-- Immutable audit trail. Rows are inserted only — never updated.

CREATE TABLE IF NOT EXISTS live_logs (
    id              UUID        NOT NULL DEFAULT gen_random_uuid(),
    project_id      UUID        NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    session_id      UUID        REFERENCES live_sessions(id) ON DELETE SET NULL,
    event_type      VARCHAR(100) NOT NULL,  -- session.created|session.started|session.ended|participant.joined|participant.left|participant.kicked|recording.started|recording.ended|stream_key.rotated|...
    actor_id        UUID,
    actor_type      VARCHAR(50)  NOT NULL DEFAULT 'user',   -- user|system|sdk|moderator
    participant_id  UUID         REFERENCES live_participants(id) ON DELETE SET NULL,
    ip_address      TEXT,
    result          VARCHAR(20)  NOT NULL DEFAULT 'success', -- success|failure|denied
    message         TEXT,
    metadata        JSONB        NOT NULL DEFAULT '{}',
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    PRIMARY KEY (id)
);

-- ── Indexes ───────────────────────────────────────────────────────────────────

CREATE INDEX IF NOT EXISTS idx_live_sessions_project_status
    ON live_sessions (project_id, status, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_live_sessions_project_created
    ON live_sessions (project_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_live_participants_session
    ON live_participants (session_id, role, status);

CREATE INDEX IF NOT EXISTS idx_live_participants_project
    ON live_participants (project_id, joined_at DESC);

CREATE INDEX IF NOT EXISTS idx_live_recordings_session
    ON live_recordings (session_id, status);

CREATE INDEX IF NOT EXISTS idx_live_recordings_project
    ON live_recordings (project_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_live_stream_keys_project
    ON live_stream_keys (project_id, is_active);

CREATE INDEX IF NOT EXISTS idx_live_usage_project_date
    ON live_usage (project_id, date DESC);

CREATE INDEX IF NOT EXISTS idx_live_logs_project_created
    ON live_logs (project_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_live_logs_session
    ON live_logs (session_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_live_logs_event_type
    ON live_logs (project_id, event_type);
