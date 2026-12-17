package managementauth

import "superso.io/core/internal/migrations"

// This discriminator is deliberately fail-closed: generic token, preflight and
// commit fences accept only external grants. A later owner-intent bridge must
// provide exact persisted intent/plan/operation binding before any internal
// issuer or execution path can be enabled. A UUID alone grants no authority.
var dashboardOriginMigration = migrations.Migration{Name: "managementauth_002_grant_origin", SQL: `
ALTER TABLE management_grants ADD COLUMN origin TEXT NOT NULL DEFAULT 'external';
ALTER TABLE management_grants ADD COLUMN dashboard_intent_id UUID;
ALTER TABLE management_grants ADD CONSTRAINT management_grants_origin_binding CHECK (
 (origin='external' AND dashboard_intent_id IS NULL) OR
 (origin='dashboard_intent' AND dashboard_intent_id IS NOT NULL
  AND authorization_id IS NULL AND principal_id IS NULL)
);
CREATE UNIQUE INDEX management_grants_dashboard_intent_unique
 ON management_grants(dashboard_intent_id) WHERE dashboard_intent_id IS NOT NULL;
CREATE FUNCTION management_grant_origin_immutable() RETURNS TRIGGER LANGUAGE plpgsql AS $$
BEGIN
 IF NEW.origin IS DISTINCT FROM OLD.origin OR NEW.dashboard_intent_id IS DISTINCT FROM OLD.dashboard_intent_id
 THEN RAISE EXCEPTION 'MANAGEMENT_GRANT_ORIGIN_IMMUTABLE'; END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER management_grants_origin_immutable BEFORE UPDATE ON management_grants
 FOR EACH ROW EXECUTE FUNCTION management_grant_origin_immutable();
`}
