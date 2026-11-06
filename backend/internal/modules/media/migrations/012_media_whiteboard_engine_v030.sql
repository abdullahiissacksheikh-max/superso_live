-- Media Engine v0.3.0 — Whiteboard Drawing Engine
--
-- Prior to this migration, whiteboard_sessions (migration 010) tracked ONLY
-- lifecycle metadata (who created it, whether participants may draw, when it
-- started/ended) — its own doc comment says so explicitly: "Drawing data
-- (strokes) is handled real-time via WebSocket; only metadata is stored."
-- In practice nothing ever persisted a stroke, shape, text object, or erase,
-- and no realtime event for any of them was ever broadcast (verified against
-- every emit call site in service/classroom_service.go) — the whiteboard
-- had lifecycle only, no drawing capability at all.
--
-- whiteboard_actions is a append-mostly operation log — the same pattern
-- session_events / permission_audit already use elsewhere in this schema —
-- so that:
--   * a participant joining late, or reconnecting, can replay every action
--     in order and reconstruct the exact current canvas (late-join sync /
--     reconnect sync);
--   * undo/redo are simple, auditable state flips (`reverted`) rather than
--     destructive deletes, so nothing is ever silently lost;
--   * every action is attributable to a participant and a moment in time.
CREATE TABLE IF NOT EXISTS whiteboard_actions (
    id             UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    whiteboard_id  UUID        NOT NULL REFERENCES whiteboard_sessions(id) ON DELETE CASCADE,
    session_id     UUID        NOT NULL REFERENCES live_sessions(id) ON DELETE CASCADE,
    project_id     UUID        NOT NULL,
    participant_id UUID        NOT NULL REFERENCES live_participants(id) ON DELETE CASCADE,

    -- seq is the authoritative replay order for late-join/reconnect sync —
    -- a monotonically increasing sequence PER WHITEBOARD, assigned by the
    -- database (BIGSERIAL), never by the client, so concurrent writers from
    -- multiple participants can never collide or be reordered on replay.
    seq            BIGSERIAL   NOT NULL,

    -- action_type: draw | shape | text | erase | clear | undo | redo.
    --   draw  — a freehand stroke (payload.points is an array of {x,y}).
    --   shape — a rectangle/ellipse/line/arrow (payload.shape_type + geometry).
    --   text  — a text box (payload.text + position + font/size).
    --   erase — removes one prior object by object_id (payload empty).
    --   clear — removes every object on the board (host/teacher only).
    --   undo  — marks the target object_id's action reverted = true.
    --   redo  — marks the target object_id's action reverted = false.
    action_type    TEXT        NOT NULL,

    -- object_id: client-generated stable identifier for a drawable object
    -- (stroke/shape/text). draw/shape/text actions introduce a new
    -- object_id; erase/undo/redo reference an existing one. Nullable only
    -- for `clear`, which targets every object at once.
    object_id      TEXT,

    -- color / stroke_width: pulled out of payload into their own columns
    -- (rather than requiring every reader to parse JSON) because every
    -- draw/shape/text action carries them and the dashboard's whiteboard
    -- viewer filters/groups by these frequently.
    color          TEXT,
    stroke_width   NUMERIC(6,2),

    -- payload: the full action-specific data the SDK sent — points array,
    -- shape geometry, text content/font, or (for erase/undo/redo) nothing
    -- beyond what object_id already identifies.
    payload        JSONB       NOT NULL DEFAULT '{}'::jsonb,

    -- reverted: true once undone; flipped back to false by a matching redo.
    -- A `clear` sets reverted = true on every prior row for the whiteboard
    -- (see service logic) rather than deleting them, so the history before
    -- a clear remains fully auditable.
    reverted       BOOLEAN     NOT NULL DEFAULT FALSE,

    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_whiteboard_actions_replay
    ON whiteboard_actions (whiteboard_id, seq);
CREATE INDEX IF NOT EXISTS idx_whiteboard_actions_participant
    ON whiteboard_actions (whiteboard_id, participant_id, seq DESC);
CREATE INDEX IF NOT EXISTS idx_whiteboard_actions_object
    ON whiteboard_actions (whiteboard_id, object_id);
CREATE INDEX IF NOT EXISTS idx_whiteboard_actions_session
    ON whiteboard_actions (session_id);
