-- ── 004_fix_template_types.sql ───────────────────────────────────────────────
-- Migration 001 created auth_templates_type_check with only the original 7 types.
-- Migration 003 added new SMS template types to the model and validator but did
-- not update the DB constraint, which would cause a CHECK violation when saving
-- any of the new types. This migration drops and recreates the constraint to
-- include all currently supported template types.

ALTER TABLE auth_templates
    DROP CONSTRAINT IF EXISTS auth_templates_type_check;

ALTER TABLE auth_templates
    ADD CONSTRAINT auth_templates_type_check CHECK (type IN (
        -- Email templates
        'email_verification',
        'password_reset',
        'email_change',
        'welcome',
        'login_alert',
        'otp_email',
        -- SMS templates (original)
        'otp_sms',
        -- SMS templates (added in 003_messaging)
        'forgot_password_sms',
        'welcome_sms',
        'security_alert_sms',
        'login_alert_sms',
        'payment_success_sms',
        'general_notification_sms'
    ));
