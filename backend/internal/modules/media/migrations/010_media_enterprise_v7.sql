-- Migration 010: Enterprise v7 — Classroom, Polls, Reactions, Attendance, Chat, Speaker Queue
--
-- Adds:
--   • Extended participant fields: classroom_role, hand raise priority/emoji/type,
--     force_muted, speaker queue position + timer
--   • Extended session fields: session_mode, classroom features toggles, stage_locked,
--     speaker timer, topic
--   • classroom_reactions       — real-time emoji reactions
--   • session_polls             — session-scoped polls
--   • session_poll_responses    — individual poll answers
--   • whiteboard_sessions       — collaborative whiteboard state
--   • attendance_records        — classroom attendance tracking
--   • session_chat_messages     — in-session chat (post-join; distinct from lobby chat)
--   • speaker_queue_entries     — ordered speaker queue for voice room stage management
--
-- All ALTERs use IF NOT EXISTS — idempotent and safe to re-run.
-- All CREATE TABLE / CREATE INDEX use IF NOT EXISTS.
-- No existing columns are removed or renamed.
-- Backward compatible: all new session/participant columns have safe defaults or are nullable.

-- ── Extended live_participants columns ────────────────────────────────────────

ALTER TABLE live_participants
    -- classroom_role: extended dynamic role for classroom/webinar sessions.
    --   Values: viewer | audience | speaker | presenter | moderator | co_host |
    --           assistant_teacher | teacher | owner | guest | external_guest
    --   Starts as 'viewer'; elevated by teacher/host actions.
    ADD COLUMN IF NOT EXISTS classroom_role          TEXT        NOT NULL DEFAULT 'viewer',

    -- hand_raise_priority: higher value = more urgent; used to sort the raise-hand queue.
    ADD COLUMN IF NOT EXISTS hand_raise_priority     INT         NOT NULL DEFAULT 0,

    -- hand_raise_emoji: optional emoji the participant chose when raising their hand.
    ADD COLUMN IF NOT EXISTS hand_raise_emoji        TEXT,

    -- hand_raise_question_type: context for the raise-hand request.
    --   Values: general | question | comment
    ADD COLUMN IF NOT EXISTS hand_raise_question_type TEXT       NOT NULL DEFAULT 'general',

    -- force_muted: set true by teacher/moderator; participant cannot self-unmute.
    --   Distinct from can_unmute (migration 008) in that force_muted is the v7 flag
    --   driven by the speaker-queue / classroom engine.
    ADD COLUMN IF NOT EXISTS force_muted             BOOLEAN     NOT NULL DEFAULT FALSE,

    -- speaker_queue_position: NULL = not in speaker queue; 1 = next to speak.
    --   Updated atomically by the SpeakerQueue service to avoid gaps.
    ADD COLUMN IF NOT EXISTS speaker_queue_position  INT,

    -- speaker_timer_started_at: when the speaker queue timer began for this participant.
    --   NULL when no timer is active.
    ADD COLUMN IF NOT EXISTS speaker_timer_started_at TIMESTAMPTZ;

-- ── Extended live_sessions columns ───────────────────────────────────────────

ALTER TABLE live_sessions
    -- session_mode: high-level mode determining default feature set.
    --   Values: conference | classroom | webinar | voice
    ADD COLUMN IF NOT EXISTS session_mode            TEXT        NOT NULL DEFAULT 'conference',

    -- classroom_mode: when true the classroom feature set is active
    --   (attendance, polls, whiteboard, reactions, chat).
    ADD COLUMN IF NOT EXISTS classroom_mode          BOOLEAN     NOT NULL DEFAULT FALSE,

    -- attendance_enabled: track join/leave events per participant.
    ADD COLUMN IF NOT EXISTS attendance_enabled      BOOLEAN     NOT NULL DEFAULT FALSE,

    -- reactions_enabled: allow emoji reactions during the session.
    ADD COLUMN IF NOT EXISTS reactions_enabled       BOOLEAN     NOT NULL DEFAULT TRUE,

    -- polls_enabled: allow host to create and launch polls.
    ADD COLUMN IF NOT EXISTS polls_enabled           BOOLEAN     NOT NULL DEFAULT FALSE,

    -- whiteboard_enabled: allow collaborative whiteboard.
    ADD COLUMN IF NOT EXISTS whiteboard_enabled      BOOLEAN     NOT NULL DEFAULT FALSE,

    -- chat_enabled: allow in-session chat messages.
    ADD COLUMN IF NOT EXISTS chat_enabled            BOOLEAN     NOT NULL DEFAULT TRUE,

    -- stage_locked: when true, no new stage requests or hand-raise approvals accepted.
    ADD COLUMN IF NOT EXISTS stage_locked            BOOLEAN     NOT NULL DEFAULT FALSE,

    -- speaker_timer_seconds: per-speaker time limit in seconds; 0 = unlimited.
    ADD COLUMN IF NOT EXISTS speaker_timer_seconds   INT         NOT NULL DEFAULT 0,

    -- allow_self_unmute: when false, only host/teacher can unmute participants.
    ADD COLUMN IF NOT EXISTS allow_self_unmute       BOOLEAN     NOT NULL DEFAULT TRUE,

    -- topic: optional session topic / agenda displayed in the UI.
    ADD COLUMN IF NOT EXISTS topic                   TEXT,

    -- spatial_audio_enabled: placeholder for future spatial audio; stored now for SDK compat.
    ADD COLUMN IF NOT EXISTS spatial_audio_enabled   BOOLEAN     NOT NULL DEFAULT FALSE;

-- ── classroom_reactions ───────────────────────────────────────────────────────
-- Append-only log of emoji reactions sent during a session.
-- Rows are never updated. Queries aggregate by emoji for reaction counts.

CREATE TABLE IF NOT EXISTS classroom_reactions (
    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    session_id      UUID        NOT NULL REFERENCES live_sessions(id) ON DELETE CASCADE,
    participant_id  UUID        NOT NULL REFERENCES live_participants(id) ON DELETE CASCADE,
    project_id      UUID        NOT NULL,

    -- emoji: the reaction emoji (e.g. "👍", "❤️", "😂", "🙌", "🔥", "👏").
    emoji           TEXT        NOT NULL,

    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Fast session-scoped reaction queries.
CREATE INDEX IF NOT EXISTS idx_cr_session
    ON classroom_reactions (session_id, created_at DESC);

-- Participant reaction history.
CREATE INDEX IF NOT EXISTS idx_cr_participant
    ON classroom_reactions (participant_id, created_at DESC);

-- ── session_polls ─────────────────────────────────────────────────────────────
-- Polls created by the host/teacher during a session.

CREATE TABLE IF NOT EXISTS session_polls (
    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    session_id      UUID        NOT NULL REFERENCES live_sessions(id) ON DELETE CASCADE,
    project_id      UUID        NOT NULL,
    created_by      UUID        NOT NULL REFERENCES live_participants(id) ON DELETE CASCADE,

    -- question: the poll prompt shown to participants.
    question        TEXT        NOT NULL,

    -- options: JSON array of option strings, e.g. ["Option A", "Option B", "Option C"].
    options         JSONB       NOT NULL DEFAULT '[]',

    -- status: lifecycle state.
    --   Values: draft | active | ended
    status          TEXT        NOT NULL DEFAULT 'draft',

    -- allow_multiple: when true participants may select more than one option.
    allow_multiple  BOOLEAN     NOT NULL DEFAULT FALSE,

    -- anonymous: when true responses are not linked to participant identities in results.
    anonymous       BOOLEAN     NOT NULL DEFAULT FALSE,

    -- activated_at / ended_at: timestamps when host started and stopped the poll.
    activated_at    TIMESTAMPTZ,
    ended_at        TIMESTAMPTZ,

    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Active polls for a session (host dashboard query).
CREATE INDEX IF NOT EXISTS idx_sp_session_status
    ON session_polls (session_id, status);

-- ── session_poll_responses ────────────────────────────────────────────────────
-- Individual participant responses to a poll.
-- One row per (poll, participant, option_index) for multi-select support.

CREATE TABLE IF NOT EXISTS session_poll_responses (
    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    poll_id         UUID        NOT NULL REFERENCES session_polls(id) ON DELETE CASCADE,
    session_id      UUID        NOT NULL,
    project_id      UUID        NOT NULL,
    participant_id  UUID        NOT NULL REFERENCES live_participants(id) ON DELETE CASCADE,

    -- option_index: 0-based index into session_polls.options array.
    option_index    INT         NOT NULL,

    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- One response per participant per option per poll (prevents double-voting).
CREATE UNIQUE INDEX IF NOT EXISTS idx_spr_unique_vote
    ON session_poll_responses (poll_id, participant_id, option_index);

-- Result aggregation index.
CREATE INDEX IF NOT EXISTS idx_spr_poll
    ON session_poll_responses (poll_id, option_index);

-- ── whiteboard_sessions ───────────────────────────────────────────────────────
-- Tracks the whiteboard state for a session. One active whiteboard per session.
-- The actual drawing data (strokes) is managed by the client via WebSocket and
-- is not stored server-side in v7 — only metadata and participant access are tracked.

CREATE TABLE IF NOT EXISTS whiteboard_sessions (
    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    session_id      UUID        NOT NULL REFERENCES live_sessions(id) ON DELETE CASCADE,
    project_id      UUID        NOT NULL,
    created_by      UUID        NOT NULL REFERENCES live_participants(id) ON DELETE CASCADE,

    -- status: lifecycle state.
    --   Values: active | ended
    status          TEXT        NOT NULL DEFAULT 'active',

    -- background: optional background colour or template name.
    background      TEXT,

    -- allow_participant_draw: when false only the teacher/presenter can draw.
    allow_participant_draw BOOLEAN NOT NULL DEFAULT FALSE,

    -- title: optional whiteboard title.
    title           TEXT,

    started_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    ended_at        TIMESTAMPTZ,

    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- At most one active whiteboard per session.
CREATE UNIQUE INDEX IF NOT EXISTS idx_ws_session_active
    ON whiteboard_sessions (session_id)
    WHERE status = 'active';

-- ── attendance_records ────────────────────────────────────────────────────────
-- Append-only join/leave events per participant.
-- Multiple join/leave pairs are allowed for participants who reconnect.

CREATE TABLE IF NOT EXISTS attendance_records (
    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    session_id      UUID        NOT NULL REFERENCES live_sessions(id) ON DELETE CASCADE,
    participant_id  UUID        NOT NULL REFERENCES live_participants(id) ON DELETE CASCADE,
    project_id      UUID        NOT NULL,

    -- user_id: the application user ID (from the JWT / external ID); may be null for guests.
    user_id         TEXT,

    -- event: type of attendance event.
    --   Values: joined | left | rejoined | kicked | timeout
    event           TEXT        NOT NULL DEFAULT 'joined',

    -- duration_sec: seconds the participant was present before this leave event.
    --   Null for join events; populated on leave/kicked/timeout.
    duration_sec    INT,

    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Session attendance report.
CREATE INDEX IF NOT EXISTS idx_ar_session
    ON attendance_records (session_id, created_at ASC);

-- Participant attendance history.
CREATE INDEX IF NOT EXISTS idx_ar_participant
    ON attendance_records (participant_id, created_at ASC);

-- ── session_chat_messages ─────────────────────────────────────────────────────
-- In-session chat. This is distinct from lobby_chat_messages (migration 009)
-- which covers the pre-join waiting room. session_chat_messages are only visible
-- to participants who are inside the live session.

CREATE TABLE IF NOT EXISTS session_chat_messages (
    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    session_id      UUID        NOT NULL REFERENCES live_sessions(id) ON DELETE CASCADE,
    participant_id  UUID        NOT NULL REFERENCES live_participants(id) ON DELETE CASCADE,
    project_id      UUID        NOT NULL,

    -- body: the message text; plain text only in v7.
    body            TEXT        NOT NULL,

    -- message_type: content category.
    --   Values: text | system | poll_announcement | whiteboard_announcement
    message_type    TEXT        NOT NULL DEFAULT 'text',

    -- reply_to_id: optional parent message for threaded replies.
    reply_to_id     UUID        REFERENCES session_chat_messages(id) ON DELETE SET NULL,

    -- is_pinned: teacher/moderator may pin messages for all participants to see.
    is_pinned       BOOLEAN     NOT NULL DEFAULT FALSE,

    -- is_deleted: soft-delete; deleted messages show "[message removed]" in clients.
    is_deleted      BOOLEAN     NOT NULL DEFAULT FALSE,

    -- reactions: JSON map of emoji → count, e.g. {"👍": 3, "❤️": 1}.
    --   Updated in-place by the chat service.
    reactions       JSONB       NOT NULL DEFAULT '{}',

    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Chronological message feed for a session.
CREATE INDEX IF NOT EXISTS idx_scm_session
    ON session_chat_messages (session_id, created_at ASC)
    WHERE is_deleted = FALSE;

-- Pinned messages query.
CREATE INDEX IF NOT EXISTS idx_scm_pinned
    ON session_chat_messages (session_id, is_pinned)
    WHERE is_pinned = TRUE AND is_deleted = FALSE;

-- Participant message history.
CREATE INDEX IF NOT EXISTS idx_scm_participant
    ON session_chat_messages (participant_id, created_at DESC);

-- ── speaker_queue_entries ─────────────────────────────────────────────────────
-- Ordered queue of participants waiting to speak in a voice room or classroom session.
-- The service manages position numbering and ensures no gaps after removal.
-- A participant may appear at most once in the active queue per session.

CREATE TABLE IF NOT EXISTS speaker_queue_entries (
    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    session_id      UUID        NOT NULL REFERENCES live_sessions(id) ON DELETE CASCADE,
    participant_id  UUID        NOT NULL REFERENCES live_participants(id) ON DELETE CASCADE,
    project_id      UUID        NOT NULL,

    -- position: 1-based queue position. Recomputed after any add/remove.
    position        INT         NOT NULL,

    -- status: current state of the queue entry.
    --   Values: waiting | speaking | done | removed
    status          TEXT        NOT NULL DEFAULT 'waiting',

    -- reason: optional participant note ("I have a question about slide 3").
    reason          TEXT,

    -- priority: elevated by teacher to bump a participant to the front.
    priority        INT         NOT NULL DEFAULT 0,

    -- started_at: when the participant was promoted to "speaking".
    started_at      TIMESTAMPTZ,

    -- ended_at: when their speaking slot ended.
    ended_at        TIMESTAMPTZ,

    -- duration_sec: how long they spoke; populated on transition to done/removed.
    duration_sec    INT,

    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- One active queue entry per participant per session.
CREATE UNIQUE INDEX IF NOT EXISTS idx_sqe_active_participant
    ON speaker_queue_entries (session_id, participant_id)
    WHERE status IN ('waiting', 'speaking');

-- Fast ordered queue read.
CREATE INDEX IF NOT EXISTS idx_sqe_queue_order
    ON speaker_queue_entries (session_id, priority DESC, position ASC)
    WHERE status = 'waiting';

-- Currently speaking participant.
CREATE INDEX IF NOT EXISTS idx_sqe_speaking
    ON speaker_queue_entries (session_id)
    WHERE status = 'speaking';
