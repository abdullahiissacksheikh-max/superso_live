-- Preserve historical rule rows. Duplicate defaults are ambiguous and require
-- explicit owner disposition before retrying; this migration never chooses or deletes one.
DO $$ BEGIN
 IF EXISTS (SELECT 1 FROM db_rules GROUP BY project_id, COALESCE(collection,'') HAVING COUNT(*) > 1) THEN
  RAISE EXCEPTION 'DATABASE_RULE_SCOPE_AMBIGUOUS: duplicate rule scopes require owner disposition';
 END IF;
 IF EXISTS (SELECT 1 FROM db_rules WHERE collection = '') THEN
  RAISE EXCEPTION 'DATABASE_RULE_SCOPE_AMBIGUOUS: empty collection scope requires owner disposition';
 END IF;
END $$;

ALTER TABLE db_rules ADD COLUMN scope_key TEXT GENERATED ALWAYS AS (COALESCE(collection,'')) STORED;
ALTER TABLE db_rules ADD CONSTRAINT db_rules_normalized_scope_unique UNIQUE (project_id,scope_key);
ALTER TABLE db_rules ADD CONSTRAINT db_rules_nonempty_collection CHECK (collection IS NULL OR collection <> '');
ALTER TABLE db_rules ADD COLUMN head_revision BIGINT NOT NULL DEFAULT 1;
ALTER TABLE db_rules ADD COLUMN live_rules JSONB;
ALTER TABLE db_rules ADD COLUMN live_revision INT;
ALTER TABLE db_rules ADD COLUMN is_deleted BOOLEAN NOT NULL DEFAULT FALSE;
UPDATE db_rules SET live_rules=rules,live_revision=version WHERE is_deployed=TRUE;

CREATE TABLE db_rule_revisions (
 project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
 scope_key TEXT NOT NULL,
 revision INT NOT NULL CHECK (revision > 0),
 rules JSONB NOT NULL,
 actor_id TEXT NOT NULL,
 source TEXT NOT NULL CHECK (source IN ('migration','save','rollback')),
 created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
 PRIMARY KEY(project_id,scope_key,revision)
);
CREATE TABLE db_rule_events (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
 project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
 scope_key TEXT NOT NULL,
 head_revision BIGINT NOT NULL,
 revision INT,
 event TEXT NOT NULL CHECK (event IN ('migration','save','deploy','delete','rollback')),
 actor_id TEXT NOT NULL,
 created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX db_rule_events_scope_history ON db_rule_events(project_id,scope_key,created_at DESC,id);
INSERT INTO db_rule_revisions(project_id,scope_key,revision,rules,actor_id,source,created_at)
 SELECT project_id,scope_key,version,rules,'migration:unknown','migration',updated_at FROM db_rules;
INSERT INTO db_rule_events(project_id,scope_key,head_revision,revision,event,actor_id,created_at)
 SELECT project_id,scope_key,head_revision,CASE WHEN is_deployed THEN version ELSE NULL END,'migration','migration:unknown',updated_at FROM db_rules;

-- No application path may rewrite history. Project deletion's FK cascade is
-- deliberately preserved; it is an independently authorized project lifecycle.
CREATE FUNCTION db_rule_history_immutable() RETURNS TRIGGER LANGUAGE plpgsql AS $$
BEGIN
 IF TG_OP='DELETE' AND pg_trigger_depth()>1 THEN RETURN OLD; END IF;
 RAISE EXCEPTION 'RULE_HISTORY_IMMUTABLE';
END $$;
CREATE TRIGGER db_rule_revisions_immutable BEFORE UPDATE OR DELETE ON db_rule_revisions FOR EACH ROW EXECUTE FUNCTION db_rule_history_immutable();
CREATE TRIGGER db_rule_events_immutable BEFORE UPDATE OR DELETE ON db_rule_events FOR EACH ROW EXECUTE FUNCTION db_rule_history_immutable();
