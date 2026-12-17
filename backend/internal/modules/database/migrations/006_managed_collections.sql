-- Managed tombstones are distinct from historical metadata-only soft deletion.
-- Default values retain all existing collection/document behavior.
ALTER TABLE db_collections ADD COLUMN is_managed BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE db_collections ADD COLUMN managed_revision BIGINT NOT NULL DEFAULT 1 CHECK (managed_revision > 0);
ALTER TABLE db_collections ADD COLUMN managed_tombstone BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE db_collections ADD COLUMN managed_delete_root TEXT;
ALTER TABLE db_collections ADD CONSTRAINT db_collections_managed_tombstone_consistent
 CHECK ((managed_tombstone AND managed_delete_root IS NOT NULL) OR (NOT managed_tombstone AND managed_delete_root IS NULL));
CREATE INDEX db_collections_managed_tombstones ON db_collections(project_id) WHERE managed_tombstone;

-- A durable project tuple exists before any collection state. Row-version
-- locking prevents pinned RR/serializable writers from trusting stale snapshots,
-- including when collection metadata itself was created after their snapshot.
CREATE TABLE db_collection_project_fences (
 project_id UUID PRIMARY KEY REFERENCES projects(id) ON DELETE CASCADE,
 version BIGINT NOT NULL DEFAULT 1
);
INSERT INTO db_collection_project_fences(project_id) SELECT id FROM projects;
CREATE FUNCTION superso_collection_project_fence_init() RETURNS TRIGGER LANGUAGE plpgsql AS $$
BEGIN
 INSERT INTO db_collection_project_fences(project_id) VALUES(NEW.id);
 RETURN NEW;
END $$;
CREATE TRIGGER projects_collection_fence_init AFTER INSERT ON projects
 FOR EACH ROW EXECUTE FUNCTION superso_collection_project_fence_init();

CREATE FUNCTION superso_collection_tombstoned(pid UUID, collection_path TEXT) RETURNS BOOLEAN
LANGUAGE SQL STABLE AS $$
 SELECT EXISTS(SELECT 1 FROM db_collections c WHERE c.project_id=pid AND c.managed_tombstone
  AND (c.path=collection_path OR left(collection_path,length(c.path)+1)=c.path||'/'));
$$;

-- The lock order is graph -> project fence -> collection/document row.
-- FOR SHARE (not KEY SHARE) conflicts with version bumps and causes 40001
-- rather than returning a stale tuple at repeatable-read/serializable isolation.
CREATE FUNCTION superso_assert_collection_active(pid UUID, collection_path TEXT) RETURNS VOID
LANGUAGE plpgsql VOLATILE AS $$
BEGIN
 PERFORM pg_advisory_xact_lock_shared(hashtextextended('superso:project-graph:'||pid::text,0));
 PERFORM version FROM db_collection_project_fences WHERE project_id=pid FOR SHARE;
 IF NOT FOUND THEN
  RAISE EXCEPTION 'COLLECTION_STATE_UNAVAILABLE' USING ERRCODE='40001';
 END IF;
 IF superso_collection_tombstoned(pid,collection_path) THEN
  RAISE EXCEPTION 'COLLECTION_MANAGED_TOMBSTONE' USING ERRCODE='P0001';
 END IF;
END $$;

-- Final fence for every writer (including bulk/restore/TTL and implicit
-- metadata upsert). Shared locks permit ordinary writers concurrently.
CREATE FUNCTION superso_managed_collection_write_guard() RETURNS TRIGGER LANGUAGE plpgsql AS $$
DECLARE pid UUID; collection_path TEXT;
BEGIN
 IF TG_OP='DELETE' AND pg_trigger_depth()>1 THEN RETURN OLD; END IF;
 IF TG_TABLE_NAME='db_documents' THEN
  IF TG_OP='UPDATE' THEN
   -- No public API moves documents, but SQL must not move a retained document
   -- out of a tombstoned collection by checking only the new tuple.
   PERFORM superso_assert_collection_active(OLD.project_id,OLD.collection);
  END IF;
  IF TG_OP='DELETE' THEN pid:=OLD.project_id; collection_path:=OLD.collection;
  ELSE pid:=NEW.project_id; collection_path:=NEW.collection; END IF;
 ELSE
  IF TG_OP='UPDATE' THEN PERFORM superso_assert_collection_active(OLD.project_id,OLD.path); END IF;
  pid:=NEW.project_id; collection_path:=NEW.path;
 END IF;
 PERFORM superso_assert_collection_active(pid,collection_path);
 IF TG_OP='DELETE' THEN RETURN OLD; END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER db_documents_managed_guard BEFORE INSERT OR UPDATE OR DELETE ON db_documents
 FOR EACH ROW EXECUTE FUNCTION superso_managed_collection_write_guard();
CREATE TRIGGER db_collections_managed_guard BEFORE INSERT OR UPDATE OF path,name,parent_path,is_deleted ON db_collections
 FOR EACH ROW EXECUTE FUNCTION superso_managed_collection_write_guard();
