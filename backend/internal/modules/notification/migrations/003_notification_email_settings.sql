-- ============================================================
-- Superso Core — Notification Engine: Email Delivery Settings
-- Migration: notification_003_email_settings
-- ============================================================
-- Adds email sender configuration fields to notification_settings.
-- Administrators set these from the Notification → Settings UI.
-- The email provider (Resend API key) continues to live in auth_integrations.
-- These fields only control the FROM address, Reply-To, and subject prefix.

ALTER TABLE notification_settings
  ADD COLUMN IF NOT EXISTS reply_to       TEXT NOT NULL DEFAULT '',
  ADD COLUMN IF NOT EXISTS subject_prefix TEXT NOT NULL DEFAULT '';
