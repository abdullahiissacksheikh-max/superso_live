-- Unregistered disposable rehearsal only. No changes to 011 or 012.
DO $$ BEGIN
 IF to_regprocedure('public.functions_impl012_http_guard()') IS NULL OR
    to_regclass('public.db_documents') IS NULL THEN
  RAISE EXCEPTION 'database and HTTP graph prerequisites required';
 END IF;
END $$;

-- New outbox rows only. A matching native creation in this transaction is
-- necessary but does not grant origin authority. Independent approval is required.
ALTER TABLE functions_outbox ADD COLUMN document_creation_verified boolean;
CREATE FUNCTION functions_impl013_source() RETURNS trigger LANGUAGE plpgsql
SET search_path=pg_catalog,public AS $$
BEGIN
 IF TG_OP='INSERT' THEN
  NEW.document_creation_verified:=NULL;
  IF NEW.environment='development' AND NEW.event_type='database.document.created'
   AND NEW.schema_version=1 AND NEW.depth=0 AND NEW.origin_execution_id IS NULL AND NEW.payload_object_id IS NULL
   AND NEW.published_at IS NULL AND NEW.resource_id IS NOT NULL AND NEW.occurred_at BETWEEN transaction_timestamp() AND clock_timestamp()
   AND EXISTS(SELECT FROM public.db_documents x WHERE x.id=NEW.resource_id AND x.project_id=NEW.project_id
    AND x.xmin=pg_current_xact_id()::text::xid AND x.created_at BETWEEN transaction_timestamp() AND NEW.occurred_at
    AND x.version=1 AND NOT x.is_deleted) THEN NEW.document_creation_verified:=true;
  END IF;
  RETURN NEW;
 END IF;
 IF TG_OP='DELETE' THEN
  IF OLD.document_creation_verified AND (OLD.published_at IS NULL OR OLD.published_at>clock_timestamp()-interval '7 days'
   OR EXISTS(SELECT FROM public.functions_deliveries d WHERE d.event_id=OLD.event_id AND d.project_id=OLD.project_id AND d.environment=OLD.environment AND d.state IN ('pending','admitted'))) THEN
   RAISE EXCEPTION 'retained document source' USING ERRCODE='23514'; END IF;
  RETURN OLD;
 END IF;
 IF OLD.document_creation_verified IS DISTINCT FROM NEW.document_creation_verified OR
  (OLD.document_creation_verified AND ((to_jsonb(OLD)-ARRAY['updated_at','published_at']) IS DISTINCT FROM (to_jsonb(NEW)-ARRAY['updated_at','published_at'])
   OR (OLD.published_at IS NOT NULL AND NEW.published_at IS DISTINCT FROM OLD.published_at)
   OR NEW.published_at<OLD.occurred_at OR NEW.published_at>clock_timestamp())) THEN
  RAISE EXCEPTION 'immutable document source' USING ERRCODE='23514';
 END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER functions_impl013_source BEFORE INSERT OR UPDATE OR DELETE ON functions_outbox FOR EACH ROW EXECUTE FUNCTION functions_impl013_source();

ALTER TABLE functions_deliveries
 ADD COLUMN document_execution_id uuid REFERENCES functions_executions(id) ON DELETE RESTRICT,
 ADD COLUMN document_admission_proof jsonb,
 ADD CONSTRAINT functions_impl013_document_link CHECK (
 (document_execution_id IS NULL AND document_admission_proof IS NULL)
 OR (document_execution_id IS NOT NULL AND document_admission_proof IS NOT NULL
 AND execution_id IS NULL AND admission_proof IS NULL AND scheduled_at IS NULL AND http_execution_id IS NULL
 AND environment='development' AND state='admitted' AND attempts BETWEEN 1 AND 5 AND next_attempt_at IS NULL
 AND jsonb_typeof(document_admission_proof)='object' AND octet_length(document_admission_proof::text)<=8192));
CREATE UNIQUE INDEX functions_impl013_document_execution ON functions_deliveries(document_execution_id) WHERE document_execution_id IS NOT NULL;

CREATE FUNCTION functions_impl013_document_guard() RETURNS trigger LANGUAGE plpgsql
SET search_path=pg_catalog,public AS $$
DECLARE p jsonb; BEGIN
 IF TG_OP='DELETE' THEN
  IF OLD.document_execution_id IS NOT NULL AND NOT EXISTS (
   SELECT FROM public.functions_executions e WHERE e.id=OLD.document_execution_id
   AND e.state IN('succeeded','failed','timed_out','canceled','dead_letter')
   AND EXISTS(SELECT FROM public.functions_jobs j WHERE j.execution_id=e.id AND j.state='terminal')
   AND NOT EXISTS(SELECT FROM public.functions_jobs j WHERE j.execution_id=e.id AND j.state!='terminal')
   AND EXISTS(SELECT FROM public.functions_reservations r WHERE r.execution_id=e.id AND r.settled_at<=clock_timestamp())
   AND NOT EXISTS(SELECT FROM public.functions_reservations r WHERE r.execution_id=e.id AND (r.settled_at IS NULL OR r.settled_at>clock_timestamp()))
   FOR UPDATE OF e) THEN RAISE EXCEPTION 'live document admission' USING ERRCODE='23514'; END IF;
  RETURN OLD;
 END IF;
 IF TG_OP='UPDATE' AND OLD.document_execution_id IS NOT NULL THEN
  IF NEW IS DISTINCT FROM OLD THEN RAISE EXCEPTION 'immutable document admission' USING ERRCODE='23514'; END IF;
  RETURN NEW;
 END IF;
 IF coalesce(NEW.execution_id,NEW.http_execution_id) IS NOT NULL AND EXISTS(SELECT FROM public.functions_deliveries WHERE document_execution_id=coalesce(NEW.execution_id,NEW.http_execution_id)) THEN
  RAISE EXCEPTION 'cross-producer link' USING ERRCODE='23514';
 END IF;
 IF NEW.document_execution_id IS NULL THEN RETURN NEW; END IF;
 p:=NEW.document_admission_proof;
 IF TG_OP!='UPDATE' OR OLD.state!='pending' OR OLD.execution_id IS NOT NULL OR OLD.http_execution_id IS NOT NULL
  OR NEW.attempts!=OLD.attempts+1 OR OLD.next_attempt_at>clock_timestamp()
  OR OLD.created_at<clock_timestamp()-interval '24 hours' OR OLD.created_at>clock_timestamp()
  OR (to_jsonb(NEW)-ARRAY['state','attempts','next_attempt_at','updated_at','document_execution_id','document_admission_proof']) IS DISTINCT FROM
     (to_jsonb(OLD)-ARRAY['state','attempts','next_attempt_at','updated_at','document_execution_id','document_admission_proof'])
  OR NOT coalesce(p->>'Schema'='document.created/1' AND p->>'MAC' ~ '^[0-9a-f]{64}$'
    AND p->>'InputSHA' ~ '^[0-9a-f]{64}$' AND p->>'Binding' ~ '^[0-9a-f]{64}$'
    AND (p->>'InputBytes')::int BETWEEN 1 AND 2048 AND p->>'KeyID' ~ '^[a-zA-Z0-9._-]{1,80}$'
    AND p->>'DeliveryID'=NEW.id::text AND p->>'ExecutionID'=NEW.document_execution_id::text
    AND p->>'EventID'=NEW.event_id::text AND p->>'PayloadSHA'=NEW.payload_hash
    AND p->>'ProjectID'=NEW.project_id::text AND p->>'Environment'=NEW.environment
    AND p->>'TriggerID'=NEW.trigger_id::text AND p->>'TriggerRevision'=NEW.trigger_revision::text
    AND p->>'SnapshotSHA'=encode(sha256(convert_to(NEW.trigger_snapshot::text,'UTF8')),'hex'),false)
 THEN RAISE EXCEPTION 'invalid document transition' USING ERRCODE='23514'; END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER functions_impl013_document_guard BEFORE INSERT OR UPDATE OR DELETE ON functions_deliveries FOR EACH ROW EXECUTE FUNCTION functions_impl013_document_guard();
CREATE FUNCTION functions_impl013_document_final() RETURNS trigger LANGUAGE plpgsql
SET search_path=pg_catalog,public AS $$
DECLARE p jsonb; BEGIN
 IF NEW.document_execution_id IS NULL THEN RETURN NULL; END IF;
 IF TG_OP='UPDATE' AND OLD.document_execution_id IS NOT NULL THEN RETURN NULL; END IF;
 p:=NEW.document_admission_proof;
 IF NOT EXISTS (
 SELECT FROM public.functions_deliveries d
 JOIN public.functions_triggers t ON t.id=d.trigger_id AND t.project_id=d.project_id AND t.environment=d.environment
 JOIN public.functions_functions f ON f.id=t.function_id AND f.project_id=d.project_id AND f.environment=d.environment
 JOIN public.functions_executions e ON e.id=d.document_execution_id AND e.function_id=f.id AND e.project_id=d.project_id AND e.environment=d.environment
 JOIN public.functions_deployments dep ON dep.id=e.deployment_id AND dep.function_id=f.id AND dep.project_id=d.project_id AND dep.environment=d.environment
 JOIN public.functions_jobs j ON j.execution_id=e.id AND j.project_id=d.project_id AND j.environment=d.environment AND j.function_id=f.id
 JOIN public.functions_reservations r ON r.execution_id=e.id AND r.project_id=d.project_id AND r.environment=d.environment
 JOIN public.functions_objects o ON o.id=e.input_object_id AND o.project_id=d.project_id AND o.environment=d.environment
 JOIN public.functions_outbox src ON src.project_id=d.project_id AND src.environment=d.environment AND src.event_id=d.event_id
 WHERE d.id=NEW.id AND d.document_admission_proof=p AND d.environment='development'
 AND src.document_creation_verified AND src.published_at IS NOT NULL AND src.event_type='database.document.created'
 AND src.resource_id::text=p->>'ResourceID' AND src.occurred_at=(p->>'OccurredAt')::timestamptz
 AND t.type='event' AND t.event_type=src.event_type AND t.enabled AND t.deleted_at IS NULL AND t.revision=d.trigger_revision
 AND t.updated_at<=src.occurred_at AND t.created_at<=src.occurred_at
 AND f.enabled AND f.state='enabled' AND f.active_deployment_id=dep.id AND dep.state='active' AND dep.cancel_requested_at IS NULL
 AND t.input_template IS NULL AND coalesce(t.resource_filter,'')='' AND t.http_secret_version_id IS NULL
 AND p->>'FunctionID'=f.id::text AND p->>'PolicyEpoch'=f.policy_epoch::text
 AND p->>'DeploymentID'=dep.id::text AND p->>'ConfigurationID'=dep.configuration_id::text
 AND e.actor_type='trigger' AND e.actor_key_id IS NULL AND e.subject_id IS NULL AND e.state='queued'
 AND e.deadline_at>clock_timestamp() AND e.deadline_at=(p->>'Deadline')::timestamptz
 AND j.id::text=p->>'JobID' AND j.kind='execution' AND j.state='queued' AND j.deadline_at=e.deadline_at
 AND r.id::text=p->>'ReservationID' AND r.kind='execution' AND r.settled_at IS NULL AND r.expires_at=e.deadline_at
 AND public.functions_impl011_known_budget(e.id,r.budget)
 AND e.xmin=d.xmin AND j.xmin=e.xmin AND r.xmin=e.xmin
 AND o.id::text=p->>'ObjectID' AND o.kind='input' AND o.state='verified' AND o.storage_charge_state='charged'
 AND o.sha256=p->>'InputSHA' AND o.size_bytes=(p->>'InputBytes')::int
 AND NOT EXISTS(SELECT FROM public.functions_deliveries x WHERE x.execution_id=e.id OR x.http_execution_id=e.id)
 ) THEN RAISE EXCEPTION 'document admission graph unavailable' USING ERRCODE='23514'; END IF;
 RETURN NULL;
END $$;
CREATE CONSTRAINT TRIGGER functions_impl013_document_final AFTER INSERT OR UPDATE ON functions_deliveries DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION functions_impl013_document_final();

CREATE FUNCTION functions_impl013_document_execution() RETURNS trigger LANGUAGE plpgsql
SET search_path=pg_catalog,public AS $$
BEGIN
 IF EXISTS(SELECT FROM public.functions_deliveries WHERE document_execution_id=OLD.id) AND
 ROW(NEW.id,NEW.function_id,NEW.environment,NEW.project_id,NEW.actor_type,NEW.actor_key_id,NEW.subject_id,NEW.deployment_id,NEW.input_object_id,NEW.deadline_at,NEW.created_at)
 IS DISTINCT FROM ROW(OLD.id,OLD.function_id,OLD.environment,OLD.project_id,OLD.actor_type,OLD.actor_key_id,OLD.subject_id,OLD.deployment_id,OLD.input_object_id,OLD.deadline_at,OLD.created_at)
 THEN RAISE EXCEPTION 'immutable document identity' USING ERRCODE='23514'; END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER functions_impl013_document_execution BEFORE UPDATE ON functions_executions FOR EACH ROW EXECUTE FUNCTION functions_impl013_document_execution();
