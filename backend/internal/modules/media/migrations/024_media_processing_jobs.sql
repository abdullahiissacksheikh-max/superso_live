-- F09 Recording and processing: consent tracking and job state machine.
-- Workers claim jobs, produce output artifacts, and release on completion.
-- No actual recording worker infrastructure is needed to run this schema.

-- Recording consent per session participant.
CREATE TABLE IF NOT EXISTS live_recording_consents (
    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    session_id      UUID        NOT NULL REFERENCES live_sessions(id) ON DELETE CASCADE,
    project_id      UUID        NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    participant_id  UUID        REFERENCES live_participants(id) ON DELETE SET NULL,
    -- NULL participant_id = project-level default (pre-join consent)
    user_id         UUID,
    consent_state   TEXT        NOT NULL DEFAULT 'pending'
                    CHECK (consent_state IN ('pending', 'granted', 'denied', 'withdrawn')),
    -- scope controls what content is captured (JSON array: ["audio","video","screen"])
    scope           JSONB       NOT NULL DEFAULT '[]',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (session_id, participant_id)
);

CREATE INDEX IF NOT EXISTS live_recording_consents_session ON live_recording_consents (session_id);
CREATE INDEX IF NOT EXISTS live_recording_consents_state ON live_recording_consents (session_id, consent_state);

-- Processing jobs: recording, compositing, transcoding, thumbnails.
CREATE TABLE IF NOT EXISTS live_processing_jobs (
    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    session_id      UUID        NOT NULL REFERENCES live_sessions(id) ON DELETE CASCADE,
    project_id      UUID        NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    job_type        TEXT        NOT NULL
                    CHECK (job_type IN (
                        'record_composite', 'record_individual',
                        'transcode', 'thumbnail', 'caption', 'package_hls'
                    )),
    state           TEXT        NOT NULL DEFAULT 'pending'
                    CHECK (state IN (
                        'pending', 'claimed', 'running',
                        'done', 'failed', 'cancelled'
                    )),
    -- source reference (track, session, or prior job artifact)
    source_ref      JSONB       NOT NULL DEFAULT '{}',
    -- output destination and format
    output_profile  JSONB       NOT NULL DEFAULT '{}',
    -- worker that claimed this job
    worker_id       TEXT,
    claimed_at      TIMESTAMPTZ,
    -- progress and result
    progress_pct    SMALLINT    CHECK (progress_pct BETWEEN 0 AND 100),
    result_ref      JSONB,       -- artifact location after done
    error_message   TEXT,
    retry_count     SMALLINT    NOT NULL DEFAULT 0,
    max_retries     SMALLINT    NOT NULL DEFAULT 3,
    -- lifecycle
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    started_at      TIMESTAMPTZ,
    finished_at     TIMESTAMPTZ,
    -- soft-delete tombstone for idempotent deletion
    deleted_at      TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS live_processing_jobs_session ON live_processing_jobs (session_id);
CREATE INDEX IF NOT EXISTS live_processing_jobs_state ON live_processing_jobs (state, created_at)
    WHERE state IN ('pending', 'claimed', 'running');
CREATE INDEX IF NOT EXISTS live_processing_jobs_worker ON live_processing_jobs (worker_id)
    WHERE worker_id IS NOT NULL AND state = 'running';

-- Trigger: keep updated_at current.
CREATE OR REPLACE FUNCTION media_update_processing_job_ts()
RETURNS TRIGGER LANGUAGE plpgsql AS $$
BEGIN NEW.updated_at = NOW(); RETURN NEW; END;
$$;

DROP TRIGGER IF EXISTS processing_jobs_updated_at ON live_processing_jobs;
CREATE TRIGGER processing_jobs_updated_at
    BEFORE UPDATE ON live_processing_jobs
    FOR EACH ROW EXECUTE FUNCTION media_update_processing_job_ts();
