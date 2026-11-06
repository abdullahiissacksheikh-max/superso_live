-- ============================================================================
-- Media Engine v0.2.9 — Session Lifecycle
--
-- Adds the durable state a production classroom lifecycle needs:
--   * why a session ended (ended_reason)
--   * when it was archived (archived_at)
--   * host-absence tracking so a host may leave and return without the class
--     ending, with an automatic timeout if they never come back
--   * last_activity_at, the heartbeat auto-cleanup and reporting rely on
--
-- All columns are nullable or carry defaults, so existing rows remain valid
-- and every current query keeps working unchanged. Purely additive.
-- ============================================================================

-- ── Why the session ended ────────────────────────────────────────────────────
-- NULL while the session is still running. Set exactly once, at the moment the
-- session reaches a terminal state. Values (see model.EndedReason):
--   host_ended | room_empty | host_leave_timeout | admin_force_end
--   | system_shutdown | cancelled
ALTER TABLE live_sessions
    ADD COLUMN IF NOT EXISTS ended_reason TEXT;

-- ── Archival ─────────────────────────────────────────────────────────────────
-- Set when an ended session is archived. `archived` is a presentation state on
-- top of `ended`: the row is retained for reporting but excluded from active
-- listings. Distinct from the destructive purge (DELETE) added in v0.2.8.
ALTER TABLE live_sessions
    ADD COLUMN IF NOT EXISTS archived_at TIMESTAMPTZ;

-- ── Host-absence tracking ────────────────────────────────────────────────────
-- host_left_at is set when the last host/teacher disconnects from a live
-- session, and cleared the moment a host reconnects. It is stored in the
-- DATABASE rather than an in-memory timer specifically so the deadline
-- survives a backend restart — a crash must never strand a classroom in a
-- live-but-hostless state forever.
ALTER TABLE live_sessions
    ADD COLUMN IF NOT EXISTS host_left_at TIMESTAMPTZ;

-- Grace period, in seconds, before a hostless live session is ended
-- automatically. Configurable per session; 600s (10 minutes) by default.
-- 0 disables the timeout entirely for that session.
ALTER TABLE live_sessions
    ADD COLUMN IF NOT EXISTS host_leave_timeout_sec INT NOT NULL DEFAULT 600;

-- ── Activity heartbeat ───────────────────────────────────────────────────────
-- Refreshed on join, leave, and start. Backfilled to the row's existing
-- updated_at so pre-existing sessions do not appear stale on first sweep.
ALTER TABLE live_sessions
    ADD COLUMN IF NOT EXISTS last_activity_at TIMESTAMPTZ;

UPDATE live_sessions
   SET last_activity_at = COALESCE(started_at, updated_at, created_at)
 WHERE last_activity_at IS NULL;

-- ── Indexes for the lifecycle sweeper ────────────────────────────────────────
-- The background sweeper runs a narrow query every tick; these partial indexes
-- keep it O(hostless sessions) rather than O(all sessions).
CREATE INDEX IF NOT EXISTS idx_live_sessions_host_left
    ON live_sessions (host_left_at)
    WHERE status = 'live' AND host_left_at IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_live_sessions_active
    ON live_sessions (project_id, status)
    WHERE status IN ('live', 'waiting');
