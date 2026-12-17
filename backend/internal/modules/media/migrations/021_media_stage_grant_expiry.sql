-- F05: expiring stage grants
-- Adds an optional expiry timestamp to stage grants. When set, the stage
-- sweeper demotes the participant when stage_expires_at passes.
-- NULL means the grant does not expire automatically.

ALTER TABLE live_participants
    ADD COLUMN IF NOT EXISTS stage_expires_at TIMESTAMPTZ NULL;

-- Index used by the sweeper: find participants currently on stage whose grant
-- has expired. Filtered partial index keeps it small.
CREATE INDEX IF NOT EXISTS live_participants_stage_expires
    ON live_participants (stage_expires_at)
    WHERE stage_expires_at IS NOT NULL
      AND participant_state IN ('publisher', 'presenter', 'stage');
