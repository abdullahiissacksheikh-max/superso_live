-- A durable locator survives a failed commit after the object store accepted bytes.
-- Keep credentials in the original configuration, allowing key rotation.
CREATE TABLE storage_upload_intents (
    session_id uuid PRIMARY KEY REFERENCES storage_uploads(id) ON DELETE RESTRICT,
    project_id uuid NOT NULL,
    provider text NOT NULL,
    retry_at timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY(project_id,provider) REFERENCES storage_provider_configs(project_id,provider) ON DELETE RESTRICT
);
CREATE INDEX storage_upload_intents_retry ON storage_upload_intents(retry_at);
CREATE FUNCTION storage_guard_destination() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF (OLD.config->>'bucket', OLD.config->>'endpoint', OLD.config->>'region', OLD.config->>'base_path')
    IS DISTINCT FROM
    (NEW.config->>'bucket', NEW.config->>'endpoint', NEW.config->>'region', NEW.config->>'base_path')
    AND (EXISTS (SELECT 1 FROM storage_upload_intents WHERE project_id=OLD.project_id AND provider=OLD.provider)
    OR EXISTS (SELECT 1 FROM storage_files WHERE project_id=OLD.project_id AND provider=OLD.provider AND NOT is_deleted))
 THEN RAISE EXCEPTION 'storage destination still has objects or pending cleanup';
 END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER storage_destination BEFORE UPDATE OF config ON storage_provider_configs
 FOR EACH ROW WHEN (OLD.provider IN ('local','s3')) EXECUTE FUNCTION storage_guard_destination();
