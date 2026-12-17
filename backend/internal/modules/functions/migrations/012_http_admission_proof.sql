-- DISPOSABLE REHEARSAL ONLY. Depends on 011. Never reinterpret its schedule proof.
DO $$ BEGIN
 IF to_regprocedure('public.functions_impl011_known_budget(uuid,jsonb)') IS NULL THEN
  RAISE EXCEPTION 'schedule guard required';
 END IF;
END $$;
ALTER TABLE functions_deliveries
 ADD COLUMN http_execution_id uuid REFERENCES functions_executions(id) ON DELETE RESTRICT,
 ADD COLUMN http_admission_proof jsonb,
 ADD CONSTRAINT functions_impl012_http_link CHECK (
 (http_execution_id IS NULL AND http_admission_proof IS NULL)
 OR (http_execution_id IS NOT NULL AND http_admission_proof IS NOT NULL
 AND execution_id IS NULL AND admission_proof IS NULL AND scheduled_at IS NULL
 AND state='admitted' AND attempts=1 AND jsonb_typeof(http_admission_proof)='object'
 AND octet_length(http_admission_proof::text)<=8192));
CREATE UNIQUE INDEX functions_impl012_http_execution ON functions_deliveries(http_execution_id) WHERE http_execution_id IS NOT NULL;
CREATE FUNCTION functions_impl012_http_guard() RETURNS trigger LANGUAGE plpgsql
SET search_path=pg_catalog,public AS $$
DECLARE p jsonb; BEGIN
 IF TG_OP='DELETE' THEN
  IF OLD.http_execution_id IS NOT NULL AND NOT EXISTS (
   SELECT FROM public.functions_executions e WHERE e.id=OLD.http_execution_id
   AND e.state IN('succeeded','failed','timed_out','canceled','dead_letter')
   AND EXISTS(SELECT FROM public.functions_jobs j WHERE j.execution_id=e.id AND j.state='terminal')
   AND NOT EXISTS(SELECT FROM public.functions_jobs j WHERE j.execution_id=e.id AND j.state!='terminal')
   AND EXISTS(SELECT FROM public.functions_reservations r WHERE r.execution_id=e.id AND r.settled_at<=clock_timestamp())
   AND NOT EXISTS(SELECT FROM public.functions_reservations r WHERE r.execution_id=e.id AND (r.settled_at IS NULL OR r.settled_at>clock_timestamp()))
   FOR UPDATE OF e) THEN RAISE EXCEPTION 'live HTTP admission' USING ERRCODE='23514'; END IF;
  RETURN OLD;
 END IF;
 IF TG_OP='UPDATE' AND OLD.http_execution_id IS NOT NULL THEN
  IF NEW IS DISTINCT FROM OLD THEN RAISE EXCEPTION 'immutable HTTP admission' USING ERRCODE='23514'; END IF;
  RETURN NEW;
 END IF;
 IF NEW.execution_id IS NOT NULL AND EXISTS(SELECT FROM public.functions_deliveries WHERE http_execution_id=NEW.execution_id) THEN
  RAISE EXCEPTION 'cross-producer link' USING ERRCODE='23514';
 END IF;
 IF NEW.http_execution_id IS NULL THEN RETURN NEW; END IF;
 p:=NEW.http_admission_proof;
 IF TG_OP!='UPDATE' OR OLD.state!='pending' OR OLD.execution_id IS NOT NULL OR OLD.attempts!=0
  OR NOT EXISTS(SELECT FROM public.functions_deliveries WHERE id=OLD.id AND xmin=pg_current_xact_id()::text::xid)
  OR (to_jsonb(NEW)-ARRAY['state','attempts','updated_at','http_execution_id','http_admission_proof']) IS DISTINCT FROM
     (to_jsonb(OLD)-ARRAY['state','attempts','updated_at','http_execution_id','http_admission_proof'])
  OR NOT coalesce(p->>'Schema'='signed_http/1' AND p->>'MAC' ~ '^[0-9a-f]{64}$'
    AND p->>'InputSHA' ~ '^[0-9a-f]{64}$' AND p->>'Binding' ~ '^[0-9a-f]{64}$'
    AND (p->>'InputBytes')::int BETWEEN 1 AND 262144
    AND p->>'KeyID' ~ '^[a-zA-Z0-9._-]{1,80}$'
    AND p->>'DeliveryID'=NEW.id::text AND p->>'ExecutionID'=NEW.http_execution_id::text
    AND p->>'EventID'=NEW.event_id::text AND p->>'RawSHA'=NEW.payload_hash,false)
 THEN RAISE EXCEPTION 'invalid HTTP transition' USING ERRCODE='23514'; END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER functions_impl012_http_guard BEFORE INSERT OR UPDATE OR DELETE ON functions_deliveries FOR EACH ROW EXECUTE FUNCTION functions_impl012_http_guard();

CREATE FUNCTION functions_impl012_http_final() RETURNS trigger LANGUAGE plpgsql
SET search_path=pg_catalog,public AS $$
DECLARE p jsonb; BEGIN
 IF NEW.http_execution_id IS NULL THEN RETURN NULL; END IF;
 IF TG_OP='UPDATE' AND OLD.http_execution_id IS NOT NULL THEN RETURN NULL; END IF;
 p:=NEW.http_admission_proof;
 IF NOT EXISTS (
 SELECT FROM public.functions_deliveries d
 JOIN public.functions_triggers t ON t.id=d.trigger_id AND t.project_id=d.project_id AND t.environment=d.environment
 JOIN public.functions_functions f ON f.id=t.function_id AND f.project_id=d.project_id AND f.environment=d.environment
 JOIN public.functions_executions e ON e.id=d.http_execution_id AND e.function_id=f.id AND e.project_id=d.project_id AND e.environment=d.environment
 JOIN public.functions_deployments dep ON dep.id=e.deployment_id AND dep.function_id=f.id AND dep.project_id=d.project_id AND dep.environment=d.environment
 JOIN public.functions_jobs j ON j.execution_id=e.id AND j.project_id=d.project_id AND j.environment=d.environment AND j.function_id=f.id
 JOIN public.functions_reservations r ON r.execution_id=e.id AND r.project_id=d.project_id AND r.environment=d.environment
 JOIN public.functions_objects o ON o.id=e.input_object_id AND o.project_id=d.project_id AND o.environment=d.environment
 JOIN public.functions_secret_versions v ON v.id=t.http_secret_version_id AND v.project_id=d.project_id AND v.environment=d.environment
 JOIN public.functions_secrets s ON s.id=v.secret_id AND s.project_id=d.project_id AND s.environment=d.environment
 WHERE d.id=NEW.id AND d.http_admission_proof=p AND d.trigger_snapshot=to_jsonb(t)
 AND t.type='signed_http' AND t.enabled AND t.deleted_at IS NULL AND t.revision=d.trigger_revision
 AND f.enabled AND f.state='enabled' AND f.active_deployment_id=dep.id AND dep.state='active' AND dep.cancel_requested_at IS NULL
 AND t.input_template IS NULL AND t.resource_filter IS NULL AND NOT s.revoked AND s.deleted_at IS NULL AND NOT v.revoked AND v.purged_at IS NULL
 AND p->'Scope'=jsonb_build_object('ProjectID',d.project_id,'Environment',d.environment,'FunctionID',f.id,'TriggerID',t.id,'SecretID',s.id,'SecretVersionID',v.id,'KeyID',v.key_id,'TriggerRevision',t.revision,'FunctionPolicyEpoch',f.policy_epoch,'SecretPolicyEpoch',s.policy_epoch,'SecretVersion',v.number)
 AND p->>'DeploymentID'=dep.id::text AND p->>'ConfigurationID'=dep.configuration_id::text
 AND e.actor_type='trigger' AND e.actor_key_id IS NULL AND e.subject_id IS NULL AND e.state='queued'
 AND e.deadline_at>clock_timestamp() AND e.deadline_at=(p->>'Deadline')::timestamptz
 AND j.id::text=p->>'JobID' AND j.kind='execution' AND j.state='queued' AND j.deadline_at=e.deadline_at
 AND r.id::text=p->>'ReservationID' AND r.kind='execution' AND r.settled_at IS NULL AND r.expires_at=e.deadline_at
 AND public.functions_impl011_known_budget(e.id,r.budget)
 AND e.xmin=pg_current_xact_id()::text::xid AND j.xmin=e.xmin AND r.xmin=e.xmin
 AND o.id::text=p->>'ObjectID' AND o.kind='input' AND o.state='verified' AND o.storage_charge_state='charged'
 AND o.sha256=p->>'InputSHA' AND o.size_bytes=(p->>'InputBytes')::int
 AND NOT EXISTS(SELECT FROM public.functions_deliveries x WHERE x.execution_id=e.id)
 ) THEN RAISE EXCEPTION 'HTTP admission graph unavailable' USING ERRCODE='23514'; END IF;
 RETURN NULL;
END $$;
CREATE CONSTRAINT TRIGGER functions_impl012_http_final AFTER INSERT OR UPDATE ON functions_deliveries DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION functions_impl012_http_final();

CREATE FUNCTION functions_impl012_http_execution() RETURNS trigger LANGUAGE plpgsql
SET search_path=pg_catalog,public AS $$
BEGIN
 IF EXISTS(SELECT FROM public.functions_deliveries WHERE http_execution_id=OLD.id) AND
 ROW(NEW.id,NEW.function_id,NEW.environment,NEW.project_id,NEW.actor_type,NEW.actor_key_id,NEW.subject_id,NEW.deployment_id,NEW.input_object_id,NEW.deadline_at,NEW.created_at)
 IS DISTINCT FROM ROW(OLD.id,OLD.function_id,OLD.environment,OLD.project_id,OLD.actor_type,OLD.actor_key_id,OLD.subject_id,OLD.deployment_id,OLD.input_object_id,OLD.deadline_at,OLD.created_at)
 THEN RAISE EXCEPTION 'immutable HTTP identity' USING ERRCODE='23514'; END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER functions_impl012_http_execution BEFORE UPDATE ON functions_executions FOR EACH ROW EXECUTE FUNCTION functions_impl012_http_execution();
