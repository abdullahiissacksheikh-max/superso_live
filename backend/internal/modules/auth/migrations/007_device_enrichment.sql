-- Migration 007: Device enrichment columns
-- Adds richer device metadata for production-quality device tracking
-- (OS version, browser version, platform, app version, IP geolocation, emulator flag).

ALTER TABLE auth_devices
    ADD COLUMN IF NOT EXISTS os_version      TEXT,
    ADD COLUMN IF NOT EXISTS browser_version TEXT,
    ADD COLUMN IF NOT EXISTS platform        TEXT,
    ADD COLUMN IF NOT EXISTS app_version     TEXT,
    ADD COLUMN IF NOT EXISTS sdk_version     TEXT,
    ADD COLUMN IF NOT EXISTS last_ip         TEXT,
    ADD COLUMN IF NOT EXISTS country         TEXT,
    ADD COLUMN IF NOT EXISTS city            TEXT,
    ADD COLUMN IF NOT EXISTS timezone_name   TEXT,
    ADD COLUMN IF NOT EXISTS is_emulator     BOOLEAN NOT NULL DEFAULT FALSE;
