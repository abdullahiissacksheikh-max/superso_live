-- Migration 008: Unified Permission Engine
--
-- Adds:
--   • 8 new columns on live_participants for the unified request/permission model
--   • permission_requests — unified request tracking (camera, mic, screen, stage, speaking)
--   • permission_audit_log — immutable audit trail for every permission change
--   • Supporting indexes for fast queue queries and audit lookups
--
-- All ALTERs use IF NOT EXISTS — idempotent and safe to re-run.
-- All CREATE INDEX use IF NOT EXISTS — idempotent.
-- No existing columns are modified or removed.
-- Backward compatible: all new participant columns have safe defaults or are nullable.

-- ── New columns on live_participants ──────────────────────────────────────────

ALTER TABLE live_participants
    -- can_unmute: host-controlled flag; when false the participant cannot unmute themselves.
    ADD COLUMN IF NOT EXISTS can_unmute             BOOLEAN     NOT NULL DEFAULT TRUE,
    -- invited_at: timestamp when host sent a direct stage invitation.
    ADD COLUMN IF NOT EXISTS invited_at             TIMESTAMPTZ,
    -- accepted_at: timestamp when participant accepted a stage invitation.
    ADD COLUMN IF NOT EXISTS accepted_at            TIMESTAMPTZ,
    -- permission_updated_by: participant ID of the moderator who last changed permissions.
    ADD COLUMN IF NOT EXISTS permission_updated_by  UUID,
    -- request_reason: participant-supplied reason text for the pending request.
    ADD COLUMN IF NOT EXISTS request_reason         TEXT,
    -- request_type: type of the current pending request (camera/microphone/screen/stage/speaking).
    ADD COLUMN IF NOT EXISTS request_type           TEXT,
    -- camera_requested_at: when the participant last requested camera permission.
    ADD COLUMN IF NOT EXISTS camera_requested_at    TIMESTAMPTZ,
    -- mic_requested_at: when the participant last requested microphone permission.
    ADD COLUMN IF NOT EXISTS mic_requested_at       TIMESTAMPTZ;

-- ── permission_requests ───────────────────────────────────────────────────────
-- Unified request tracking for all resource types: camera, microphone, screen,
-- stage, and speaking. Each request progresses through a defined lifecycle.
-- A participant may have at most one PENDING request per (session, type) at a time
-- — enforced by the unique partial index below.

CREATE TABLE IF NOT EXISTS permission_requests (
    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    session_id      UUID        NOT NULL REFERENCES live_sessions(id) ON DELETE CASCADE,
    participant_id  UUID        NOT NULL REFERENCES live_participants(id) ON DELETE CASCADE,
    project_id      UUID        NOT NULL,

    -- request_type: what the participant is requesting.
    --   Values: camera | microphone | screen | stage | speaking
    request_type    TEXT        NOT NULL,

    -- status: current lifecycle state of the request.
    --   Values: pending | approved | denied | cancelled | expired
    status          TEXT        NOT NULL DEFAULT 'pending',

    -- reason: optional free-text reason supplied by the participant.
    reason          TEXT,

    -- reviewed_by: participant ID of the moderator who acted on this request.
    reviewed_by     UUID REFERENCES live_participants(id),
    -- reviewed_at: when the moderator acted.
    reviewed_at     TIMESTAMPTZ,
    -- expires_at: optional expiry; the engine marks the request expired if not reviewed.
    expires_at      TIMESTAMPTZ,

    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Only one pending request per participant per type per session at a time.
CREATE UNIQUE INDEX IF NOT EXISTS idx_pr_one_pending_per_type
    ON permission_requests (session_id, participant_id, request_type)
    WHERE status = 'pending';

-- Fast queue lookup: all pending requests for a session, oldest first.
CREATE INDEX IF NOT EXISTS idx_pr_session_pending
    ON permission_requests (session_id, created_at ASC)
    WHERE status = 'pending';

-- Participant history lookup.
CREATE INDEX IF NOT EXISTS idx_pr_participant
    ON permission_requests (participant_id, created_at DESC);

-- ── permission_audit_log ──────────────────────────────────────────────────────
-- Immutable append-only audit trail for every permission change.
-- Rows are never updated or deleted — only inserted.
-- Captures who changed what, when, previous and new state, and an optional reason.

CREATE TABLE IF NOT EXISTS permission_audit_log (
    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    session_id      UUID        NOT NULL,
    participant_id  UUID        NOT NULL,
    project_id      UUID        NOT NULL,

    -- changed_by: participant ID of the moderator/host who triggered the change.
    -- NULL when the change was triggered by the participant themselves.
    changed_by      UUID,

    -- action: what happened.
    --   Examples: grant_camera, revoke_camera, grant_microphone, revoke_microphone,
    --             grant_screen, revoke_screen, approve_stage, reject_stage,
    --             promote, demote, remove_stage, mute, unmute, kick, pin, unpin,
    --             spotlight, unspotlight, request_camera, request_microphone,
    --             request_screen, request_stage, cancel_request
    action          TEXT        NOT NULL,

    -- previous_state / new_state: JSON snapshot of relevant fields before and after.
    previous_state  JSONB,
    new_state       JSONB,

    -- reason: optional moderator or participant note.
    reason          TEXT,

    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Session-scoped audit lookup (most recent first).
CREATE INDEX IF NOT EXISTS idx_pal_session
    ON permission_audit_log (session_id, created_at DESC);

-- Participant history.
CREATE INDEX IF NOT EXISTS idx_pal_participant
    ON permission_audit_log (participant_id, created_at DESC);
