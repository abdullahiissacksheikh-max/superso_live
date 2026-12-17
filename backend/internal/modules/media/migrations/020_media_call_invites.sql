-- F06: calling lifecycle — per-session invitation tracking
-- Each row represents one recipient's invitation to one call session.
-- A single end-user may have multiple rows across devices (not modelled here;
-- device-level dismissal is a client concern). Explicit decline is recipient-wide.

-- Allow the new "call" session mode.
-- Only update the constraint when it already exists (migration 014 was applied first).
-- The upgrade-path test for migration 014 applies later migrations before 014,
-- so this block must be a no-op when 014 has not yet run.
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM pg_constraint WHERE conname = 'live_sessions_mode_check'
    ) THEN
        ALTER TABLE live_sessions DROP CONSTRAINT live_sessions_mode_check;
        ALTER TABLE live_sessions ADD CONSTRAINT live_sessions_mode_check
            CHECK (session_mode IN ('conference','classroom','webinar','voice','call'));
    END IF;
END;
$$;

CREATE TABLE IF NOT EXISTS live_call_invites (
  id              UUID        NOT NULL DEFAULT gen_random_uuid() PRIMARY KEY,
  session_id      UUID        NOT NULL REFERENCES live_sessions(id) ON DELETE CASCADE,
  project_id      UUID        NOT NULL,
  invitee_id      VARCHAR(255) NOT NULL,  -- end-user id (string; matches live_participants.user_id)
  status          VARCHAR(32) NOT NULL DEFAULT 'pending',
  ring_deadline   TIMESTAMPTZ NOT NULL,
  decided_at      TIMESTAMPTZ,
  created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS live_call_invites_session ON live_call_invites(session_id);
CREATE INDEX IF NOT EXISTS live_call_invites_invitee ON live_call_invites(invitee_id, status);
CREATE INDEX IF NOT EXISTS live_call_invites_deadline ON live_call_invites(ring_deadline) WHERE status = 'pending';
