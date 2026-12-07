-- Canonicalize only internationally qualified numbers with harmless visual
-- formatting. Legacy national numbers remain exact identities because the
-- project has no reliable country calling-code policy to interpret them.
-- This migration changes no stored phone value. A collision fails the
-- transaction for manual review; run PREFLIGHT_phone_identity.sql first.
CREATE OR REPLACE FUNCTION auth_phone_identity_key(raw TEXT) RETURNS TEXT
LANGUAGE SQL IMMUTABLE STRICT AS $$
  SELECT CASE
    WHEN left(raw, 1) = '+' AND regexp_replace(raw, '[- .()]', '', 'g') ~ '^\+[1-9][0-9]{1,14}$'
      THEN regexp_replace(raw, '[- .()]', '', 'g')
    ELSE raw
  END
$$;

CREATE UNIQUE INDEX IF NOT EXISTS auth_users_project_phone_identity_unique_active
  ON auth_users (project_id, auth_phone_identity_key(phone))
  WHERE phone IS NOT NULL AND deleted_at IS NULL;
