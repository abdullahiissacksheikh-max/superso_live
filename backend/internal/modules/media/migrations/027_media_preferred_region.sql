-- F11: preferred region hint on sessions for admission routing.
ALTER TABLE live_sessions ADD COLUMN IF NOT EXISTS preferred_region TEXT;
CREATE INDEX IF NOT EXISTS live_sessions_preferred_region ON live_sessions(preferred_region) WHERE preferred_region IS NOT NULL;
