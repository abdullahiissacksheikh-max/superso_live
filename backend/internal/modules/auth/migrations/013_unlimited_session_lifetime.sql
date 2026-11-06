-- 013_unlimited_session_lifetime.sql
--
-- Refresh-token lifetime "unlimited" (auth_settings.refresh_token_days = 0).
--
-- A session with no time-based lifetime stores NULL in expires_at, the same
-- representation api_keys already uses for a key that never expires. NULL is
-- the only honest encoding: a sentinel far-future timestamp would be reported
-- to clients as a real expiry date.
--
-- Nothing changes for existing rows: every current session keeps its
-- timestamp, and projects keep their configured refresh_token_days.
-- Revocation, logout, account disable and refresh rotation are unaffected —
-- they do not depend on expires_at.
ALTER TABLE auth_sessions ALTER COLUMN expires_at DROP NOT NULL;

COMMENT ON COLUMN auth_sessions.expires_at IS
    'When this refresh-token session expires. NULL = no time-based expiry '
    '(auth_settings.refresh_token_days = 0); the session still ends on '
    'logout, revocation, account disable or refresh rotation.';
