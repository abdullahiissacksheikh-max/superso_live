-- 012_access_token_expiry_mode.sql
-- Explicit access-token expiry mode for end-user tokens.
--
--   'finite'    — access tokens expire jwt_expiration_minutes after issuance.
--   'unlimited' — access tokens have no exp claim and are valid only while the
--                 issuing session is live (see extauth/service/jwt.go).
--
-- Every existing row becomes 'finite', so each project keeps its stored
-- jwt_expiration_minutes. jwt_expiration_minutes is NOT altered.
ALTER TABLE auth_settings
    ADD COLUMN IF NOT EXISTS access_token_expiry_mode TEXT NOT NULL DEFAULT 'finite'
        CONSTRAINT auth_settings_access_token_expiry_mode_check
        CHECK (access_token_expiry_mode IN ('finite', 'unlimited'));
