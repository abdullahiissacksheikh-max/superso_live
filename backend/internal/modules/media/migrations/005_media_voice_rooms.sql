-- ── Media Engine V5 — Enterprise Voice Rooms ──────────────────────────────────
--
-- Adds voice-room-specific columns to live_sessions and live_participants.
-- Runs after 004_media_enterprise.sql.
--
-- All ALTERs use IF NOT EXISTS so the migration is re-runnable.

-- ── live_sessions: voice room configuration ───────────────────────────────────

ALTER TABLE live_sessions
    -- Room type controls who can speak by default:
    --   open       — everyone can speak (default, backward-compatible)
    --   stage      — only speakers/hosts can speak; listeners are muted
    --   moderated  — anyone can speak but moderator must approve hand raises
    ADD COLUMN IF NOT EXISTS room_type                   TEXT    NOT NULL DEFAULT 'open',

    -- Stage/moderated-mode settings
    ADD COLUMN IF NOT EXISTS allow_listeners_to_speak    BOOLEAN NOT NULL DEFAULT TRUE,
    ADD COLUMN IF NOT EXISTS require_hand_raise          BOOLEAN NOT NULL DEFAULT FALSE,

    -- The participant ID of the current host (NULL until first host is set)
    ADD COLUMN IF NOT EXISTS host_participant_id         UUID    REFERENCES live_participants(id) ON DELETE SET NULL;

-- ── live_participants: voice role + live speaking state ───────────────────────

ALTER TABLE live_participants
    -- Voice role within a voice room session:
    --   host       — created the room or was transferred host
    --   moderator  — can mute/kick/promote/demote others
    --   speaker    — can speak (mic active)
    --   listener   — can hear but NOT speak (mic disabled)
    -- NULL for non-voice-room sessions (backward compatible).
    ADD COLUMN IF NOT EXISTS voice_role         TEXT,

    -- Live speaking state (updated via telemetry PATCH while session is active)
    ADD COLUMN IF NOT EXISTS is_muted           BOOLEAN     NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS is_speaking        BOOLEAN     NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS audio_level        NUMERIC(5,2),   -- 0.00–100.00, NULL = unknown
    ADD COLUMN IF NOT EXISTS last_spoke_at      TIMESTAMPTZ,

    -- Hand raise state
    ADD COLUMN IF NOT EXISTS hand_raised_at     TIMESTAMPTZ,   -- NULL = hand not raised

    -- Cumulative speaking time (seconds), updated at leave or periodically
    ADD COLUMN IF NOT EXISTS total_spoke_sec    INTEGER     NOT NULL DEFAULT 0;

-- ── New indexes ────────────────────────────────────────────────────────────────

-- Fast lookup of active speakers within a session
CREATE INDEX IF NOT EXISTS idx_live_participants_speaking
    ON live_participants (session_id, is_speaking, voice_role)
    WHERE is_speaking = TRUE;

-- Fast lookup of raised hands within a session (moderation queue)
CREATE INDEX IF NOT EXISTS idx_live_participants_hand_raised
    ON live_participants (session_id, hand_raised_at)
    WHERE hand_raised_at IS NOT NULL;

-- Voice rooms list — filter by room_type + status
CREATE INDEX IF NOT EXISTS idx_live_sessions_room_type
    ON live_sessions (project_id, room_type, status)
    WHERE voice_room = TRUE;
