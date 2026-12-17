-- migration 022: monthly budget limit for media minutes.
--
-- Adds max_minutes_per_month to media_settings (0 = unlimited).
-- Also adds dropped_packets to live_usage for daily accounting.

ALTER TABLE media_settings
    ADD COLUMN IF NOT EXISTS max_minutes_per_month BIGINT NOT NULL DEFAULT 0;

ALTER TABLE live_usage
    ADD COLUMN IF NOT EXISTS total_dropped_packets BIGINT NOT NULL DEFAULT 0;
