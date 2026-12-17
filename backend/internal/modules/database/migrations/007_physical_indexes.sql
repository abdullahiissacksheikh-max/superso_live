-- Historical catalog rows retain their former status for old query threshold
-- compatibility, but are explicitly unverified legacy definitions.
ALTER TABLE db_indexes ADD COLUMN revision BIGINT NOT NULL DEFAULT 1;
ALTER TABLE db_indexes ADD COLUMN state TEXT NOT NULL DEFAULT 'declared'
 CHECK (state IN ('declared','validating','queued','building','ready','failed','cancelled','deleting','deleted'));
ALTER TABLE db_indexes ADD COLUMN implementation_state TEXT NOT NULL DEFAULT 'legacy_definition'
 CHECK (implementation_state IN ('legacy_definition','managed_pending','managed'));
ALTER TABLE db_indexes ADD COLUMN definition_fingerprint TEXT NOT NULL DEFAULT '';
ALTER TABLE db_indexes ADD COLUMN generation INT NOT NULL DEFAULT 0;
ALTER TABLE db_indexes ADD COLUMN physical_verified BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE db_indexes ADD COLUMN constraint_enforced BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE db_indexes ADD COLUMN physical_names JSONB NOT NULL DEFAULT '[]';
ALTER TABLE db_indexes ADD COLUMN supported_query_signatures JSONB NOT NULL DEFAULT '[]';
ALTER TABLE db_indexes ADD COLUMN expire_after_seconds BIGINT CHECK (expire_after_seconds BETWEEN 0 AND 31536000);
ALTER TABLE db_indexes ADD COLUMN ttl JSONB;
CREATE UNIQUE INDEX db_indexes_managed_name_unique ON db_indexes(project_id,collection,name)
 WHERE implementation_state<>'legacy_definition' AND state<>'deleted';
CREATE UNIQUE INDEX db_indexes_managed_definition_unique ON db_indexes(project_id,collection,definition_fingerprint)
 WHERE implementation_state<>'legacy_definition' AND state<>'deleted';

CREATE TABLE db_index_jobs (
 id UUID PRIMARY KEY,
 project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
 operation_id UUID NOT NULL,
 index_id UUID NOT NULL REFERENCES db_indexes(id) ON DELETE CASCADE,
 action TEXT NOT NULL CHECK (action IN ('create','rebuild','delete')),
 state TEXT NOT NULL DEFAULT 'queued'
 CHECK (state IN ('queued','building','prepared','activated','completed','failed','cancelled','recovery_required')),
 source_revision BIGINT NOT NULL,
 generation INT NOT NULL,
 definition JSONB NOT NULL,
 physical_names JSONB NOT NULL DEFAULT '[]',
 previous_names JSONB NOT NULL DEFAULT '[]',
 lease_id UUID,
 lease_until TIMESTAMPTZ,
 failure_code TEXT,
 last_heartbeat TIMESTAMPTZ,
 created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
 updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
 UNIQUE(project_id,operation_id,index_id)
);
CREATE UNIQUE INDEX db_index_jobs_one_active_resource ON db_index_jobs(project_id,index_id) WHERE state IN ('queued','building','prepared','activated','recovery_required');
CREATE INDEX db_index_jobs_claim ON db_index_jobs(project_id,state,lease_until);

-- Canonical UTC/offset timestamps only, so expression behavior does not depend
-- on session TimeZone/DateStyle. Invalid/mixed data safely produces NULL.
CREATE FUNCTION superso_index_timestamp(value TEXT) RETURNS TIMESTAMPTZ
LANGUAGE plpgsql IMMUTABLE STRICT AS $$
BEGIN
 IF value !~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(\.[0-9]+)?(Z|[+-][0-9]{2}:[0-9]{2})$' THEN RETURN NULL; END IF;
 BEGIN RETURN value::timestamptz; EXCEPTION WHEN OTHERS THEN RETURN NULL; END;
END $$;
CREATE FUNCTION superso_index_values_valid(document JSONB, fields JSONB) RETURNS BOOLEAN
LANGUAGE plpgsql IMMUTABLE AS $$
DECLARE definition JSONB; value JSONB; text_value TEXT; kind TEXT;
BEGIN
 FOR definition IN SELECT * FROM jsonb_array_elements(fields) LOOP
  value:=document #> string_to_array(definition->>'field','.');
  IF value IS NULL OR value='null'::jsonb THEN CONTINUE; END IF;
  text_value:=document #>> string_to_array(definition->>'field','.');
  kind:=definition->>'type';
  IF kind='string' AND jsonb_typeof(value)<>'string' THEN RETURN FALSE;
  ELSIF kind='number' AND (jsonb_typeof(value) NOT IN ('number','string') OR text_value !~ '^-?[0-9]+(\.[0-9]+)?$') THEN RETURN FALSE;
  ELSIF kind='boolean' AND jsonb_typeof(value)<>'boolean' THEN RETURN FALSE;
  ELSIF kind='timestamp' AND (jsonb_typeof(value)<>'string' OR superso_index_timestamp(text_value) IS NULL) THEN RETURN FALSE;
  ELSIF kind NOT IN ('string','number','boolean','timestamp') THEN RETURN FALSE;
  END IF;
 END LOOP;
 RETURN TRUE;
END $$;
CREATE FUNCTION superso_unique_index_values_guard() RETURNS TRIGGER LANGUAGE plpgsql AS $$
DECLARE definition JSONB;
BEGIN
 FOR definition IN SELECT fields FROM db_indexes WHERE project_id=NEW.project_id
  AND collection=NEW.collection AND index_type='unique' AND constraint_enforced LOOP
  IF NOT superso_index_values_valid(NEW.data,definition) THEN
   RAISE EXCEPTION 'INDEX_VALUE_INVALID' USING ERRCODE='P0001';
  END IF;
 END LOOP;
 RETURN NEW;
END $$;
CREATE TRIGGER db_documents_unique_index_values_guard BEFORE INSERT OR UPDATE OF data,project_id,collection ON db_documents
 FOR EACH ROW EXECUTE FUNCTION superso_unique_index_values_guard();

CREATE FUNCTION superso_managed_index_ready_guard() RETURNS TRIGGER LANGUAGE plpgsql AS $$
BEGIN
 IF NEW.implementation_state<>'legacy_definition' AND NEW.status='ready'
  AND (NOT NEW.physical_verified OR NEW.state<>'ready') THEN
  RAISE EXCEPTION 'INDEX_PREPARATION_REQUIRED' USING ERRCODE='P0001';
 END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER db_indexes_ready_guard BEFORE INSERT OR UPDATE ON db_indexes
 FOR EACH ROW EXECUTE FUNCTION superso_managed_index_ready_guard();

CREATE TABLE db_index_ttl_budgets (
 project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
 minute TIMESTAMPTZ NOT NULL,
 used INT NOT NULL CHECK (used BETWEEN 0 AND 100),
 PRIMARY KEY(project_id,minute)
);

CREATE TABLE db_document_realtime_outbox (
 id UUID PRIMARY KEY,
 project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
 document_id UUID NOT NULL REFERENCES db_documents(id) ON DELETE CASCADE,
 collection TEXT NOT NULL,
 doc_key TEXT NOT NULL,
 version BIGINT NOT NULL,
 event_type TEXT NOT NULL,
 payload JSONB NOT NULL,
 lease_id UUID,
 lease_until TIMESTAMPTZ,
 attempts INT NOT NULL DEFAULT 0,
 last_error_code TEXT,
 created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
 delivered_at TIMESTAMPTZ,
 UNIQUE(project_id,document_id,version,event_type)
);
CREATE INDEX db_document_realtime_outbox_pending ON db_document_realtime_outbox(created_at,id) WHERE delivered_at IS NULL;
