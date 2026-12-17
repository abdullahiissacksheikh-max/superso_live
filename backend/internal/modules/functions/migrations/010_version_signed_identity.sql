-- Forward-only exact signed identity. Old JSONB alone cannot reconstruct the
-- original canonical bytes/signature; all legacy rows remain explicitly unknown.
ALTER TABLE functions_versions
 ADD COLUMN signed_manifest bytea,
 ADD COLUMN manifest_key_id text,
 ADD COLUMN manifest_signature bytea;
ALTER TABLE functions_versions ADD CONSTRAINT functions_vi010_known CHECK (
 (signed_manifest IS NULL AND manifest_key_id IS NULL AND manifest_signature IS NULL)
 OR coalesce(
  octet_length(signed_manifest) BETWEEN 1 AND 1048576
  AND octet_length(manifest_key_id) BETWEEN 1 AND 128
  AND octet_length(manifest_signature)=64
  AND convert_from(signed_manifest,'UTF8')::jsonb=manifest,
 false)
);

-- Identity is supplied only with a new version, never reconstructed/adopted by
-- updating a legacy row. Protect the signed object/JSON projection on known rows
-- without broadening historical unknown version-field mutation semantics.
CREATE FUNCTION functions_impl010_immutable_version_identity() RETURNS trigger
LANGUAGE plpgsql SET search_path=pg_catalog,public AS $$
BEGIN
 IF ROW(NEW.signed_manifest,NEW.manifest_key_id,NEW.manifest_signature)
    IS DISTINCT FROM ROW(OLD.signed_manifest,OLD.manifest_key_id,OLD.manifest_signature)
 OR (OLD.signed_manifest IS NOT NULL AND
     ROW(NEW.manifest,NEW.object_id) IS DISTINCT FROM ROW(OLD.manifest,OLD.object_id)) THEN
  RAISE EXCEPTION 'immutable signed version identity' USING ERRCODE='23514';
 END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER functions_impl010_version_identity BEFORE UPDATE ON functions_versions
 FOR EACH ROW EXECUTE FUNCTION functions_impl010_immutable_version_identity();
