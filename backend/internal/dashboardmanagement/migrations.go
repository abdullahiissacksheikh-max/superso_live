package dashboardmanagement

import "superso.io/core/internal/migrations"

// Migrations follows the canonical managementauth + management catalogs in
// application startup. Shared-stage application requires separate qualification.
var Migrations = []migrations.Migration{{Name: "dashboardmanagement_001_owner_intents", SQL: `
ALTER TABLE management_grants ADD CONSTRAINT management_grants_dashboard_identity_key
 UNIQUE(id,dashboard_intent_id,project_id,actor_id,session_version);
ALTER TABLE management_plans ADD CONSTRAINT management_plans_dashboard_binding_key
 UNIQUE(id,project_id,actor_id,grant_id,base_revision);
ALTER TABLE management_operations ADD CONSTRAINT management_operations_dashboard_binding_key
 UNIQUE(id,plan_id,project_id,actor_id,grant_id,idempotency_key);
ALTER TABLE management_operations ADD CONSTRAINT management_operations_dashboard_owner_key
 UNIQUE(id,project_id,actor_id);

CREATE TABLE management_dashboard_intents (
 id UUID PRIMARY KEY,
 project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
 owner_id UUID NOT NULL REFERENCES admins(id) ON DELETE CASCADE,
 session_version BIGINT NOT NULL CHECK(session_version>=0),
 grant_id UUID NOT NULL UNIQUE,
 kind TEXT NOT NULL CHECK(kind IN ('index.create','index.rebuild','index.delete','index.ttl','index.recover')),
 request JSONB NOT NULL CHECK(jsonb_typeof(request)='object'),
 request_digest TEXT NOT NULL CHECK(request_digest ~ '^[0-9a-f]{64}$'),
 base_revision BIGINT NOT NULL CHECK(base_revision>=0),
 create_idempotency_key UUID NOT NULL,
 apply_idempotency_key UUID NOT NULL,
 state TEXT NOT NULL DEFAULT 'planning' CHECK(state IN ('planning','planned','queued','failed','revoked')),
 plan_id UUID UNIQUE,
 operation_id UUID UNIQUE,
 prior_recovery_operation_id UUID,
 expires_at TIMESTAMPTZ NOT NULL,
 created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
 updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
 revoked_at TIMESTAMPTZ,
 CONSTRAINT dashboard_intents_create_key UNIQUE(project_id,owner_id,create_idempotency_key),
 CONSTRAINT dashboard_intents_apply_key UNIQUE(project_id,owner_id,apply_idempotency_key),
 CONSTRAINT dashboard_intents_expiry CHECK(expires_at>created_at),
 CONSTRAINT dashboard_intents_recovery_kind CHECK((kind='index.recover')=(prior_recovery_operation_id IS NOT NULL)),
 CONSTRAINT dashboard_intents_recovery_distinct CHECK(operation_id IS NULL OR prior_recovery_operation_id IS NULL OR operation_id<>prior_recovery_operation_id),
 CONSTRAINT dashboard_intents_revoke_shape CHECK((state='revoked')=(revoked_at IS NOT NULL)),
 CONSTRAINT dashboard_intents_link_shape CHECK(
  (state='planning' AND plan_id IS NULL AND operation_id IS NULL) OR
  (state='planned' AND plan_id IS NOT NULL AND operation_id IS NULL) OR
  (state='queued' AND plan_id IS NOT NULL AND operation_id IS NOT NULL) OR
  (state IN ('failed','revoked') AND (operation_id IS NULL OR plan_id IS NOT NULL))
 ),
 CONSTRAINT dashboard_intents_grant_fk FOREIGN KEY(grant_id,id,project_id,owner_id,session_version)
  REFERENCES management_grants(id,dashboard_intent_id,project_id,actor_id,session_version)
  ON DELETE NO ACTION DEFERRABLE INITIALLY DEFERRED,
 CONSTRAINT dashboard_intents_plan_fk FOREIGN KEY(plan_id,project_id,owner_id,grant_id,base_revision)
  REFERENCES management_plans(id,project_id,actor_id,grant_id,base_revision)
  ON DELETE NO ACTION DEFERRABLE INITIALLY DEFERRED,
 CONSTRAINT dashboard_intents_operation_fk FOREIGN KEY(operation_id,plan_id,project_id,owner_id,grant_id,apply_idempotency_key)
  REFERENCES management_operations(id,plan_id,project_id,actor_id,grant_id,idempotency_key)
  ON DELETE NO ACTION DEFERRABLE INITIALLY DEFERRED,
 CONSTRAINT dashboard_intents_prior_operation_fk FOREIGN KEY(prior_recovery_operation_id,project_id,owner_id)
  REFERENCES management_operations(id,project_id,actor_id)
  ON DELETE NO ACTION DEFERRABLE INITIALLY DEFERRED
);
ALTER TABLE management_grants ADD CONSTRAINT management_grants_dashboard_intent_fk
 FOREIGN KEY(dashboard_intent_id) REFERENCES management_dashboard_intents(id)
 ON DELETE NO ACTION DEFERRABLE INITIALLY DEFERRED;

CREATE FUNCTION dashboard_intent_immutable() RETURNS TRIGGER LANGUAGE plpgsql AS $$
BEGIN
 IF TG_OP='INSERT' THEN
  IF NEW.state<>'planning' OR NEW.plan_id IS NOT NULL OR NEW.operation_id IS NOT NULL
  THEN RAISE EXCEPTION 'DASHBOARD_INTENT_INVALID_INITIAL_STATE'; END IF;
  RETURN NEW;
 END IF;
 IF ROW(NEW.id,NEW.project_id,NEW.owner_id,NEW.session_version,NEW.grant_id,NEW.kind,NEW.request,NEW.request_digest,NEW.base_revision,NEW.create_idempotency_key,NEW.apply_idempotency_key,NEW.prior_recovery_operation_id,NEW.expires_at,NEW.created_at)
  IS DISTINCT FROM ROW(OLD.id,OLD.project_id,OLD.owner_id,OLD.session_version,OLD.grant_id,OLD.kind,OLD.request,OLD.request_digest,OLD.base_revision,OLD.create_idempotency_key,OLD.apply_idempotency_key,OLD.prior_recovery_operation_id,OLD.expires_at,OLD.created_at)
 THEN RAISE EXCEPTION 'DASHBOARD_INTENT_IMMUTABLE'; END IF;
 IF NEW.state IS DISTINCT FROM OLD.state AND NOT (
  (OLD.state='planning' AND NEW.state IN ('planned','failed','revoked')) OR
  (OLD.state='planned' AND NEW.state IN ('queued','failed','revoked')) OR
  (OLD.state='queued' AND NEW.state IN ('failed','revoked')) OR
  (OLD.state='failed' AND NEW.state='revoked')
 ) THEN RAISE EXCEPTION 'DASHBOARD_INTENT_STATE_CONFLICT'; END IF;
 IF NEW.plan_id IS DISTINCT FROM OLD.plan_id AND NOT (
  OLD.plan_id IS NULL AND NEW.plan_id IS NOT NULL AND OLD.state='planning' AND NEW.state='planned'
 ) THEN RAISE EXCEPTION 'DASHBOARD_INTENT_PLAN_IMMUTABLE'; END IF;
 IF NEW.operation_id IS DISTINCT FROM OLD.operation_id AND NOT (
  OLD.operation_id IS NULL AND NEW.operation_id IS NOT NULL AND OLD.state='planned' AND NEW.state='queued'
 ) THEN RAISE EXCEPTION 'DASHBOARD_INTENT_OPERATION_IMMUTABLE'; END IF;
 NEW.updated_at=clock_timestamp();
 RETURN NEW;
END $$;
CREATE TRIGGER dashboard_intent_immutable BEFORE INSERT OR UPDATE ON management_dashboard_intents
 FOR EACH ROW EXECUTE FUNCTION dashboard_intent_immutable();

CREATE FUNCTION dashboard_internal_grant_immutable() RETURNS TRIGGER LANGUAGE plpgsql AS $$
BEGIN
 IF OLD.origin='dashboard_intent' THEN
  IF ROW(NEW.id,NEW.project_id,NEW.actor_id,NEW.session_version,NEW.principal_id,NEW.authorization_id,NEW.audience,NEW.token_hash,NEW.scopes,NEW.client_label,NEW.expires_at,NEW.created_at)
   IS DISTINCT FROM ROW(OLD.id,OLD.project_id,OLD.actor_id,OLD.session_version,OLD.principal_id,OLD.authorization_id,OLD.audience,OLD.token_hash,OLD.scopes,OLD.client_label,OLD.expires_at,OLD.created_at)
  THEN RAISE EXCEPTION 'DASHBOARD_INTENT_GRANT_IMMUTABLE'; END IF;
  IF OLD.revoked_at IS NOT NULL AND NEW.revoked_at IS NULL
  THEN RAISE EXCEPTION 'DASHBOARD_INTENT_GRANT_REVOKED'; END IF;
 END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER dashboard_internal_grant_immutable BEFORE UPDATE ON management_grants
 FOR EACH ROW EXECUTE FUNCTION dashboard_internal_grant_immutable();

-- UPDATE immutability must not be bypassed by replacement in one transaction.
-- A real parent cascade sees its already-deleted parent row as absent. Trigger
-- nesting alone is never authority to remove historical intent/grant metadata.
CREATE FUNCTION dashboard_intent_delete_guard() RETURNS TRIGGER LANGUAGE plpgsql AS $$
DECLARE live_parents BOOLEAN;
BEGIN
 EXECUTE pg_catalog.format('SELECT EXISTS(SELECT 1 FROM %I.projects WHERE id=$1) AND EXISTS(SELECT 1 FROM %I.admins WHERE id=$2)',TG_TABLE_SCHEMA,TG_TABLE_SCHEMA)
  INTO live_parents USING OLD.project_id,OLD.owner_id;
 IF live_parents THEN RAISE EXCEPTION 'DASHBOARD_INTENT_DELETE_DENIED'; END IF;
 RETURN OLD;
END $$;
CREATE TRIGGER dashboard_intent_delete_guard BEFORE DELETE ON management_dashboard_intents
 FOR EACH ROW EXECUTE FUNCTION dashboard_intent_delete_guard();
CREATE FUNCTION dashboard_internal_grant_delete_guard() RETURNS TRIGGER LANGUAGE plpgsql AS $$
DECLARE live_parents BOOLEAN;
BEGIN
 IF OLD.origin='dashboard_intent' THEN
  EXECUTE pg_catalog.format('SELECT EXISTS(SELECT 1 FROM %I.projects WHERE id=$1) AND EXISTS(SELECT 1 FROM %I.admins WHERE id=$2)',TG_TABLE_SCHEMA,TG_TABLE_SCHEMA)
   INTO live_parents USING OLD.project_id,OLD.actor_id;
  IF live_parents THEN RAISE EXCEPTION 'DASHBOARD_INTENT_GRANT_DELETE_DENIED'; END IF;
 END IF;
 RETURN OLD;
END $$;
CREATE TRIGGER dashboard_internal_grant_delete_guard BEFORE DELETE ON management_grants
 FOR EACH ROW EXECUTE FUNCTION dashboard_internal_grant_delete_guard();
`}}
