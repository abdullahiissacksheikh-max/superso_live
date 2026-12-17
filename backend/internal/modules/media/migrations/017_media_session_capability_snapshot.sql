-- migration 017: session capability snapshot (F04).
-- Stores an immutable JSON snapshot of the project's capability profile at
-- session-creation time. Sessions are isolated from post-creation settings
-- changes; the snapshot is recorded once and never updated.
ALTER TABLE live_sessions ADD COLUMN IF NOT EXISTS capability_snapshot JSONB;
