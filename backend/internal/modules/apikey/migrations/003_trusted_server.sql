-- ARCH-08 (C1): opt-in trusted server keys. Additive; existing keys stay
-- ordinary (legacy users:admin keys are NOT converted). The previous binary
-- ignores the column.
ALTER TABLE api_keys ADD COLUMN IF NOT EXISTS trusted_server BOOLEAN NOT NULL DEFAULT FALSE;
