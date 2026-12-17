-- Implementation extension: TWO additional entities; the canonical31 entity /
-- 290 constraint blueprint remains historical. No guessed historical backfill.
-- Locks exclude writes throughout observer installation and coverage capture.
LOCK TABLE functions_executions,functions_job_leases,functions_usage_records,
 functions_objects,functions_service_operations IN SHARE ROW EXCLUSIVE MODE NOWAIT;

CREATE TABLE functions_analytics_coverage (
 singleton boolean PRIMARY KEY DEFAULT true CHECK(singleton),
 version integer NOT NULL CHECK(version=1),
 covered_from timestamptz NOT NULL CHECK(isfinite(covered_from)),
 retention_floor timestamptz NOT NULL CHECK(isfinite(retention_floor) AND retention_floor>=covered_from)
);
CREATE TABLE functions_analytics_events (
 kind text NOT NULL CHECK(kind IN ('execution_admitted','execution_terminal','queue_wait_ms','duration_ms','cpu_ms','memory_mib_ms','storage_charge','broker_call','physical_unknown')),
 source_id uuid NOT NULL,
 project_id uuid NOT NULL REFERENCES projects(id) ON DELETE RESTRICT,
 environment text NOT NULL CHECK(environment IN ('development','production')),
 function_id uuid,
 occurred_at timestamptz NOT NULL CHECK(isfinite(occurred_at)),
 quantity bigint CHECK(quantity>=0),
 pool text CHECK(pool IN ('build','execution','readiness')),
 outcome text CHECK(outcome IN ('succeeded','failed','timed_out','canceled','dead_letter')),
 PRIMARY KEY(kind,source_id),
 FOREIGN KEY(project_id,environment,function_id) REFERENCES functions_functions(project_id,environment,id) ON DELETE RESTRICT,
 CHECK((kind='physical_unknown' AND quantity IS NULL) OR (kind!='physical_unknown' AND quantity IS NOT NULL)),
 CHECK((kind IN ('queue_wait_ms','duration_ms','cpu_ms','memory_mib_ms','physical_unknown') AND pool IS NOT NULL) OR (kind NOT IN ('queue_wait_ms','duration_ms','cpu_ms','memory_mib_ms','physical_unknown') AND pool IS NULL)),
 CHECK(kind!='queue_wait_ms' OR pool='execution'),
 CHECK((kind='execution_terminal' AND outcome IS NOT NULL) OR (kind!='execution_terminal' AND outcome IS NULL)),
 CHECK(function_id IS NOT NULL OR kind='storage_charge'),
 CHECK(kind NOT IN ('execution_admitted','execution_terminal','broker_call') OR quantity=1)
);
CREATE INDEX functions_impl008_project_time ON functions_analytics_events(project_id,environment,occurred_at,kind);
CREATE INDEX functions_impl008_function_time ON functions_analytics_events(project_id,environment,function_id,occurred_at,kind);
CREATE INDEX functions_impl008_retention ON functions_analytics_events(occurred_at,kind,source_id);

CREATE FUNCTION functions_impl008_immutable() RETURNS trigger LANGUAGE plpgsql
SET search_path=pg_catalog,public AS $$ BEGIN
 IF NEW IS DISTINCT FROM OLD THEN RAISE EXCEPTION 'immutable analytics event' USING ERRCODE='23514'; END IF;
 RETURN OLD;
END $$;
CREATE TRIGGER functions_impl008_immutable BEFORE UPDATE ON functions_analytics_events
FOR EACH ROW EXECUTE FUNCTION functions_impl008_immutable();

CREATE FUNCTION functions_impl008_emit(k text,s uuid,p uuid,e text,f uuid,t timestamptz,q bigint,pool_value text,outcome_value text)
RETURNS void LANGUAGE plpgsql SET search_path=pg_catalog,public AS $$ BEGIN
 IF t IS NULL OR NOT isfinite(t) OR t>clock_timestamp() THEN
  RAISE EXCEPTION 'analytics event time unavailable' USING ERRCODE='23514';
 END IF;
 INSERT INTO public.functions_analytics_events(kind,source_id,project_id,environment,function_id,occurred_at,quantity,pool,outcome)
 VALUES(k,s,p,e,f,t,q,pool_value,outcome_value)
 ON CONFLICT(kind,source_id) DO UPDATE SET project_id=EXCLUDED.project_id,environment=EXCLUDED.environment,
 function_id=EXCLUDED.function_id,occurred_at=EXCLUDED.occurred_at,quantity=EXCLUDED.quantity,pool=EXCLUDED.pool,outcome=EXCLUDED.outcome;
END $$;

CREATE FUNCTION functions_impl008_execution() RETURNS trigger LANGUAGE plpgsql
SET search_path=pg_catalog,public AS $$ BEGIN
 IF TG_OP='INSERT' THEN
  PERFORM public.functions_impl008_emit('execution_admitted',NEW.id,NEW.project_id,NEW.environment,NEW.function_id,NEW.created_at,1,NULL,NULL);
 ELSIF ROW(NEW.id,NEW.project_id,NEW.environment,NEW.function_id,NEW.created_at) IS DISTINCT FROM ROW(OLD.id,OLD.project_id,OLD.environment,OLD.function_id,OLD.created_at) THEN
  RAISE EXCEPTION 'immutable analytics execution ancestry' USING ERRCODE='23514';
 END IF;
 IF NEW.state IN ('succeeded','failed','timed_out','canceled','dead_letter') AND
   (TG_OP='INSERT' OR ROW(NEW.state,NEW.terminal_at) IS DISTINCT FROM ROW(OLD.state,OLD.terminal_at)) THEN
  PERFORM public.functions_impl008_emit('execution_terminal',NEW.id,NEW.project_id,NEW.environment,NEW.function_id,NEW.terminal_at,1,NULL,NEW.state);
 END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER functions_impl008_execution AFTER INSERT OR UPDATE ON functions_executions
FOR EACH ROW EXECUTE FUNCTION functions_impl008_execution();

CREATE FUNCTION functions_impl008_lease() RETURNS trigger LANGUAGE plpgsql
SET search_path=pg_catalog,public AS $$
DECLARE f uuid; admitted timestamptz; attempt_number integer; BEGIN
 IF TG_OP='INSERT' AND NEW.kind='execution' THEN
  SELECT e.function_id,e.created_at,a.number INTO f,admitted,attempt_number
   FROM public.functions_jobs j JOIN public.functions_executions e ON e.id=j.execution_id AND e.project_id=j.project_id AND e.environment=j.environment AND e.function_id=j.function_id
   JOIN public.functions_attempts a ON a.id=NEW.execution_attempt_id AND a.execution_id=e.id AND a.project_id=e.project_id AND a.environment=e.environment AND a.worker_id=NEW.worker_id AND a.lease_generation=NEW.generation
   WHERE j.id=NEW.job_id AND j.project_id=NEW.project_id AND j.environment=NEW.environment AND j.kind='execution' AND NEW.execution_id=e.id;
  IF NOT FOUND OR NEW.leased_at<admitted THEN RAISE EXCEPTION 'analytics lease ancestry unavailable' USING ERRCODE='23514'; END IF;
  IF attempt_number=1 THEN
   PERFORM public.functions_impl008_emit('queue_wait_ms',NEW.execution_id,NEW.project_id,NEW.environment,f,NEW.leased_at,floor(extract(epoch FROM NEW.leased_at-admitted)*1000)::bigint,'execution',NULL);
  END IF;
 END IF;
 IF TG_OP='UPDATE' AND NEW.finished_at IS NOT NULL AND OLD.finished_at IS NULL THEN
  SELECT j.function_id INTO f FROM public.functions_jobs j WHERE j.id=NEW.job_id AND j.project_id=NEW.project_id AND j.environment=NEW.environment AND j.kind=NEW.kind;
  IF NOT FOUND THEN RAISE EXCEPTION 'analytics physical ancestry unavailable' USING ERRCODE='23514'; END IF;
  IF NEW.usage_rollup_meters IS NULL OR NOT (NEW.usage_rollup_meters ?& ARRAY['duration_ms','cold_start_ms','cpu_ms','memory_mib_ms']) OR
   (SELECT count(*) FROM public.functions_analytics_events ev WHERE ev.source_id=NEW.id AND ev.project_id=NEW.project_id AND ev.environment=NEW.environment AND ev.function_id=f AND ev.pool=NEW.kind AND ev.kind IN ('duration_ms','cpu_ms','memory_mib_ms') AND to_jsonb(ev.quantity)=NEW.usage_rollup_meters->ev.kind)!=3 THEN
   PERFORM public.functions_impl008_emit('physical_unknown',NEW.id,NEW.project_id,NEW.environment,f,NEW.finished_at,NULL,NEW.kind,NULL);
  END IF;
 END IF;
 IF TG_OP='UPDATE' AND (ROW(NEW.id,NEW.project_id,NEW.environment,NEW.job_id,NEW.worker_id,NEW.generation,NEW.kind,NEW.execution_id,NEW.execution_attempt_id,NEW.leased_at) IS DISTINCT FROM ROW(OLD.id,OLD.project_id,OLD.environment,OLD.job_id,OLD.worker_id,OLD.generation,OLD.kind,OLD.execution_id,OLD.execution_attempt_id,OLD.leased_at) OR (OLD.finished_at IS NOT NULL AND NEW.finished_at IS DISTINCT FROM OLD.finished_at)) THEN
  RAISE EXCEPTION 'immutable analytics physical ancestry' USING ERRCODE='23514';
 END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER functions_impl008_lease AFTER INSERT OR UPDATE ON functions_job_leases
FOR EACH ROW EXECUTE FUNCTION functions_impl008_lease();

CREATE FUNCTION functions_impl008_meter() RETURNS trigger LANGUAGE plpgsql
SET search_path=pg_catalog,public AS $$ DECLARE f uuid; pool_value text; BEGIN
 IF NEW.meter NOT IN ('duration_ms','cpu_ms','memory_mib_ms') THEN RETURN NEW; END IF;
 SELECT j.function_id,l.kind INTO f,pool_value FROM public.functions_job_leases l JOIN public.functions_jobs j
 ON j.id=l.job_id AND j.project_id=l.project_id AND j.environment=l.environment AND j.kind=l.kind
 WHERE l.id=NEW.lease_id AND l.project_id=NEW.project_id AND l.environment=NEW.environment;
 IF NOT FOUND THEN RAISE EXCEPTION 'analytics meter ancestry unavailable' USING ERRCODE='23514'; END IF;
 PERFORM public.functions_impl008_emit(NEW.meter,NEW.lease_id,NEW.project_id,NEW.environment,f,NEW.occurred_at,NEW.quantity,pool_value,NULL);
 RETURN NEW;
END $$;
CREATE TRIGGER functions_impl008_meter AFTER INSERT ON functions_usage_records
FOR EACH ROW EXECUTE FUNCTION functions_impl008_meter();

CREATE FUNCTION functions_impl008_storage() RETURNS trigger LANGUAGE plpgsql
SET search_path=pg_catalog,public AS $$ DECLARE f uuid; n bigint; unknown_ref boolean; BEGIN
 IF NEW.storage_charge_state!='charged' OR (TG_OP='UPDATE' AND OLD.storage_charge_state='charged') THEN RETURN NEW; END IF;
 IF NEW.storage_charged_bytes IS NULL OR NEW.storage_charged_bytes!=NEW.size_bytes THEN
  RAISE EXCEPTION 'analytics object charge unavailable' USING ERRCODE='23514'; END IF;
 SELECT count(DISTINCT function_id),min(function_id::text)::uuid INTO n,f FROM (
  SELECT s.function_id FROM public.functions_sources s WHERE s.object_id=NEW.id AND s.project_id=NEW.project_id AND s.environment=NEW.environment
  UNION ALL SELECT v.function_id FROM public.functions_versions v WHERE v.object_id=NEW.id AND v.project_id=NEW.project_id AND v.environment=NEW.environment
  UNION ALL SELECT e.function_id FROM public.functions_executions e WHERE (e.input_object_id=NEW.id OR e.result_object_id=NEW.id) AND e.project_id=NEW.project_id AND e.environment=NEW.environment
  UNION ALL SELECT e.function_id FROM public.functions_service_operations so JOIN public.functions_executions e ON e.id=so.execution_id AND e.project_id=so.project_id AND e.environment=so.environment WHERE so.result_object_id=NEW.id AND so.project_id=NEW.project_id AND so.environment=NEW.environment
  UNION ALL SELECT j.function_id FROM public.functions_log_chunks lc JOIN public.functions_job_leases l ON l.id=lc.lease_id AND l.project_id=lc.project_id AND l.environment=lc.environment JOIN public.functions_jobs j ON j.id=l.job_id AND j.project_id=l.project_id AND j.environment=l.environment WHERE lc.object_id=NEW.id AND lc.project_id=NEW.project_id AND lc.environment=NEW.environment
  UNION ALL SELECT e.function_id FROM public.functions_outbox o JOIN public.functions_executions e ON e.id=o.origin_execution_id AND e.project_id=o.project_id AND e.environment=o.environment WHERE o.payload_object_id=NEW.id AND o.project_id=NEW.project_id AND o.environment=NEW.environment
  UNION ALL SELECT coalesce(b.function_id,e.function_id) FROM public.functions_reservations r LEFT JOIN public.functions_builds b ON b.id=r.build_id AND b.project_id=r.project_id AND b.environment=r.environment LEFT JOIN public.functions_executions e ON e.id=r.execution_id AND e.project_id=r.project_id AND e.environment=r.environment WHERE NEW.storage_charge_origin='reservation' AND r.id=NEW.storage_charge_ref AND r.project_id=NEW.project_id AND r.environment=NEW.environment
 ) refs WHERE function_id IS NOT NULL;
 SELECT EXISTS(SELECT 1 FROM public.functions_outbox WHERE payload_object_id=NEW.id AND origin_execution_id IS NULL) INTO unknown_ref;
 IF n!=1 OR unknown_ref THEN f=NULL; END IF;
 PERFORM public.functions_impl008_emit('storage_charge',NEW.id,NEW.project_id,NEW.environment,f,NEW.storage_charged_at,NEW.storage_charged_bytes,NULL,NULL);
 RETURN NEW;
END $$;
CREATE CONSTRAINT TRIGGER functions_impl008_storage AFTER INSERT OR UPDATE ON functions_objects
DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION functions_impl008_storage();

CREATE FUNCTION functions_impl008_broker() RETURNS trigger LANGUAGE plpgsql
SET search_path=pg_catalog,public AS $$ DECLARE f uuid; BEGIN
 SELECT e.function_id INTO f FROM public.functions_executions e JOIN public.functions_attempts a ON a.execution_id=e.id AND a.project_id=e.project_id AND a.environment=e.environment
 WHERE e.id=NEW.execution_id AND a.id=NEW.attempt_id AND e.project_id=NEW.project_id AND e.environment=NEW.environment;
 IF NOT FOUND THEN RAISE EXCEPTION 'analytics broker ancestry unavailable' USING ERRCODE='23514'; END IF;
 PERFORM public.functions_impl008_emit('broker_call',NEW.id,NEW.project_id,NEW.environment,f,NEW.created_at,1,NULL,NULL);
 RETURN NEW;
END $$;
CREATE TRIGGER functions_impl008_broker AFTER INSERT ON functions_service_operations
FOR EACH ROW EXECUTE FUNCTION functions_impl008_broker();

-- Runner.applied_at is transaction-start NOW(). Legacy future event times would
-- otherwise hide unobserved rows INSIDE a claimed forward coverage interval.
-- Abort atomically; no data repair, guessed backfill or artificial future start.
DO $$ DECLARE installed timestamptz; latest timestamptz; invalid boolean; BEGIN
 SELECT max(t),coalesce(bool_or(bad),false) INTO latest,invalid FROM (
  SELECT greatest(max(created_at),max(terminal_at)) t,coalesce(bool_or(NOT isfinite(created_at) OR (terminal_at IS NOT NULL AND NOT isfinite(terminal_at))),false) bad FROM public.functions_executions
  UNION ALL SELECT max(occurred_at),coalesce(bool_or(NOT isfinite(occurred_at)),false) FROM public.functions_usage_records
  UNION ALL SELECT greatest(max(leased_at),max(finished_at)),coalesce(bool_or(NOT isfinite(leased_at) OR (finished_at IS NOT NULL AND NOT isfinite(finished_at))),false) FROM public.functions_job_leases
  UNION ALL SELECT max(storage_charged_at),coalesce(bool_or(NOT isfinite(storage_charged_at)),false) FROM public.functions_objects WHERE storage_charged_at IS NOT NULL
  UNION ALL SELECT max(created_at),coalesce(bool_or(NOT isfinite(created_at)),false) FROM public.functions_service_operations
 ) legacy;
 installed=clock_timestamp();
 IF invalid OR (latest IS NOT NULL AND latest>=installed) THEN
  RAISE EXCEPTION 'analytics legacy event clock requires verified reconciliation' USING ERRCODE='23514';
 END IF;
 INSERT INTO public.functions_analytics_coverage(singleton,version,covered_from,retention_floor) VALUES(true,1,installed,installed);
END $$;
