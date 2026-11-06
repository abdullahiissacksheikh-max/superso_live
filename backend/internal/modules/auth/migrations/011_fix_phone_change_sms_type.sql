-- ── 011_fix_phone_change_sms_type.sql ────────────────────────────────────────
-- `phone_change_sms` was added as a supported TemplateType in the Go model
-- (model.TemplatePhoneChangeSMS) and allow-listed in the validator
-- (auth_validator.go), but was never added to the `auth_templates_type_check`
-- CHECK constraint recreated by migration 004. Saving/updating the
-- "Phone Change SMS" template therefore always violated that CHECK
-- constraint at the database layer, surfacing to the client as a 500
-- Internal Server Error on `PUT /auth/templates/phone_change_sms`.
--
-- This migration is purely additive: it only adds 'phone_change_sms' to the
-- allowed values. It does not remove the pre-existing, no-longer-modeled
-- 'security_alert_sms' / 'payment_success_sms' / 'general_notification_sms'
-- values from migration 004, to avoid touching any historical rows that may
-- already use them.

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
        -- SMS templates (added in 003_messaging / 004_fix_template_types)
        'forgot_password_sms',
        'welcome_sms',
        'security_alert_sms',
        'login_alert_sms',
        'payment_success_sms',
        'general_notification_sms',
        -- SMS templates (currently modeled, missing since 004)
        'phone_change_sms'
    ));
