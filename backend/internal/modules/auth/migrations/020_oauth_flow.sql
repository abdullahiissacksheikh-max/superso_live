-- Browser OAuth handoff (ADR-0003). All bearer values are stored as hashes. A
-- flow is scoped to one project, one provider and one allow-listed return URL.
CREATE TABLE IF NOT EXISTS auth_oauth_flows (
    state_hash TEXT PRIMARY KEY,
    project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    provider TEXT NOT NULL CHECK (provider IN ('google', 'facebook')),
    redirect_uri TEXT NOT NULL,
    code_challenge TEXT NOT NULL,
    provider_verifier TEXT NOT NULL,
    code_hash TEXT UNIQUE,
    user_id UUID REFERENCES auth_users(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMPTZ NOT NULL,
    consumed_at TIMESTAMPTZ,
    CHECK (expires_at > created_at)
);
CREATE INDEX IF NOT EXISTS auth_oauth_flows_expiry ON auth_oauth_flows (project_id, expires_at);
DO $$ BEGIN
    IF EXISTS (SELECT 1 FROM auth_users WHERE provider_uid IS NOT NULL AND deleted_at IS NULL
               GROUP BY project_id, provider, provider_uid HAVING count(*) > 1) THEN
        RAISE EXCEPTION 'duplicate active OAuth identities; resolve before auth_020';
    END IF;
END $$;
CREATE UNIQUE INDEX IF NOT EXISTS auth_users_project_provider_uid_unique_active
    ON auth_users (project_id, provider, provider_uid)
    WHERE provider_uid IS NOT NULL AND deleted_at IS NULL;
