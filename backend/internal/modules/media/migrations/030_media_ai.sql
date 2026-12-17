-- F12-AI: AI pipeline job requests.
CREATE TABLE IF NOT EXISTS live_ai_jobs (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    session_id      UUID NOT NULL REFERENCES live_sessions(id) ON DELETE CASCADE,
    project_id      UUID NOT NULL,
    purpose         TEXT NOT NULL,  -- transcription | moderation | sentiment | summary
    provider        TEXT NOT NULL DEFAULT 'internal', -- internal | openai | custom
    state           TEXT NOT NULL DEFAULT 'pending',  -- pending | running | completed | failed | cancelled
    result_ref      JSONB,          -- set when completed
    error_message   TEXT,
    started_at      TIMESTAMPTZ,
    finished_at     TIMESTAMPTZ,
    metadata        JSONB NOT NULL DEFAULT '{}',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS live_ai_jobs_session ON live_ai_jobs(session_id);
CREATE INDEX IF NOT EXISTS live_ai_jobs_state ON live_ai_jobs(state) WHERE state IN ('pending','running');
