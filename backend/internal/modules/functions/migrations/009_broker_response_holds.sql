-- Existing service operations remain UNKNOWN. A missing historical hold is never
-- inferred as a known zero-byte operation or adopted by the new direct ledger.
ALTER TABLE functions_service_operations
 ADD COLUMN response_reserved_bytes bigint,
 ADD COLUMN response_consumed_bytes bigint,
 ADD COLUMN response_settled_at timestamptz,
 ADD COLUMN fingerprint_key_id text;
ALTER TABLE functions_service_operations ADD CONSTRAINT functions_br009_known CHECK(
 (response_reserved_bytes IS NULL AND response_consumed_bytes IS NULL AND response_settled_at IS NULL AND fingerprint_key_id IS NULL)
 OR coalesce(response_reserved_bytes BETWEEN 1 AND 262144
 AND response_consumed_bytes BETWEEN 0 AND response_reserved_bytes
 AND fingerprint_key_id ~ '^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$'
 AND ((response_settled_at IS NULL AND response_consumed_bytes=0 AND state IN ('pending','uncertain') AND result_object_id IS NULL)
 OR (response_settled_at IS NOT NULL AND isfinite(response_settled_at) AND response_settled_at>=created_at AND state='succeeded' AND result_object_id IS NOT NULL)),false));
CREATE INDEX functions_br009_unsettled ON functions_service_operations(project_id,environment,execution_id)
 WHERE response_reserved_bytes IS NOT NULL AND response_settled_at IS NULL;

-- A purge cannot discard the only durable evidence of an outstanding direct
-- quota hold. Qualified reconciliation must settle it before deleting the row.
CREATE FUNCTION functions_impl009_preserve_response_hold() RETURNS trigger
LANGUAGE plpgsql SET search_path=pg_catalog,public AS $$
BEGIN
 IF OLD.response_reserved_bytes IS NOT NULL AND OLD.response_settled_at IS NULL THEN
  RAISE EXCEPTION 'unsettled broker response hold requires reconciliation' USING ERRCODE='23514';
 END IF;
 RETURN OLD;
END $$;
CREATE TRIGGER functions_impl009_response_delete BEFORE DELETE ON functions_service_operations
 FOR EACH ROW EXECUTE FUNCTION functions_impl009_preserve_response_hold();
