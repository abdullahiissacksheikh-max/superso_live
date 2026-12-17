-- F12-RTMP: external media source registrations.
CREATE TABLE IF NOT EXISTS live_rtmp_sources (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    session_id      UUID NOT NULL REFERENCES live_sessions(id) ON DELETE CASCADE,
    project_id      UUID NOT NULL,
    name            TEXT NOT NULL,
    stream_key_hash TEXT NOT NULL,              -- SHA-256 hex of the actual stream key
    stream_key_prefix TEXT NOT NULL,            -- first 8 chars of key for display
    state           TEXT NOT NULL DEFAULT 'idle', -- idle | connecting | live | ended | error
    ingest_url      TEXT,                       -- set by operator when RTMP server is provisioned
    metadata        JSONB NOT NULL DEFAULT '{}',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT live_rtmp_sources_name_session UNIQUE (session_id, name)
);
CREATE INDEX IF NOT EXISTS live_rtmp_sources_session ON live_rtmp_sources(session_id);
CREATE INDEX IF NOT EXISTS live_rtmp_sources_key_hash ON live_rtmp_sources(stream_key_hash);
