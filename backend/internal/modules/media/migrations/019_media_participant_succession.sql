-- migration 019: opt-in host succession (F05).
ALTER TABLE live_participants ADD COLUMN IF NOT EXISTS succession_offered BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE live_sessions    ADD COLUMN IF NOT EXISTS opt_in_succession   BOOLEAN NOT NULL DEFAULT FALSE;
