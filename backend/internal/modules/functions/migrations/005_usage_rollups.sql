-- Additive forward accounting only. Existing raw history is NOT guessed or
-- backfilled. Historical reporting before this migration needs separately
-- verified reconciliation. Functions tombstones retain daily counters.
-- Existing leases retain NULL (unknown); only future leases start a known empty
-- meter ledger. The marker survives raw log/meter retention and prevents a
-- second rollup of the same physical meter after its raw row has been removed.
ALTER TABLE functions_job_leases ADD COLUMN usage_rollup_meters jsonb;
ALTER TABLE functions_job_leases ALTER COLUMN usage_rollup_meters SET DEFAULT '{}';
ALTER TABLE functions_job_leases ADD CONSTRAINT functions_ur001 CHECK(
  usage_rollup_meters IS NULL OR (jsonb_typeof(usage_rollup_meters)='object'
  AND usage_rollup_meters - ARRAY['duration_ms','cold_start_ms','cpu_ms','memory_mib_ms']='{}'));
CREATE FUNCTION functions_impl005_rollup_physical() RETURNS trigger
LANGUAGE plpgsql SET search_path=pg_catalog,public AS $$
DECLARE
  function_id_value uuid;
  build_id_value uuid;
  attempt_id_value uuid;
  meters_value jsonb;
BEGIN
  IF TG_OP='UPDATE' THEN
    IF ROW(NEW.project_id,NEW.environment,NEW.attempt_id,NEW.build_id,NEW.meter,NEW.quantity,NEW.occurred_at,NEW.lease_id)
       IS DISTINCT FROM ROW(OLD.project_id,OLD.environment,OLD.attempt_id,OLD.build_id,OLD.meter,OLD.quantity,OLD.occurred_at,OLD.lease_id) THEN
      RAISE EXCEPTION 'immutable physical usage record' USING ERRCODE='23514';
    END IF;
    RETURN NEW;
  END IF;
  SELECT j.function_id,j.build_id,l.execution_attempt_id,l.usage_rollup_meters
    INTO function_id_value,build_id_value,attempt_id_value,meters_value
    FROM public.functions_job_leases l JOIN public.functions_jobs j
      ON j.id=l.job_id AND j.project_id=l.project_id AND j.environment=l.environment
    WHERE l.id=NEW.lease_id AND l.project_id=NEW.project_id AND l.environment=NEW.environment
      AND l.kind=j.kind AND l.execution_id IS NOT DISTINCT FROM j.execution_id
      AND CASE j.kind
        WHEN 'build' THEN l.execution_attempt_id IS NULL AND EXISTS(
          SELECT 1 FROM public.functions_builds b WHERE b.id=j.build_id
            AND b.project_id=j.project_id AND b.environment=j.environment AND b.function_id=j.function_id)
        WHEN 'readiness' THEN l.execution_attempt_id IS NULL AND EXISTS(
          SELECT 1 FROM public.functions_deployments d WHERE d.id=j.deployment_id
            AND d.project_id=j.project_id AND d.environment=j.environment AND d.function_id=j.function_id)
        WHEN 'execution' THEN EXISTS(
          SELECT 1 FROM public.functions_attempts a JOIN public.functions_executions e
            ON e.id=a.execution_id AND e.project_id=a.project_id AND e.environment=a.environment
          WHERE a.id=l.execution_attempt_id AND a.project_id=l.project_id AND a.environment=l.environment
            AND a.worker_id=l.worker_id AND a.lease_generation=l.generation
            AND e.id=j.execution_id AND e.function_id=j.function_id)
        ELSE false END
      -- Raw insert's FK holds KEY SHARE. A non-key marker lock must remain
      -- compatible with peers' FK locks while serializing marker increments.
      FOR NO KEY UPDATE OF l;
  IF NOT FOUND OR NEW.build_id IS DISTINCT FROM build_id_value
     OR NEW.attempt_id IS DISTINCT FROM attempt_id_value OR NOT isfinite(NEW.occurred_at) THEN
    RAISE EXCEPTION 'physical usage ancestry unavailable' USING ERRCODE='23514';
  END IF;
  IF meters_value IS NULL OR NEW.meter NOT IN ('duration_ms','cold_start_ms','cpu_ms','memory_mib_ms')
     OR meters_value ? NEW.meter THEN
    RAISE EXCEPTION 'physical usage rollup unknown or already recorded' USING ERRCODE='23514';
  END IF;
  INSERT INTO public.functions_usage_daily(project_id,environment,function_id,day,meter,quantity)
    VALUES(NEW.project_id,NEW.environment,function_id_value,(NEW.occurred_at AT TIME ZONE 'UTC')::date,NEW.meter,NEW.quantity)
    ON CONFLICT(project_id,environment,function_id,day,meter) DO UPDATE
      SET quantity=functions_usage_daily.quantity+EXCLUDED.quantity,updated_at=clock_timestamp();
  UPDATE public.functions_job_leases SET usage_rollup_meters=meters_value||jsonb_build_object(NEW.meter,NEW.quantity)
    WHERE id=NEW.lease_id;
  RETURN NEW;
END $$;
CREATE TRIGGER functions_impl005_physical_insert AFTER INSERT ON functions_usage_records
FOR EACH ROW EXECUTE FUNCTION functions_impl005_rollup_physical();
CREATE TRIGGER functions_impl005_physical_immutable BEFORE UPDATE ON functions_usage_records
FOR EACH ROW EXECUTE FUNCTION functions_impl005_rollup_physical();

-- One durable logical admission, independent of physical retry count. The
-- existing execution primary key and admission idempotency prevent duplicates.
CREATE FUNCTION functions_impl005_count_execution() RETURNS trigger
LANGUAGE plpgsql SET search_path=pg_catalog,public AS $$
BEGIN
  IF NOT isfinite(NEW.created_at) OR NOT EXISTS(
    SELECT 1 FROM public.functions_deployments d WHERE d.id=NEW.deployment_id
      AND d.project_id=NEW.project_id AND d.environment=NEW.environment AND d.function_id=NEW.function_id) THEN
    RAISE EXCEPTION 'execution creation time unavailable' USING ERRCODE='23514';
  END IF;
  INSERT INTO public.functions_usage_daily(project_id,environment,function_id,day,meter,quantity)
    VALUES(NEW.project_id,NEW.environment,NEW.function_id,(NEW.created_at AT TIME ZONE 'UTC')::date,'execution_count',1)
    ON CONFLICT(project_id,environment,function_id,day,meter) DO UPDATE
      SET quantity=functions_usage_daily.quantity+1,updated_at=clock_timestamp();
  RETURN NEW;
END $$;
CREATE TRIGGER functions_impl005_execution_insert AFTER INSERT ON functions_executions
FOR EACH ROW EXECUTE FUNCTION functions_impl005_count_execution();
