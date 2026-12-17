-- Only live signaling may advance this timestamp. Historical rows have no
-- verified observation, so recovery does not infer usage from unrelated writes.
ALTER TABLE live_participants ADD COLUMN IF NOT EXISTS transport_seen_at timestamptz;
