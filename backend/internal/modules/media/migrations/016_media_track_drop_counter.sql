-- migration 016: add policy-dropped packet counter to live_tracks (F03/F07).
-- Idempotent: IF NOT EXISTS guards.
ALTER TABLE live_tracks ADD COLUMN IF NOT EXISTS packets_dropped BIGINT NOT NULL DEFAULT 0;
