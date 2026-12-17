-- Destructive parent cleanup is distinct from an ordinary retained archive.
CREATE TABLE db_project_index_maintenance (
 project_id UUID PRIMARY KEY REFERENCES projects(id) ON DELETE CASCADE,
 receipt_id UUID NOT NULL UNIQUE,
 actor_id UUID NOT NULL,
 state TEXT NOT NULL CHECK(state IN ('cleaning','ready')),
 manifest JSONB NOT NULL,
 created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
 updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE FUNCTION superso_project_index_parent_guard() RETURNS TRIGGER LANGUAGE plpgsql AS $$
DECLARE receipt db_project_index_maintenance; artifact TEXT;
BEGIN
 PERFORM pg_advisory_xact_lock(hashtextextended('superso:project-graph:'||OLD.id::text,0));
 SELECT * INTO receipt FROM db_project_index_maintenance WHERE project_id=OLD.id;
 IF TG_OP='UPDATE' THEN
  IF receipt.project_id IS NOT NULL AND
   ((to_jsonb(NEW)->>'status') IS DISTINCT FROM 'archived' OR COALESCE((to_jsonb(NEW)->>'is_archived')::boolean,TRUE)=FALSE) THEN
   RAISE EXCEPTION 'PROJECT_INDEX_MAINTENANCE' USING ERRCODE='P0001';
  END IF;
  RETURN NEW;
 END IF;
 IF receipt.project_id IS NOT NULL AND receipt.state<>'ready' THEN
  RAISE EXCEPTION 'PROJECT_INDEX_MAINTENANCE' USING ERRCODE='P0001';
 END IF;
 IF EXISTS(SELECT 1 FROM db_indexes WHERE project_id=OLD.id AND
  (pg_index_name IS NOT NULL OR jsonb_array_length(physical_names)>0 OR physical_verified OR constraint_enforced OR (implementation_state<>'legacy_definition' AND state<>'deleted'))) OR
  EXISTS(SELECT 1 FROM db_index_jobs WHERE project_id=OLD.id AND state NOT IN ('completed','cancelled')) THEN
  RAISE EXCEPTION 'PROJECT_INDEX_CLEANUP_REQUIRED' USING ERRCODE='P0001';
 END IF;
 IF receipt.project_id IS NULL AND EXISTS(SELECT 1 FROM db_index_jobs WHERE project_id=OLD.id AND (jsonb_array_length(physical_names)>0 OR jsonb_array_length(previous_names)>0)) THEN
  RAISE EXCEPTION 'PROJECT_INDEX_CLEANUP_REQUIRED' USING ERRCODE='P0001';
 END IF;
 IF receipt.project_id IS NOT NULL THEN
  FOR artifact IN SELECT jsonb_array_elements_text(receipt.manifest->'artifacts') LOOP
   IF EXISTS(SELECT 1 FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace WHERE n.nspname=TG_TABLE_SCHEMA AND c.relname=artifact) THEN
    RAISE EXCEPTION 'PROJECT_INDEX_CLEANUP_REQUIRED' USING ERRCODE='P0001';
   END IF;
  END LOOP;
 END IF;
 RETURN OLD;
END $$;
CREATE TRIGGER projects_index_maintenance_guard BEFORE UPDATE OR DELETE ON projects FOR EACH ROW EXECUTE FUNCTION superso_project_index_parent_guard();

CREATE FUNCTION superso_project_index_mutation_guard() RETURNS TRIGGER LANGUAGE plpgsql AS $$
DECLARE pid UUID;
BEGIN
 IF TG_OP='DELETE' AND pg_trigger_depth()>1 THEN RETURN OLD; END IF;
 IF TG_OP='DELETE' THEN pid:=OLD.project_id; ELSE pid:=NEW.project_id; END IF;
 PERFORM version FROM db_collection_project_fences WHERE project_id=pid FOR SHARE;
 IF NOT FOUND THEN RAISE EXCEPTION 'COLLECTION_STATE_UNAVAILABLE' USING ERRCODE='40001'; END IF;
 IF EXISTS(SELECT 1 FROM db_project_index_maintenance WHERE project_id=pid) AND
  NOT EXISTS(SELECT 1 FROM db_project_index_maintenance m WHERE m.project_id=pid AND m.state='cleaning' AND m.receipt_id::text=current_setting('superso.project_index_maintenance',TRUE)) THEN
  RAISE EXCEPTION 'PROJECT_INDEX_MAINTENANCE' USING ERRCODE='P0001';
 END IF;
 IF TG_OP='DELETE' THEN RETURN OLD; ELSE RETURN NEW; END IF;
END $$;
CREATE TRIGGER db_indexes_project_maintenance BEFORE INSERT OR UPDATE OR DELETE ON db_indexes FOR EACH ROW EXECUTE FUNCTION superso_project_index_mutation_guard();
CREATE TRIGGER db_index_jobs_project_maintenance BEFORE INSERT OR UPDATE OR DELETE ON db_index_jobs FOR EACH ROW EXECUTE FUNCTION superso_project_index_mutation_guard();

CREATE OR REPLACE FUNCTION superso_assert_collection_active(pid UUID, collection_path TEXT) RETURNS VOID
LANGUAGE plpgsql VOLATILE AS $$
BEGIN
 PERFORM pg_advisory_xact_lock_shared(hashtextextended('superso:project-graph:'||pid::text,0));
 PERFORM version FROM db_collection_project_fences WHERE project_id=pid FOR SHARE;
 IF NOT FOUND THEN RAISE EXCEPTION 'COLLECTION_STATE_UNAVAILABLE' USING ERRCODE='40001'; END IF;
 IF EXISTS(SELECT 1 FROM db_project_index_maintenance WHERE project_id=pid) THEN
  RAISE EXCEPTION 'PROJECT_INDEX_MAINTENANCE' USING ERRCODE='P0001';
 END IF;
 IF superso_collection_tombstoned(pid,collection_path) THEN
  RAISE EXCEPTION 'COLLECTION_MANAGED_TOMBSTONE' USING ERRCODE='P0001';
 END IF;
END $$;
