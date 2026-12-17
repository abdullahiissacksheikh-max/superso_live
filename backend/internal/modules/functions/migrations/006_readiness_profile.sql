-- Implementation extension: no guessed profile/backfill for historical rows.
ALTER TABLE functions_deployments ADD COLUMN readiness_profile jsonb;
ALTER TABLE functions_deployments ADD COLUMN readiness_profile_digest char(64);
ALTER TABLE functions_deployments ADD CONSTRAINT functions_rp001 CHECK (
  (readiness_profile IS NULL AND readiness_profile_digest IS NULL) OR
  COALESCE(jsonb_typeof(readiness_profile)='object' AND octet_length(readiness_profile::text)<=32768
    AND readiness_profile_digest ~ '^[0-9a-f]{64}$',false));
CREATE FUNCTION functions_impl006_immutable_readiness_profile() RETURNS trigger
LANGUAGE plpgsql SET search_path=pg_catalog,public AS $$
BEGIN
  IF NEW.readiness_profile IS DISTINCT FROM OLD.readiness_profile
     OR NEW.readiness_profile_digest IS DISTINCT FROM OLD.readiness_profile_digest
     OR ROW(NEW.project_id,NEW.environment,NEW.function_id,NEW.version_id,NEW.configuration_id,NEW.expected_generation,NEW.rollback_of,NEW.created_at)
       IS DISTINCT FROM ROW(OLD.project_id,OLD.environment,OLD.function_id,OLD.version_id,OLD.configuration_id,OLD.expected_generation,OLD.rollback_of,OLD.created_at) THEN
    RAISE EXCEPTION 'immutable deployment readiness profile' USING ERRCODE='23514';
  END IF;
  RETURN NEW;
END $$;
CREATE TRIGGER functions_impl006_immutable_readiness_profile BEFORE UPDATE ON functions_deployments
FOR EACH ROW EXECUTE FUNCTION functions_impl006_immutable_readiness_profile();
