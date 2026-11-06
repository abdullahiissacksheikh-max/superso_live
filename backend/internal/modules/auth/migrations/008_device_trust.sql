-- Migration 008: device trust, fingerprint, new-device detection, extended geo
-- All columns use IF NOT EXISTS so re-running is safe.

ALTER TABLE auth_devices
    ADD COLUMN IF NOT EXISTS fingerprint    TEXT,
    ADD COLUMN IF NOT EXISTS trusted_at     TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS login_count    INTEGER NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS is_new_device  BOOLEAN NOT NULL DEFAULT TRUE,
    ADD COLUMN IF NOT EXISTS region         TEXT,
    ADD COLUMN IF NOT EXISTS asn            TEXT,
    ADD COLUMN IF NOT EXISTS isp            TEXT;

-- Partial unique index on fingerprint so two devices with the same fingerprint
-- (same browser+OS+platform) are treated as the same device.
-- NULL fingerprints are excluded because NULL != NULL in SQL unique indexes.
CREATE UNIQUE INDEX IF NOT EXISTS idx_auth_devices_fingerprint
    ON auth_devices (user_id, project_id, fingerprint)
    WHERE fingerprint IS NOT NULL;
