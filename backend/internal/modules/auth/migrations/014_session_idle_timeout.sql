-- Existing sessions keep their original lifetime. Snapshot the timeout only
-- when a new session is issued; zero disables inactivity expiry.
ALTER TABLE auth_sessions ADD COLUMN IF NOT EXISTS idle_timeout_minutes INTEGER NOT NULL DEFAULT 0
    CHECK (idle_timeout_minutes >= 0 AND idle_timeout_minutes <= 100000);
COMMENT ON COLUMN auth_sessions.idle_timeout_minutes IS
    'Inactivity timeout captured at issuance; 0 means unlimited. Existing sessions keep 0.';
