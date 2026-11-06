-- ── Media Engine V7 — Stage Management Engine ─────────────────────────────────
--
-- Adds a complete participant stage state machine to live_participants:
--   • participant_state      — live position on stage (distinct from 'status')
--   • camera_permission      — host-controlled: participant may use camera
--   • microphone_permission  — host-controlled: participant may use microphone
--   • screen_permission      — host-controlled: participant may share screen
--   • publish_permission     — host-controlled: participant may publish any track
--   • stage_requested_at     — when participant raised hand
--   • stage_promoted_at      — when participant was promoted to publisher
--   • stage_demoted_at       — when participant was last demoted to viewer
--   • screen_requested_at    — when participant requested screen share
--   • screen_started_at      — when screen share was activated
--   • approved_by            — UUID of participant who approved last promotion
--   • last_permission_change — last time any permission column was modified
--
-- Participant state machine:
--
--   viewer ──────────────────────────────────────────────────┐
--     │  └─ raise_hand ──────────────────────────────────┐  │
--     │                                                  │  │
--     │        requested_stage ──────────────────────────┘  │
--     │           │   └─ approved ─────────────────────┐    │
--     │           │                                    │    │
--     ├─ invited ─────────────────────────────────┐   │    │
--     │        invited_to_stage ──────────────────┘   │    │
--     │                │  └─ accepted ─────────────────┘    │
--     │                │                                     │
--     │              publisher ──────────────────────────────┘
--     │                │  └─ start_screen ──► screen_presenter
--     │                │                           │
--     │          muted/removed/kicked ◄─────────────┘
--     │
--   waiting (optional waiting-room state before any promotion)
--
-- All ALTERs use IF NOT EXISTS so this migration is idempotent.
-- Runs after 006_media_collaboration.sql.

ALTER TABLE live_participants
    -- Stage state.
    -- Distinct from the session-membership 'status' column.
    -- Values: viewer | waiting | requested_stage | invited_to_stage |
    --         publisher | screen_presenter | muted | removed | kicked
    ADD COLUMN IF NOT EXISTS participant_state      TEXT        NOT NULL DEFAULT 'viewer',

    -- Per-device capability grants (host-controlled booleans).
    -- These are distinct from the telemetry booleans (camera_enabled etc.)
    -- which reflect what the client *is* doing; these reflect what the host
    -- *allows* the client to do.
    ADD COLUMN IF NOT EXISTS camera_permission      BOOLEAN     NOT NULL DEFAULT TRUE,
    ADD COLUMN IF NOT EXISTS microphone_permission  BOOLEAN     NOT NULL DEFAULT TRUE,
    ADD COLUMN IF NOT EXISTS screen_permission      BOOLEAN     NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS publish_permission     BOOLEAN     NOT NULL DEFAULT FALSE,

    -- Stage lifecycle timestamps
    ADD COLUMN IF NOT EXISTS stage_requested_at     TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS stage_promoted_at      TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS stage_demoted_at       TIMESTAMPTZ,

    -- Screen share lifecycle timestamps
    ADD COLUMN IF NOT EXISTS screen_requested_at    TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS screen_started_at      TIMESTAMPTZ,

    -- The participant who last approved this participant's stage promotion.
    -- Nullable: NULL means promoted directly by a server-side action.
    ADD COLUMN IF NOT EXISTS approved_by            UUID,

    -- Timestamp of the last host-initiated permission change on this participant.
    ADD COLUMN IF NOT EXISTS last_permission_change TIMESTAMPTZ;

-- ── Indexes ───────────────────────────────────────────────────────────────────

-- Partial index for fast stage-request dashboard queries.
CREATE INDEX IF NOT EXISTS idx_lp_stage_requested
    ON live_participants (session_id, stage_requested_at ASC)
    WHERE participant_state = 'requested_stage';

-- Partial index for listing active publishers and screen presenters.
CREATE INDEX IF NOT EXISTS idx_lp_on_stage
    ON live_participants (session_id, stage_promoted_at)
    WHERE participant_state IN ('publisher', 'screen_presenter');

-- Partial index for pending invites (host sent, participant hasn't responded).
CREATE INDEX IF NOT EXISTS idx_lp_invited_to_stage
    ON live_participants (session_id)
    WHERE participant_state = 'invited_to_stage';
