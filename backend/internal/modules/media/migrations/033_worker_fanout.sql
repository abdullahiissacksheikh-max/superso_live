ALTER TABLE media_worker_events
 ADD COLUMN IF NOT EXISTS created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 ADD COLUMN IF NOT EXISTS acks uuid[] NOT NULL DEFAULT '{}';
CREATE INDEX IF NOT EXISTS media_worker_event_age ON media_worker_events(created_at);
