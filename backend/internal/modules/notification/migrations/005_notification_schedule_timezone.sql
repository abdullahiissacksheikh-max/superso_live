-- ============================================================
-- Superso Core — Notification Schedule: add timezone column
-- Migration: notification_005_schedule_timezone
-- ============================================================

-- Add a timezone column to notification_schedules.
-- Stores the IANA timezone name (e.g. "Africa/Nairobi", "America/New_York").
-- Defaults to 'UTC' for all existing rows and for schedules where no timezone
-- is supplied. The schedule runner uses this value when computing the next
-- cron tick so that recurring schedules fire at the correct local time.
ALTER TABLE notification_schedules
    ADD COLUMN IF NOT EXISTS timezone VARCHAR(64) NOT NULL DEFAULT 'UTC';
