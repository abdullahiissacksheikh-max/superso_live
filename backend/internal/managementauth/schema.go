// Package managementauth implements explicit, project-scoped control-plane delegation.
// Runtime credentials and dashboard sessions are never resource credentials.
package managementauth

import "superso.io/core/internal/migrations"

var Migrations = []migrations.Migration{{Name: "managementauth_001_delegation", SQL: `
CREATE TABLE management_authorizations (
 id UUID PRIMARY KEY, project_id UUID NOT NULL, audience TEXT NOT NULL,
 device_hash TEXT UNIQUE NOT NULL, user_hash TEXT NOT NULL, challenge TEXT NOT NULL,
 client_label TEXT NOT NULL, scopes JSONB NOT NULL, state TEXT NOT NULL CHECK(state IN ('pending','approved','denied','redeemed')),
 actor_id UUID, session_version BIGINT, ttl_seconds INT NOT NULL DEFAULT 900,
 ip_hash TEXT NOT NULL, last_polled_at TIMESTAMPTZ, expires_at TIMESTAMPTZ NOT NULL,
 created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX management_authorizations_pending ON management_authorizations(ip_hash,expires_at) WHERE state='pending';
CREATE TABLE management_principals (
 id UUID PRIMARY KEY, project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE, actor_id UUID NOT NULL REFERENCES admins(id) ON DELETE CASCADE,
 session_version BIGINT NOT NULL, audience TEXT NOT NULL, name TEXT NOT NULL,
 secret_hash TEXT UNIQUE NOT NULL, scopes JSONB NOT NULL, allowed_ips JSONB NOT NULL DEFAULT '[]',
 expires_at TIMESTAMPTZ NOT NULL, revoked_at TIMESTAMPTZ, created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE TABLE management_grants (
 id UUID PRIMARY KEY, project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE, actor_id UUID NOT NULL REFERENCES admins(id) ON DELETE CASCADE,
 session_version BIGINT NOT NULL, principal_id UUID REFERENCES management_principals(id),
 authorization_id UUID REFERENCES management_authorizations(id), audience TEXT NOT NULL,
 token_hash TEXT UNIQUE NOT NULL, scopes JSONB NOT NULL, client_label TEXT NOT NULL,
 expires_at TIMESTAMPTZ NOT NULL, revoked_at TIMESTAMPTZ, created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX management_grants_project ON management_grants(project_id,id);
CREATE TABLE management_identity_audit (
 id UUID PRIMARY KEY, project_id UUID, actor_id UUID, subject_id UUID NOT NULL,
 action TEXT NOT NULL, request_id TEXT NOT NULL, created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
-- Identity audit is append-only through this application. Configuration audit is separate.
CREATE TABLE management_identity_limits (
 bucket TEXT PRIMARY KEY, window_start TIMESTAMPTZ NOT NULL, count INT NOT NULL
);
`}, dashboardOriginMigration}
