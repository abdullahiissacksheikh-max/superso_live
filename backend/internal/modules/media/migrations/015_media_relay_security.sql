-- ════════════════════════════════════════════════════════════════════════════
-- 015 — Media relay security (F02)
--
-- Adds turn_secret to media_settings for HMAC-SHA1 expiring TURN credentials
-- (draft-uberti-rtcweb-turn-rest). When turn_secret is set, each client join
-- generates short-lived credentials instead of returning the static username/
-- credential pair. The raw secret is never exposed in read responses.
--
-- Additive — no existing columns altered. Idempotent (IF NOT EXISTS guard).
-- ════════════════════════════════════════════════════════════════════════════

ALTER TABLE media_settings
    ADD COLUMN IF NOT EXISTS turn_secret TEXT;
