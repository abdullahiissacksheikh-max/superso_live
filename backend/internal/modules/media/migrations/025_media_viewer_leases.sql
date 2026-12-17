-- F10 Passive delivery: viewer leases authorize access to packaged streams.
-- A lease is created when a viewer requests an HLS/DASH stream and expires
-- after a short window; it must be renewed to continue watching.

CREATE TABLE IF NOT EXISTS live_viewer_leases (
    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    session_id      UUID        NOT NULL REFERENCES live_sessions(id) ON DELETE CASCADE,
    project_id      UUID        NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    participant_id  UUID        REFERENCES live_participants(id) ON DELETE CASCADE,
    -- NULL participant_id = anonymous public viewer (public sessions only)
    delivery_type   TEXT        NOT NULL DEFAULT 'hls'
                    CHECK (delivery_type IN ('hls', 'dash', 'low_latency_hls')),
    state           TEXT        NOT NULL DEFAULT 'active'
                    CHECK (state IN ('active', 'expired', 'revoked')),
    -- The lease token is embedded in the CDN URL to authorize stream access.
    lease_token     TEXT        NOT NULL UNIQUE DEFAULT gen_random_uuid()::TEXT,
    expires_at      TIMESTAMPTZ NOT NULL DEFAULT NOW() + INTERVAL '30 seconds',
    -- Source job that produced the packaged stream.
    job_id          UUID        REFERENCES live_processing_jobs(id) ON DELETE SET NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    revoked_at      TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS live_viewer_leases_session ON live_viewer_leases (session_id) WHERE state = 'active';
CREATE INDEX IF NOT EXISTS live_viewer_leases_token ON live_viewer_leases (lease_token) WHERE state = 'active';
CREATE INDEX IF NOT EXISTS live_viewer_leases_expires ON live_viewer_leases (expires_at) WHERE state = 'active';
