CREATE TABLE IF NOT EXISTS media_worker_events (
    seq BIGSERIAL PRIMARY KEY,
    job_id UUID NOT NULL REFERENCES live_processing_jobs(id) ON DELETE CASCADE,
    state TEXT NOT NULL,
    retry_count INTEGER NOT NULL,
    UNIQUE (job_id, state, retry_count)
);
CREATE OR REPLACE FUNCTION media_enqueue_worker_event() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.state <> OLD.state AND COALESCE(NEW.worker_id, OLD.worker_id, '') LIKE 'binary:%' THEN
        INSERT INTO media_worker_events(job_id,state,retry_count)
        VALUES(NEW.id, NEW.state, NEW.retry_count)
        ON CONFLICT DO NOTHING;
    END IF;
    RETURN NEW;
END;
$$;
DROP TRIGGER IF EXISTS media_worker_event ON live_processing_jobs;
CREATE TRIGGER media_worker_event AFTER UPDATE OF state ON live_processing_jobs
FOR EACH ROW EXECUTE FUNCTION media_enqueue_worker_event();
