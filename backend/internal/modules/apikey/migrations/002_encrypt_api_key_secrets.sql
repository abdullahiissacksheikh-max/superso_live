ALTER TABLE api_keys ADD COLUMN IF NOT EXISTS encrypted_secret BYTEA;
