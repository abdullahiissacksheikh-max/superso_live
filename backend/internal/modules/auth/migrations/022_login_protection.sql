-- Login throttling and session-bound reauthentication. Additive only.

-- Fixed-window failed-login counters shared by every API instance. Identities
-- and addresses are stored only as hashes. scope: pair (identity+IP), ip,
-- identity.
CREATE TABLE IF NOT EXISTS auth_login_throttle (
    project_id        UUID        NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    scope             TEXT        NOT NULL CHECK (scope IN ('pair', 'ip', 'identity')),
    key_hash          TEXT        NOT NULL,
    identity_hash     TEXT        NOT NULL DEFAULT '',
    attempts          INTEGER     NOT NULL,
    window_started_at TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (project_id, scope, key_hash)
);

CREATE INDEX IF NOT EXISTS idx_auth_login_throttle_window
    ON auth_login_throttle (project_id, window_started_at);

-- When the user last proved their identity on this session. Carried across
-- refresh rotation. NULL (existing sessions) never counts as recent.
ALTER TABLE auth_sessions ADD COLUMN IF NOT EXISTS authenticated_at TIMESTAMPTZ;
