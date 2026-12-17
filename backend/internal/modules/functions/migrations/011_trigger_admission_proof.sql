-- UNREGISTERED phase1. Legacy NULL remains UNKNOWN; no inferred backfill.
ALTER TABLE functions_deliveries ADD COLUMN admission_proof jsonb;
CREATE FUNCTION functions_impl011_anchor(p jsonb) RETURNS text LANGUAGE sql IMMUTABLE STRICT
SET search_path=pg_catalog,public AS $$
 SELECT encode(sha256(convert_to('superso.functions.trigger-admission/1','UTF8')||decode('00','hex')||convert_to((p-'anchor_sha256')::text,'UTF8')),'hex')
$$;
-- Stable schedule source policy; do not bind next/last_due_at or updated_at.
CREATE FUNCTION functions_impl011_schedule_hash(t uuid) RETURNS text LANGUAGE sql STABLE STRICT
SET search_path=pg_catalog,public AS $$
 SELECT encode(sha256(convert_to('superso.functions.schedule-source/1','UTF8')||decode('00','hex')||convert_to(jsonb_build_array(id,project_id,environment,trigger_id,to_char(created_at AT TIME ZONE 'UTC','YYYY-MM-DD"T"HH24:MI:SS.US"Z"'),cron,timezone,overlap,misfire,revision)::text,'UTF8')),'hex') FROM public.functions_schedules WHERE trigger_id=t AND isfinite(created_at) AND created_at<=clock_timestamp() AND revision>=1
$$;
CREATE FUNCTION functions_impl011_shape(p jsonb) RETURNS boolean LANGUAGE plpgsql IMMUTABLE
SET search_path=pg_catalog,public AS $$
DECLARE k text; u uuid; t timestamptz; BEGIN
 IF p IS NULL THEN RETURN true; END IF;
 IF jsonb_typeof(p)!='object' OR octet_length(p::text)>8192 OR (SELECT count(*) FROM jsonb_object_keys(p))!=24 OR
 jsonb_typeof(p->'schema')!='string' OR jsonb_typeof(p->'environment')!='string' OR p->>'schema'!='superso.functions.trigger-admission/1' OR p->>'environment' NOT IN('development','production') THEN RETURN false; END IF;
 FOR k IN SELECT unnest(ARRAY['schema','project_id','environment','function_id','delivery_id','trigger_id','event_id','trigger_revision','trigger_snapshot_sha256','payload_sha256','schedule_sha256','execution_id','deployment_id','configuration_id','input_object_id','policy_epoch','admitted_at','deadline_at','input_sha256','input_bytes','input_mac','input_mac_key_id','input_binding_sha256','anchor_sha256']) LOOP
  IF NOT p?k OR p->k='null'::jsonb THEN RETURN false; END IF;
 END LOOP;
 FOREACH k IN ARRAY ARRAY['project_id','function_id','delivery_id','trigger_id','event_id','execution_id','deployment_id','configuration_id','input_object_id'] LOOP
  IF jsonb_typeof(p->k)!='string' THEN RETURN false; END IF; u:=(p->>k)::uuid;
  IF u='00000000-0000-0000-0000-000000000000' OR u::text!=p->>k THEN RETURN false; END IF;
 END LOOP;
 FOREACH k IN ARRAY ARRAY['trigger_snapshot_sha256','payload_sha256','schedule_sha256','input_sha256','input_mac','input_binding_sha256','anchor_sha256'] LOOP
  IF jsonb_typeof(p->k)!='string' OR p->>k !~ '^[0-9a-f]{64}$' THEN RETURN false; END IF;
 END LOOP;
 FOREACH k IN ARRAY ARRAY['trigger_revision','policy_epoch','input_bytes'] LOOP
  IF jsonb_typeof(p->k)!='number' OR p->>k !~ '^[0-9]+$' THEN RETURN false; END IF;
 END LOOP;
 IF (p->>'trigger_revision')::bigint<1 OR (p->>'policy_epoch')::bigint<0 OR (p->>'input_bytes')::int NOT BETWEEN 1 AND 262144 OR jsonb_typeof(p->'input_mac_key_id')!='string' OR p->>'input_mac_key_id' !~ '^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$' THEN RETURN false; END IF;
 FOREACH k IN ARRAY ARRAY['admitted_at','deadline_at'] LOOP
  IF jsonb_typeof(p->k)!='string' OR p->>k !~ '^([0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2})(\.[0-9]{1,6})?Z$' THEN RETURN false; END IF;
  t:=(p->>k)::timestamptz;IF NOT isfinite(t) OR t<'1970-01-01 UTC' OR t>='10000-01-01 UTC' THEN RETURN false; END IF;
 END LOOP;
 RETURN (p->>'deadline_at')::timestamptz>(p->>'admitted_at')::timestamptz AND p->>'anchor_sha256'=public.functions_impl011_anchor(p);
 EXCEPTION WHEN OTHERS THEN RETURN false;
END $$;
ALTER TABLE functions_deliveries ADD CONSTRAINT functions_impl011_known_shape CHECK(functions_impl011_shape(admission_proof));
CREATE UNIQUE INDEX functions_impl011_known_execution ON functions_deliveries(project_id,environment,execution_id) WHERE admission_proof IS NOT NULL;

-- SQL mirror of the native execution reservation shape/formula for DELETE
-- safety only. This does not settle accounting or prove physical drain.
CREATE FUNCTION functions_impl011_known_budget(eid uuid,b jsonb) RETURNS boolean LANGUAGE plpgsql STABLE
SET search_path=pg_catalog,public AS $$
DECLARE l jsonb; r jsonb; a integer; seconds integer; cpu integer; mem integer; BEGIN
 SELECT c.limits,c.retry_policy INTO l,r FROM public.functions_executions e JOIN public.functions_deployments d ON d.id=e.deployment_id AND d.project_id=e.project_id AND d.environment=e.environment AND d.function_id=e.function_id JOIN public.functions_configurations c ON c.id=d.configuration_id AND c.project_id=e.project_id AND c.environment=e.environment AND c.function_id=e.function_id WHERE e.id=eid;
 IF NOT FOUND THEN RETURN false; END IF;
 a:=(r->>'max_attempts')::int;seconds:=(l->>'deadline_seconds')::int;cpu:=(l->>'cpu_millis')::int;mem:=(l->>'memory_mib')::int;
 IF a NOT BETWEEN 1 AND 3 OR seconds NOT BETWEEN 1 AND 60 OR cpu NOT BETWEEN 100 AND 1000 OR mem NOT BETWEEN 128 AND 512 THEN RETURN false; END IF;
 RETURN coalesce(b=jsonb_build_object('schema','superso.functions.execution-reservation/1','storage_bytes',1310720::bigint*a,'cpu_ms',seconds::bigint*cpu,'memory_mib_ms',mem::bigint*seconds*1000,'max_attempts',a),false);
 EXCEPTION WHEN OTHERS THEN RETURN false;
END $$;
CREATE FUNCTION functions_impl011_delivery_guard() RETURNS trigger LANGUAGE plpgsql
SET search_path=pg_catalog,public AS $$
DECLARE x uuid; BEGIN
 IF TG_OP='DELETE' THEN
  IF OLD.admission_proof IS NULL THEN RETURN OLD; END IF;
  PERFORM 1 FROM public.functions_executions WHERE id=OLD.execution_id FOR UPDATE;
  IF NOT EXISTS(SELECT 1 FROM public.functions_executions WHERE id=OLD.execution_id AND state IN('succeeded','failed','timed_out','canceled','dead_letter')) OR
    NOT EXISTS(SELECT 1 FROM public.functions_jobs WHERE execution_id=OLD.execution_id) OR
    EXISTS(SELECT 1 FROM public.functions_jobs WHERE execution_id=OLD.execution_id AND (kind!='execution' OR state!='terminal' OR project_id!=OLD.project_id OR environment!=OLD.environment)) OR
    EXISTS(SELECT 1 FROM public.functions_reservations WHERE execution_id=OLD.execution_id AND (kind!='execution' OR project_id!=OLD.project_id OR environment!=OLD.environment OR settled_at IS NULL OR NOT isfinite(settled_at) OR settled_at>clock_timestamp() OR NOT public.functions_impl011_known_budget(OLD.execution_id,budget) OR jsonb_typeof(budget)!='object' OR charged_storage_bytes<0 OR coalesce((budget->>'storage_bytes')::bigint<charged_storage_bytes,true))) THEN
    RAISE EXCEPTION 'live trigger admission cannot be deleted' USING ERRCODE='23514'; END IF;
  RETURN OLD;
 END IF;
 IF TG_OP='UPDATE' AND OLD.admission_proof IS NOT NULL THEN
  IF NEW IS DISTINCT FROM OLD THEN RAISE EXCEPTION 'immutable trigger admission' USING ERRCODE='23514'; END IF; RETURN NEW;
 END IF;
 IF NEW.execution_id IS NOT NULL THEN
  PERFORM 1 FROM public.functions_executions WHERE id=NEW.execution_id FOR UPDATE;
  IF EXISTS(SELECT 1 FROM public.functions_deliveries d WHERE d.execution_id=NEW.execution_id AND d.id!=NEW.id AND (d.admission_proof IS NOT NULL OR NEW.admission_proof IS NOT NULL)) THEN RAISE EXCEPTION 'duplicate trigger execution link' USING ERRCODE='23514'; END IF;
 END IF;
 IF NEW.admission_proof IS NOT NULL THEN
  IF TG_OP!='UPDATE' THEN RAISE EXCEPTION 'proof requires native admission transition' USING ERRCODE='23514'; END IF;
  IF OLD.state!='pending' OR OLD.execution_id IS NOT NULL OR NEW.state!='admitted' OR NEW.execution_id IS NULL OR
    ROW(NEW.id,NEW.project_id,NEW.environment,NEW.trigger_id,NEW.event_id,NEW.payload_hash,NEW.scheduled_at,NEW.trigger_revision,NEW.trigger_snapshot,NEW.created_at)
      IS DISTINCT FROM ROW(OLD.id,OLD.project_id,OLD.environment,OLD.trigger_id,OLD.event_id,OLD.payload_hash,OLD.scheduled_at,OLD.trigger_revision,OLD.trigger_snapshot,OLD.created_at) THEN RAISE EXCEPTION 'invalid trigger admission transition' USING ERRCODE='23514'; END IF;
 ELSIF NEW.execution_id IS NOT NULL AND (TG_OP='INSERT' OR NEW.execution_id IS DISTINCT FROM OLD.execution_id OR NEW.state IS DISTINCT FROM OLD.state) THEN
  RAISE EXCEPTION 'new proofless trigger execution link' USING ERRCODE='23514';
 END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER functions_impl011_delivery_guard BEFORE INSERT OR UPDATE OR DELETE ON functions_deliveries FOR EACH ROW EXECUTE FUNCTION functions_impl011_delivery_guard();

-- Sibling data-modifying CTE rows are validated at the final transaction state.
CREATE FUNCTION functions_impl011_final_graph() RETURNS trigger LANGUAGE plpgsql
SET search_path=pg_catalog,public AS $$
DECLARE d public.functions_deliveries%ROWTYPE; p jsonb; BEGIN
 -- Validate creation exactly once, at NULL->known transition. The BEFORE guard
 -- already rejects every mutation of known rows and permits exact no-ops. A
 -- later no-op must not demand that legitimately running/terminal work is new.
 IF NEW.admission_proof IS NULL THEN RETURN NULL; END IF;
 IF TG_OP='UPDATE' AND OLD.admission_proof IS NOT NULL THEN RETURN NULL; END IF;
 SELECT * INTO d FROM public.functions_deliveries WHERE id=NEW.id;
 IF NOT FOUND OR d.admission_proof IS NULL THEN RETURN NULL; END IF; p:=d.admission_proof;
 IF NOT public.functions_impl011_shape(p) OR NOT EXISTS(SELECT 1 FROM public.functions_schedules WHERE trigger_id=d.trigger_id AND public.functions_impl011_schedule_hash(d.trigger_id)=p->>'schedule_sha256') OR d.scheduled_at IS NULL OR d.state!='admitted' OR
 p->>'delivery_id'!=d.id::text OR p->>'project_id'!=d.project_id::text OR p->>'environment'!=d.environment OR p->>'trigger_id'!=d.trigger_id::text OR p->>'event_id'!=d.event_id::text OR p->>'payload_sha256'!=d.payload_hash OR (p->>'trigger_revision')::bigint!=d.trigger_revision OR p->>'execution_id'!=d.execution_id::text OR (p->>'admitted_at')::timestamptz>clock_timestamp() OR
 NOT EXISTS(SELECT 1 FROM public.functions_triggers t JOIN public.functions_functions f ON f.id=t.function_id AND f.project_id=t.project_id AND f.environment=t.environment JOIN public.functions_executions e ON e.id=d.execution_id AND e.project_id=t.project_id AND e.environment=t.environment JOIN public.functions_deployments dep ON dep.id=e.deployment_id AND dep.project_id=e.project_id AND dep.environment=e.environment AND dep.function_id=e.function_id
 WHERE t.id=d.trigger_id AND t.type='schedule' AND t.project_id=d.project_id AND t.environment=d.environment AND t.function_id=(p->>'function_id')::uuid AND e.function_id=t.function_id AND e.state='queued' AND e.attempt_count=0 AND e.cancel_requested_at IS NULL AND NOT EXISTS(SELECT 1 FROM public.functions_attempts WHERE execution_id=e.id) AND NOT EXISTS(SELECT 1 FROM public.functions_job_leases WHERE execution_id=e.id) AND e.actor_type='trigger' AND e.actor_key_id IS NULL AND e.subject_id IS NULL AND e.deployment_id=(p->>'deployment_id')::uuid AND dep.configuration_id=(p->>'configuration_id')::uuid AND e.input_object_id=(p->>'input_object_id')::uuid AND e.created_at=(p->>'admitted_at')::timestamptz AND e.deadline_at=(p->>'deadline_at')::timestamptz AND f.policy_epoch=(p->>'policy_epoch')::bigint) OR
 (SELECT count(*) FROM public.functions_jobs WHERE execution_id=d.execution_id AND kind='execution' AND project_id=d.project_id AND environment=d.environment AND function_id=(p->>'function_id')::uuid AND state='queued' AND deadline_at=(p->>'deadline_at')::timestamptz)!=1 OR
 (SELECT count(*) FROM public.functions_reservations WHERE execution_id=d.execution_id AND kind='execution' AND project_id=d.project_id AND environment=d.environment AND settled_at IS NULL AND expires_at=(p->>'deadline_at')::timestamptz AND budget->>'schema'='superso.functions.execution-reservation/1')!=1 OR
 NOT EXISTS(SELECT 1 FROM public.functions_objects o WHERE o.id=(p->>'input_object_id')::uuid AND o.project_id=d.project_id AND o.environment=d.environment AND o.kind='input' AND o.state='verified' AND o.sha256=p->>'input_sha256' AND o.size_bytes=(p->>'input_bytes')::bigint AND o.storage_charge_state='charged') THEN RAISE EXCEPTION 'trigger admission graph unavailable' USING ERRCODE='23514'; END IF;
 RETURN NULL;
END $$;
CREATE CONSTRAINT TRIGGER functions_impl011_final_graph AFTER INSERT OR UPDATE ON functions_deliveries DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION functions_impl011_final_graph();

CREATE FUNCTION functions_impl011_execution_guard() RETURNS trigger LANGUAGE plpgsql
SET search_path=pg_catalog,public AS $$ BEGIN
 IF (OLD.actor_type='trigger' AND OLD.state IN('succeeded','failed','timed_out','canceled','dead_letter') AND (NEW.actor_type IS DISTINCT FROM OLD.actor_type OR NEW.state IS DISTINCT FROM OLD.state)) OR
 (EXISTS(SELECT 1 FROM public.functions_deliveries WHERE execution_id=OLD.id AND admission_proof IS NOT NULL) AND
 ROW(NEW.actor_type,NEW.actor_key_id,NEW.subject_id,NEW.deployment_id,NEW.input_object_id,NEW.deadline_at) IS DISTINCT FROM ROW(OLD.actor_type,OLD.actor_key_id,OLD.subject_id,OLD.deployment_id,OLD.input_object_id,OLD.deadline_at)) THEN RAISE EXCEPTION 'immutable trigger execution identity' USING ERRCODE='23514'; END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER functions_impl011_execution_guard BEFORE UPDATE ON functions_executions FOR EACH ROW EXECUTE FUNCTION functions_impl011_execution_guard();
