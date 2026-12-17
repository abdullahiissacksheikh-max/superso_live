-- migration 018: add policy-dropped packet counter to live_usage (F07).
ALTER TABLE live_usage ADD COLUMN IF NOT EXISTS total_dropped_packets BIGINT NOT NULL DEFAULT 0;
