-- ── Media Engine V3 — Enriched Participant Metadata ───────────────────────────
--
-- Adds client environment fields (browser, OS, device), identity extras (email,
-- guest flag), and real-time stats columns to live_participants.
--
-- All new columns are nullable (or have safe defaults) so existing rows are
-- unaffected and the migration is re-runnable.

-- ── live_participants: new metadata columns ────────────────────────────────────

ALTER TABLE live_participants
    -- Client environment — parsed from User-Agent at join time
    ADD COLUMN IF NOT EXISTS browser          TEXT,
    ADD COLUMN IF NOT EXISTS browser_version  TEXT,
    ADD COLUMN IF NOT EXISTS os               TEXT,
    ADD COLUMN IF NOT EXISTS device_type      TEXT,

    -- Network type — supplied by client via query param (wifi/cellular/ethernet)
    ADD COLUMN IF NOT EXISTS network_type     TEXT,

    -- Identity extras — supplied by client via query params
    ADD COLUMN IF NOT EXISTS email            TEXT,
    ADD COLUMN IF NOT EXISTS is_guest         BOOLEAN NOT NULL DEFAULT TRUE,

    -- Real-time stats — NULL until populated via future signaling extension
    ADD COLUMN IF NOT EXISTS bitrate_kbps     INTEGER,
    ADD COLUMN IF NOT EXISTS packet_loss_pct  NUMERIC(5,2),
    ADD COLUMN IF NOT EXISTS rtt_ms           INTEGER,

    -- Heartbeat — set at join; updated at leave
    ADD COLUMN IF NOT EXISTS last_seen_at     TIMESTAMPTZ;

-- Back-fill: authenticated rows (user_id IS NOT NULL) are not guests.
UPDATE live_participants SET is_guest = FALSE WHERE user_id IS NOT NULL AND is_guest = TRUE;

-- ── New indexes ────────────────────────────────────────────────────────────────

-- Allows analytics queries like "how many Chrome users joined today?"
CREATE INDEX IF NOT EXISTS idx_live_participants_browser
    ON live_participants (project_id, browser)
    WHERE browser IS NOT NULL;

-- Allows ordering by activity recency within a session
CREATE INDEX IF NOT EXISTS idx_live_participants_last_seen
    ON live_participants (session_id, last_seen_at DESC)
    WHERE last_seen_at IS NOT NULL;
