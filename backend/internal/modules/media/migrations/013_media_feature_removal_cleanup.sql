-- Media Core cleanup migration — removes database tables exclusively owned by
-- the six features removed from Media Core: Classroom, Polls, Whiteboard,
-- Reactions, Chat, Webhooks (see docs/media.md for the removal record).
--
-- This migration ONLY drops tables that were created exclusively for one of
-- the six removed features and have zero remaining application code
-- referencing them (verified via repo-wide grep before writing this file).
--
-- It intentionally does NOT touch:
--   - session_invitations, session_links (006) — unrelated, still-active features.
--   - attendance_records, speaker_queue_entries (010) — Attendance + Speaker
--     Queue are still-supported features that shared the same migration file
--     as Classroom; they are kept as-is.
--   - breakout_rooms, breakout_room_participants, waiting_room_queue (009) —
--     still-active features that shared a migration file with lobby chat.
--   - Boolean/legacy columns left on shared tables (media_settings.chat_default;
--     live_sessions.chat_enabled/reactions_enabled/polls_enabled/
--     whiteboard_enabled/stage_locked; live_participants hand-raise columns).
--     These are now permanently-inert, unwritten columns on shared tables —
--     left in place rather than risking a column-drop on shared infrastructure.
--
-- Drop order respects foreign keys (children before parents); CASCADE is
-- added defensively but every child table here is also being dropped in the
-- same migration.

-- ── Webhooks (006_media_collaboration.sql) ─────────────────────────────────────
DROP TABLE IF EXISTS session_webhook_deliveries CASCADE;
DROP TABLE IF EXISTS session_webhooks CASCADE;

-- ── Chat (009_media_enterprise_v6.sql, 010_media_enterprise_v7.sql) ────────────
DROP TABLE IF EXISTS lobby_chat_messages CASCADE;
DROP TABLE IF EXISTS session_chat_messages CASCADE;

-- ── Reactions + Polls + Whiteboard (010, 012) ──────────────────────────────────
DROP TABLE IF EXISTS classroom_reactions CASCADE;
DROP TABLE IF EXISTS session_poll_responses CASCADE;
DROP TABLE IF EXISTS session_polls CASCADE;
DROP TABLE IF EXISTS whiteboard_actions CASCADE;
DROP TABLE IF EXISTS whiteboard_sessions CASCADE;
