-- Migration 009: Enterprise Collaboration v6
-- Breakout Rooms, Advanced Waiting Room Queue, Lobby Chat
-- All DDL is idempotent (IF NOT EXISTS).

-- ── Breakout Rooms ────────────────────────────────────────────────────────────

CREATE TABLE IF NOT EXISTS breakout_rooms (
    id                UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    session_id        UUID        NOT NULL REFERENCES live_sessions(id) ON DELETE CASCADE,
    project_id        UUID        NOT NULL,
    title             TEXT        NOT NULL DEFAULT 'Breakout Room',
    status            TEXT        NOT NULL DEFAULT 'open',   -- open | closed
    created_by        UUID,
    participant_count INT         NOT NULL DEFAULT 0,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    ended_at          TIMESTAMPTZ,
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_breakout_session   ON breakout_rooms (session_id);
CREATE INDEX IF NOT EXISTS idx_breakout_project   ON breakout_rooms (project_id);
CREATE INDEX IF NOT EXISTS idx_breakout_status    ON breakout_rooms (session_id, status);

-- Tracks which breakout room each participant currently belongs to.
-- A participant may be in at most one breakout room at a time (enforced by
-- the unique partial index on active assignments).
CREATE TABLE IF NOT EXISTS breakout_room_participants (
    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    breakout_room_id UUID       NOT NULL REFERENCES breakout_rooms(id) ON DELETE CASCADE,
    session_id      UUID        NOT NULL REFERENCES live_sessions(id)  ON DELETE CASCADE,
    participant_id  UUID        NOT NULL REFERENCES live_participants(id) ON DELETE CASCADE,
    project_id      UUID        NOT NULL,
    moved_by        UUID,
    joined_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    left_at         TIMESTAMPTZ
);

-- Only one active assignment per participant per session
CREATE UNIQUE INDEX IF NOT EXISTS idx_brp_one_active
    ON breakout_room_participants (participant_id)
    WHERE left_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_brp_room        ON breakout_room_participants (breakout_room_id);
CREATE INDEX IF NOT EXISTS idx_brp_participant  ON breakout_room_participants (participant_id);
CREATE INDEX IF NOT EXISTS idx_brp_session      ON breakout_room_participants (session_id);

-- ── Advanced Waiting Room Queue ───────────────────────────────────────────────

CREATE TABLE IF NOT EXISTS waiting_room_queue (
    id             UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    session_id     UUID        NOT NULL REFERENCES live_sessions(id) ON DELETE CASCADE,
    participant_id UUID        NOT NULL REFERENCES live_participants(id) ON DELETE CASCADE,
    project_id     UUID        NOT NULL,
    status         TEXT        NOT NULL DEFAULT 'waiting', -- waiting | admitted | rejected | expired | banned
    position       INT         NOT NULL DEFAULT 0,
    reviewed_by    UUID,
    reviewed_at    TIMESTAMPTZ,
    ban_reason     TEXT,
    ban_expires_at TIMESTAMPTZ,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- One active queue entry per participant per session
CREATE UNIQUE INDEX IF NOT EXISTS idx_wrq_one_active
    ON waiting_room_queue (session_id, participant_id)
    WHERE status = 'waiting';

CREATE INDEX IF NOT EXISTS idx_wrq_session        ON waiting_room_queue (session_id);
CREATE INDEX IF NOT EXISTS idx_wrq_participant     ON waiting_room_queue (participant_id);
CREATE INDEX IF NOT EXISTS idx_wrq_session_status  ON waiting_room_queue (session_id, status);

-- ── Lobby Chat Messages ───────────────────────────────────────────────────────

CREATE TABLE IF NOT EXISTS lobby_chat_messages (
    id             UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    session_id     UUID        NOT NULL REFERENCES live_sessions(id) ON DELETE CASCADE,
    participant_id UUID        NOT NULL REFERENCES live_participants(id) ON DELETE CASCADE,
    project_id     UUID        NOT NULL,
    sender_name    TEXT        NOT NULL DEFAULT '',
    body           TEXT        NOT NULL DEFAULT '',
    deleted        BOOLEAN     NOT NULL DEFAULT FALSE,
    deleted_by     UUID,
    deleted_at     TIMESTAMPTZ,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_lcm_session      ON lobby_chat_messages (session_id);
CREATE INDEX IF NOT EXISTS idx_lcm_participant  ON lobby_chat_messages (participant_id);
CREATE INDEX IF NOT EXISTS idx_lcm_session_time ON lobby_chat_messages (session_id, created_at);
