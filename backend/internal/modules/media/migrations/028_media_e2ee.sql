-- F12-E2EE: participant key announcement table (server is zero-knowledge relay).
-- Public keys are announced per participant per session epoch.
CREATE TABLE IF NOT EXISTS media_e2ee_keys (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    session_id     UUID NOT NULL REFERENCES live_sessions(id) ON DELETE CASCADE,
    participant_id UUID NOT NULL REFERENCES live_participants(id) ON DELETE CASCADE,
    epoch          INTEGER NOT NULL DEFAULT 0,
    public_key     TEXT NOT NULL,
    algorithm      TEXT NOT NULL DEFAULT 'x25519',
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT media_e2ee_keys_participant_epoch UNIQUE (participant_id, epoch)
);
CREATE INDEX IF NOT EXISTS media_e2ee_keys_session ON media_e2ee_keys(session_id);

-- Enable per-project E2EE key announcement (server relays public keys only).
ALTER TABLE media_settings ADD COLUMN IF NOT EXISTS e2ee_enabled BOOLEAN NOT NULL DEFAULT FALSE;
