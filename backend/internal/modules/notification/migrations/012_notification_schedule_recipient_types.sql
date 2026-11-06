-- Migration 012: Expand notification_schedules.recipient_type CHECK constraint
-- to include the new broadcast modes 'device_users' and 'auth_users'.
-- The original constraint only allowed 'user', 'segment', 'broadcast'.

ALTER TABLE notification_schedules
    DROP CONSTRAINT IF EXISTS notification_schedules_recipient_type_check;

ALTER TABLE notification_schedules
    ADD CONSTRAINT notification_schedules_recipient_type_check
        CHECK (recipient_type IN ('user', 'segment', 'broadcast', 'device_users', 'auth_users'));
