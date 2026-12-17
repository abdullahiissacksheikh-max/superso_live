package management

import "superso.io/core/internal/migrations"

var Migrations = []migrations.Migration{{Name: "management_001_coordinator", SQL: `
CREATE TABLE management_project_heads (
 project_id UUID PRIMARY KEY REFERENCES projects(id) ON DELETE CASCADE,
 revision BIGINT NOT NULL DEFAULT 0 CHECK(revision>=0), active_operation UUID,
 updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TABLE management_plans (
 id UUID PRIMARY KEY, project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
 grant_id UUID NOT NULL, actor_id UUID NOT NULL, principal_id UUID,
 base_revision BIGINT NOT NULL, digest TEXT NOT NULL,
 document JSONB NOT NULL, actor JSONB NOT NULL, expires_at TIMESTAMPTZ NOT NULL,
 created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX management_plans_project ON management_plans(project_id,created_at DESC);
CREATE TABLE management_approvals (
 id UUID PRIMARY KEY, project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
 plan_id UUID NOT NULL UNIQUE REFERENCES management_plans(id), grant_id UUID NOT NULL,
 approver_id UUID NOT NULL, receipt_id UUID NOT NULL UNIQUE,
 digest TEXT NOT NULL, scopes JSONB NOT NULL, expires_at TIMESTAMPTZ NOT NULL,
 consumed_by UUID, created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TABLE management_operations (
 id UUID PRIMARY KEY, project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
 plan_id UUID NOT NULL REFERENCES management_plans(id), approval_id UUID NOT NULL REFERENCES management_approvals(id),
 grant_id UUID NOT NULL, actor_id UUID NOT NULL, principal_id UUID,
 idempotency_key UUID NOT NULL, request_digest TEXT NOT NULL,
 state TEXT NOT NULL CHECK(state IN ('queued','running','succeeded','failed','cancel_requested','cancelled','recovery_required')),
 document JSONB NOT NULL, actor JSONB NOT NULL, lease_until TIMESTAMPTZ, lease_id UUID,
 created_at TIMESTAMPTZ NOT NULL DEFAULT now(), completed_at TIMESTAMPTZ,
 UNIQUE(project_id,actor_id,idempotency_key)
);
CREATE INDEX management_operations_queue ON management_operations(state,created_at);
CREATE TABLE management_audit (
 sequence BIGSERIAL PRIMARY KEY, id UUID NOT NULL UNIQUE,
 project_id UUID NOT NULL,
 actor_id UUID NOT NULL, grant_id UUID, approver_id UUID,
 event TEXT NOT NULL, plan_id UUID, operation_id UUID,
 before_revision BIGINT, after_revision BIGINT, digest TEXT,
 request_id TEXT NOT NULL DEFAULT '', result TEXT NOT NULL,
 created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX management_audit_project ON management_audit(project_id,sequence DESC);
CREATE FUNCTION management_audit_append_only() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN RAISE EXCEPTION 'management audit is append only'; END; $$;
CREATE TRIGGER management_audit_no_update BEFORE UPDATE OR DELETE ON management_audit
FOR EACH ROW EXECUTE FUNCTION management_audit_append_only();
CREATE TABLE management_snapshots (
 project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
 revision BIGINT NOT NULL, configuration JSONB NOT NULL, digest TEXT NOT NULL,
 operation_id UUID, created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 PRIMARY KEY(project_id,revision)
);

-- Deferred until COMMIT: slow snapshot/audit work cannot outlive authorization.
CREATE FUNCTION management_commit_expiry_fence() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE deadline TIMESTAMPTZ;
BEGIN
 IF NEW.state <> 'succeeded' THEN RETURN NEW; END IF;
 SELECT LEAST(p.expires_at,a.expires_at,(o.actor->>'expires_at')::timestamptz)
 INTO deadline FROM management_operations o
 JOIN management_plans p ON p.id=o.plan_id AND p.project_id=o.project_id
 JOIN management_approvals a ON a.id=o.approval_id AND a.project_id=o.project_id
 WHERE o.id=NEW.id AND o.project_id=NEW.project_id;
 IF deadline IS NULL OR clock_timestamp() >= deadline THEN
  RAISE EXCEPTION 'MANAGEMENT_COMMIT_EXPIRED';
 END IF;
 RETURN NEW;
END $$;
CREATE CONSTRAINT TRIGGER management_operation_commit_fence
AFTER INSERT OR UPDATE ON management_operations DEFERRABLE INITIALLY DEFERRED
FOR EACH ROW EXECUTE FUNCTION management_commit_expiry_fence();
`}, {Name: "management_002_physical_commit_fence", SQL: `
-- The activation commit is authoritative even though slow retirement follows.
-- Terminal failure/recovery bookkeeping remains possible after expiry.
CREATE OR REPLACE FUNCTION management_commit_expiry_fence() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE deadline TIMESTAMPTZ;
BEGIN
 IF NEW.state NOT IN ('running','succeeded') THEN RETURN NEW; END IF;
 IF NEW.state <> 'succeeded' AND COALESCE(NEW.document->>'phase','') NOT IN ('staged','activated') THEN RETURN NEW; END IF;
 SELECT LEAST(p.expires_at,a.expires_at,(o.actor->>'expires_at')::timestamptz)
 INTO deadline FROM management_operations o
 JOIN management_plans p ON p.id=o.plan_id AND p.project_id=o.project_id
 JOIN management_approvals a ON a.id=o.approval_id AND a.project_id=o.project_id
 WHERE o.id=NEW.id AND o.project_id=NEW.project_id;
 IF deadline IS NULL OR clock_timestamp() >= deadline THEN
  RAISE EXCEPTION 'MANAGEMENT_COMMIT_EXPIRED';
 END IF;
 RETURN NEW;
END $$;
`}}
