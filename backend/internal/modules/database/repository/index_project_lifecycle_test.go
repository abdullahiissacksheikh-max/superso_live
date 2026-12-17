package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"superso.io/core/internal/authz"
	dbErrors "superso.io/core/internal/modules/database/errors"
	dbmigrations "superso.io/core/internal/modules/database/migrations"
	"testing"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
	"superso.io/core/internal/modules/database/model"
)

// These are characterization tests of the current parent-FK boundary. Passing
// documents retained artifacts; it is not acceptance of project physical cleanup.
func projectLifecyclePhysicalFixture(t *testing.T) (*database.DB, uuid.UUID, uuid.UUID, *model.Index) {
	t.Helper()
	db, p, r := legacyIndexPG(t)
	owner := uuid.New()
	if _, err := db.Exec(`CREATE TABLE fixture_accounts(id UUID PRIMARY KEY); ALTER TABLE projects ADD COLUMN developer_id UUID REFERENCES fixture_accounts(id) ON DELETE CASCADE; ALTER TABLE projects ADD COLUMN status TEXT NOT NULL DEFAULT 'active'; ALTER TABLE projects ADD COLUMN is_archived BOOLEAN NOT NULL DEFAULT FALSE`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO fixture_accounts(id)VALUES($1)`, owner); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE projects SET developer_id=$1`, owner); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if _, err := NewCollectionRepository(db).Upsert(ctx, p, "lifecycle_notes", "lifecycle_notes", nil); err != nil {
		t.Fatal(err)
	}
	definition := &model.Index{ID: uuid.New(), ProjectID: p, Collection: "lifecycle_notes", Name: "unique_serial", IndexType: model.IndexTypeUnique, Fields: []model.IndexField{{Field: "serial", Type: "string", Order: "asc"}}}
	op := uuid.New()
	zero := int64(0)
	if err := r.inIndexTx(ctx, p, func(tx *sql.Tx) error { _, err := r.EnqueueTx(ctx, tx, p, op, definition, &zero, "create"); return err }); err != nil {
		t.Fatal(err)
	}
	authorize := func(context.Context, uuid.UUID, uuid.UUID) error { return nil }
	if err := r.Prepare(ctx, p, op, authorize); err != nil {
		t.Fatal(err)
	}
	if err := r.inIndexTx(ctx, p, func(tx *sql.Tx) error { return r.ActivateTx(ctx, tx, p, op, authorize) }); err != nil {
		t.Fatal(err)
	}
	if err := r.Retire(ctx, p, op); err != nil {
		t.Fatal(err)
	}
	idx, err := r.Get(ctx, p, definition.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !idx.PhysicalVerified || !idx.ConstraintEnforced || len(idx.PhysicalNames) == 0 {
		t.Fatal("native fixture is not physically enforcing")
	}
	assertProjectLifecycleArtifacts(t, db, idx)
	return db, p, owner, idx
}
func assertProjectLifecycleArtifacts(t *testing.T, db *database.DB, idx *model.Index) {
	t.Helper()
	for _, name := range idx.PhysicalNames {
		var ready bool
		if err := db.QueryRow(`SELECT EXISTS(SELECT 1 FROM pg_index i JOIN pg_class c ON c.oid=i.indexrelid JOIN pg_namespace n ON n.oid=c.relnamespace WHERE n.nspname=current_schema() AND c.relname=$1 AND i.indisvalid AND i.indisready)`, name).Scan(&ready); err != nil || !ready {
			t.Fatalf("expected retained native artifact: %v", err)
		}
	}
}
func TestIndexProjectArchivePreservesPhysicalDefinitions(t *testing.T) {
	db, p, _, idx := projectLifecyclePhysicalFixture(t)
	if _, err := db.Exec(`UPDATE projects SET status='archived',is_archived=TRUE WHERE id=$1`, p); err != nil {
		t.Fatal(err)
	}
	assertProjectLifecycleArtifacts(t, db, idx)
	current, err := NewIndexRepository(db).Get(context.Background(), p, idx.ID)
	if err != nil || current.Revision != idx.Revision || !current.PhysicalVerified {
		t.Fatal("archive changed retained definition", err)
	}
	// Ordinary restore is currently an unconditional owner-scoped project update;
	// no durable deletion-maintenance state is supplied by the native index layer.
	if _, err = db.Exec(`UPDATE projects SET status='active',is_archived=FALSE WHERE id=$1`, p); err != nil {
		t.Fatal(err)
	}
	assertProjectLifecycleArtifacts(t, db, idx)
}
func TestIndexProjectDeletionCharacterizesRetainedPhysicalArtifacts(t *testing.T) {
	for _, accountCascade := range []bool{false, true} {
		name := "project_fk"
		if accountCascade {
			name = "account_to_project_fk"
		}
		t.Run(name, func(t *testing.T) {
			db, p, owner, idx := projectLifecyclePhysicalFixture(t)
			query := `DELETE FROM projects WHERE id=$1`
			id := p
			if accountCascade {
				query = `DELETE FROM fixture_accounts WHERE id=$1`
				id = owner
			}
			if _, err := db.Exec(query, id); err != nil {
				t.Fatal(err)
			}
			var projects, definitions, jobs int
			if err := db.QueryRow(`SELECT (SELECT count(*) FROM projects WHERE id=$1),(SELECT count(*) FROM db_indexes WHERE project_id=$1),(SELECT count(*) FROM db_index_jobs WHERE project_id=$1)`, p).Scan(&projects, &definitions, &jobs); err != nil {
				t.Fatal(err)
			}
			if projects != 0 || definitions != 0 || jobs != 0 {
				t.Fatal("fixture FK cascade did not remove parent and catalog")
			}
			assertProjectLifecycleArtifacts(t, db, idx)
			t.Log("QUALIFIED GAP: parent cascade removed project/catalog/jobs but native physical indexes remain on shared db_documents")
		})
	}
}

// A ready resource can be retired through existing native ports before parent
// deletion. This does not supply a durable project deletion/restore fence.
func TestIndexProjectNativeRetirementBeforeParentDeleteRemovesArtifacts(t *testing.T) {
	db, p, _, idx := projectLifecyclePhysicalFixture(t)
	r := NewIndexRepository(db).(*indexRepository)
	ctx := context.Background()
	op := uuid.New()
	expected := idx.Revision
	authorize := func(context.Context, uuid.UUID, uuid.UUID) error { return nil }
	if err := r.inIndexTx(ctx, p, func(tx *sql.Tx) error { _, err := r.EnqueueTx(ctx, tx, p, op, idx, &expected, "delete"); return err }); err != nil {
		t.Fatal(err)
	}
	if err := r.Prepare(ctx, p, op, authorize); err != nil {
		t.Fatal(err)
	}
	if err := r.inIndexTx(ctx, p, func(tx *sql.Tx) error { return r.ActivateTx(ctx, tx, p, op, authorize) }); err != nil {
		t.Fatal(err)
	}
	if err := r.Retire(ctx, p, op); err != nil {
		t.Fatal(err)
	}
	for _, name := range idx.PhysicalNames {
		var exists bool
		if err := db.QueryRow(`SELECT EXISTS(SELECT 1 FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace WHERE n.nspname=current_schema() AND c.relname=$1)`, name).Scan(&exists); err != nil || exists {
			t.Fatalf("native retirement retained artifact: %v", err)
		}
	}
	if _, err := db.Exec(`DELETE FROM projects WHERE id=$1`, p); err != nil {
		t.Fatal(err)
	}
}

// All preceding characterization cases deliberately stop at database007. These
// new cases qualify database008 without rewriting that historical gap evidence.
func parentMaintenanceFixture(t *testing.T) (*database.DB, uuid.UUID, uuid.UUID, *model.Index, *indexRepository) {
	t.Helper()
	db, p, owner, idx := projectLifecyclePhysicalFixture(t)
	for _, m := range dbmigrations.All {
		if m.Name == "database_008_project_index_maintenance" {
			if _, e := db.Exec(m.SQL); e != nil {
				t.Fatal(e)
			}
		}
	}
	if _, e := db.Exec(`UPDATE projects SET status='archived',is_archived=TRUE WHERE id=$1`, p); e != nil {
		t.Fatal(e)
	}
	if _, e := db.Exec(`CREATE TABLE maintenance_audit(project_id UUID,actor_id UUID,receipt_id UUID,event TEXT)`); e != nil {
		t.Fatal(e)
	}
	return db, p, owner, idx, NewIndexRepository(db).(*indexRepository)
}
func parentMaintenanceRecorder(failStarted, failCompleted *bool) IndexMaintenanceAudit {
	return func(ctx context.Context, tx *sql.Tx, p, actor, receipt uuid.UUID, event string) error {
		if (*failStarted && event == "project.index_cleanup_started") || (*failCompleted && event == "project.index_cleanup_completed") {
			return errors.New("synthetic maintenance audit failure")
		}
		_, e := tx.ExecContext(ctx, `INSERT INTO maintenance_audit VALUES($1,$2,$3,$4)`, p, actor, receipt, event)
		return e
	}
}
func parentMaintenanceContext(owner uuid.UUID) context.Context {
	return authz.WithMutationDetails(context.Background(), owner.String(), "projects.delete", "")
}
func TestIndexParentMaintenanceBlocksCascadeBeforeCleanup(t *testing.T) {
	db, p, owner, idx, _ := parentMaintenanceFixture(t)
	for _, step := range []struct {
		sql string
		id  uuid.UUID
	}{{`DELETE FROM projects WHERE id=$1`, p}, {`DELETE FROM fixture_accounts WHERE id=$1`, owner}} {
		if _, e := db.Exec(step.sql, step.id); e == nil {
			t.Fatal("unqualified cascade succeeded")
		}
	}
	assertProjectLifecycleArtifacts(t, db, idx)
}
func TestIndexParentMaintenanceRequiresOwnerAndDurableAudit(t *testing.T) {
	db, p, owner, idx, r := parentMaintenanceFixture(t)
	if e := r.CleanupProjectIndexes(parentMaintenanceContext(owner), p); e == nil {
		t.Fatal("missing audit callback accepted")
	}
	started, completed := true, false
	r.SetProjectMaintenanceAudit(parentMaintenanceRecorder(&started, &completed))
	if e := r.CleanupProjectIndexes(authz.WithMutationDetails(context.Background(), owner.String(), "indexes.rename", ""), p); !errors.Is(e, dbErrors.ErrAccessDenied) {
		t.Fatal("ordinary owner mutation context authorized destructive cleanup")
	}

	if e := r.CleanupProjectIndexes(parentMaintenanceContext(uuid.New()), p); e == nil {
		t.Fatal("foreign owner accepted")
	}
	if e := r.CleanupProjectIndexes(parentMaintenanceContext(owner), p); e == nil {
		t.Fatal("initial audit failure accepted")
	}
	var n int
	if e := db.QueryRow(`SELECT count(*) FROM db_project_index_maintenance`).Scan(&n); e != nil || n != 0 {
		t.Fatal("receipt survived failed initial audit", e)
	}
	assertProjectLifecycleArtifacts(t, db, idx)
}
func TestIndexParentMaintenanceBusyRetryAndReadyCascade(t *testing.T) {
	db, p, owner, idx, r := parentMaintenanceFixture(t)
	ctx := parentMaintenanceContext(owner)
	started, completed := false, false
	r.SetProjectMaintenanceAudit(parentMaintenanceRecorder(&started, &completed))
	var job uuid.UUID
	if e := db.QueryRow(`SELECT id FROM db_index_jobs WHERE project_id=$1`, p).Scan(&job); e != nil {
		t.Fatal(e)
	}
	conn, e := db.Conn(ctx)
	if e != nil {
		t.Fatal(e)
	}
	defer conn.Close()
	key := "superso:index-job:" + job.String()
	if _, e = conn.ExecContext(ctx, `SELECT pg_advisory_lock(hashtextextended($1,0))`, key); e != nil {
		t.Fatal(e)
	}
	if e = r.CleanupProjectIndexes(ctx, p); e == nil {
		t.Fatal("busy native job was ignored")
	}
	var state string
	if e = db.QueryRow(`SELECT state FROM db_project_index_maintenance WHERE project_id=$1`, p).Scan(&state); e != nil || state != "cleaning" {
		t.Fatal("missing durable cleaning receipt", e)
	}
	assertProjectLifecycleArtifacts(t, db, idx)
	for _, q := range []string{`UPDATE projects SET status='active',is_archived=FALSE WHERE id=$1`, `DELETE FROM projects WHERE id=$1`, `UPDATE db_indexes SET name='blocked' WHERE project_id=$1`, `UPDATE db_index_jobs SET state='cancelled' WHERE project_id=$1`} {
		if _, e = db.Exec(q, p); e == nil {
			t.Fatal("maintenance guard bypassed")
		}
	}
	if _, e = db.Exec(`DELETE FROM fixture_accounts WHERE id=$1`, owner); e == nil {
		t.Fatal("account cascade bypassed maintenance")
	}
	if _, e = conn.ExecContext(ctx, `SELECT pg_advisory_unlock(hashtextextended($1,0))`, key); e != nil {
		t.Fatal(e)
	}
	if e = r.CleanupProjectIndexes(ctx, p); e != nil {
		t.Fatal(e)
	}
	if e = r.CleanupProjectIndexes(ctx, p); e != nil {
		t.Fatal("ready retry failed", e)
	}
	current, e := r.Get(ctx, p, idx.ID)
	if e != nil || current.State != "deleted" || current.PhysicalVerified || current.Revision != idx.Revision+1 {
		t.Fatal("retirement metadata not atomic", e)
	}
	var n int
	if e = db.QueryRow(`SELECT count(*) FROM maintenance_audit WHERE project_id=$1 AND actor_id=$2`, p, owner).Scan(&n); e != nil || n != 2 {
		t.Fatal("untruthful/nonidempotent maintenance audit", e)
	}
	if _, e = db.Exec(`UPDATE projects SET status='active',is_archived=FALSE WHERE id=$1`, p); e == nil {
		t.Fatal("ready receipt allowed revival")
	}
	if _, e = db.Exec(`DELETE FROM fixture_accounts WHERE id=$1`, owner); e != nil {
		t.Fatal("qualified account cascade failed", e)
	}
}
func TestIndexParentMaintenanceCompletionRollbackRetainsRetryReceipt(t *testing.T) {
	db, p, owner, idx, r := parentMaintenanceFixture(t)
	ctx := parentMaintenanceContext(owner)
	started, completed := false, true
	r.SetProjectMaintenanceAudit(parentMaintenanceRecorder(&started, &completed))
	if e := r.CleanupProjectIndexes(ctx, p); e == nil {
		t.Fatal("completion audit failure accepted")
	}
	current, e := r.Get(ctx, p, idx.ID)
	if e != nil || current.Revision != idx.Revision || current.State != "ready" {
		t.Fatal("completion SQL escaped rollback", e)
	}
	var state string
	if e = db.QueryRow(`SELECT state FROM db_project_index_maintenance WHERE project_id=$1`, p).Scan(&state); e != nil || state != "cleaning" {
		t.Fatal("completion lost retry receipt", e)
	}
	if _, e = db.Exec(`DELETE FROM projects WHERE id=$1`, p); e == nil {
		t.Fatal("incomplete cleanup released parent")
	}
	if _, e = db.Exec(`UPDATE projects SET status='active',is_archived=FALSE WHERE id=$1`, p); e == nil {
		t.Fatal("post-DDL incomplete cleanup released restore")
	}
	completed = false
	if e = r.CleanupProjectIndexes(ctx, p); e != nil {
		t.Fatal("missing-artifact cleanup retry failed", e)
	}
	if _, e = db.Exec(`DELETE FROM projects WHERE id=$1`, p); e != nil {
		t.Fatal("ready parent delete failed", e)
	}
}
func TestIndexParentMaintenanceUnknownLegacyArtifactFailsClosed(t *testing.T) {
	db, p, owner, idx, r := parentMaintenanceFixture(t)
	ctx := parentMaintenanceContext(owner)
	if _, e := db.Exec(`INSERT INTO db_indexes(project_id,collection,name,index_type,fields,pg_index_name)VALUES($1,'lifecycle_notes','unknown_legacy','single_field','[{"field":"value","order":"asc"}]','unverified_old_name')`, p); e != nil {
		t.Fatal(e)
	}
	started, completed := false, false
	r.SetProjectMaintenanceAudit(parentMaintenanceRecorder(&started, &completed))
	if e := r.CleanupProjectIndexes(ctx, p); e == nil {
		t.Fatal("unknown legacy SQL artifact accepted")
	}
	assertProjectLifecycleArtifacts(t, db, idx)

	var count int
	if e := db.QueryRow(`SELECT count(*) FROM db_project_index_maintenance WHERE project_id=$1`, p).Scan(&count); e != nil || count != 0 {
		t.Fatal("unsupported preflight installed destructive receipt", e)
	}
	if _, e := db.Exec(`UPDATE projects SET status='active',is_archived=FALSE WHERE id=$1`, p); e != nil {
		t.Fatal("rejected no-DDL attempt blocked restore", e)
	}
	if _, e := db.Exec(`DELETE FROM projects WHERE id=$1`, p); e == nil {
		t.Fatal("unknown artifact passed parent deletion guard")
	}

}

func TestIndexParentMaintenanceRetiresPreparedAndHistoricalGenerations(t *testing.T) {
	db, p, owner, idx, r := parentMaintenanceFixture(t)
	ctx := parentMaintenanceContext(owner)
	authorize := func(context.Context, uuid.UUID, uuid.UUID) error { return nil }
	// Finish one rebuild, then prepare another without activation. The parent
	// manifest must cover historical, current and candidate names exactly.
	for iteration := 0; iteration < 2; iteration++ {
		current, e := r.Get(ctx, p, idx.ID)
		if e != nil {
			t.Fatal(e)
		}
		op := uuid.New()
		expected := current.Revision
		if e = r.inIndexTx(ctx, p, func(tx *sql.Tx) error { _, e := r.EnqueueTx(ctx, tx, p, op, current, &expected, "rebuild"); return e }); e != nil {
			t.Fatal(e)
		}
		if e = r.Prepare(ctx, p, op, authorize); e != nil {
			t.Fatal(e)
		}
		if iteration == 0 {
			if e = r.inIndexTx(ctx, p, func(tx *sql.Tx) error { return r.ActivateTx(ctx, tx, p, op, authorize) }); e != nil {
				t.Fatal(e)
			}
			if e = r.Retire(ctx, p, op); e != nil {
				t.Fatal(e)
			}
		}
	}
	composite := &model.Index{ID: uuid.New(), ProjectID: p, Collection: "lifecycle_notes", Name: "mixed_composite", IndexType: model.IndexTypeComposite, Fields: []model.IndexField{{Field: "title", Type: "string", Order: "asc"}, {Field: "number", Type: "number", Order: "desc"}}}
	op := uuid.New()
	zero := int64(0)
	if e := r.inIndexTx(ctx, p, func(tx *sql.Tx) error { _, e := r.EnqueueTx(ctx, tx, p, op, composite, &zero, "create"); return e }); e != nil {
		t.Fatal(e)
	}
	if e := r.Prepare(ctx, p, op, authorize); e != nil {
		t.Fatal(e)
	}
	if e := r.inIndexTx(ctx, p, func(tx *sql.Tx) error { return r.ActivateTx(ctx, tx, p, op, authorize) }); e != nil {
		t.Fatal(e)
	}
	if e := r.Retire(ctx, p, op); e != nil {
		t.Fatal(e)
	}
	fresh, e := r.Get(ctx, p, composite.ID)
	if e != nil || len(fresh.PhysicalNames) != 2 {
		t.Fatal("fixture did not build two composite artifacts", e)
	}
	started, completed := false, false
	r.SetProjectMaintenanceAudit(parentMaintenanceRecorder(&started, &completed))
	if _, e = db.Exec(`CREATE INDEX fixture_unrelated_document_index ON db_documents(doc_id)`); e != nil {
		t.Fatal(e)
	}
	if e = r.CleanupProjectIndexes(ctx, p); e != nil {
		t.Fatal(e)
	}
	var receipt maintenanceManifest
	var raw []byte
	if e = db.QueryRow(`SELECT manifest FROM db_project_index_maintenance WHERE project_id=$1`, p).Scan(&raw); e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(raw, &receipt); e != nil {
		t.Fatal(e)
	}
	if len(receipt.Artifacts) < 5 {
		t.Fatal("manifest omitted historical/current/candidate artifacts")
	}
	for _, name := range receipt.Artifacts {
		var exists bool
		if e = db.QueryRow(`SELECT to_regclass(quote_ident(current_schema())||'.'||quote_ident($1)) IS NOT NULL`, name).Scan(&exists); e != nil || exists {
			t.Fatal("exact maintenance artifact retained", e)
		}
	}
	var unrelated bool
	if e = db.QueryRow(`SELECT to_regclass(quote_ident(current_schema())||'.fixture_unrelated_document_index') IS NOT NULL`).Scan(&unrelated); e != nil || !unrelated {
		t.Fatal("unrelated artifact removed", e)
	}
	if _, e = db.Exec(`DELETE FROM projects WHERE id=$1`, p); e != nil {
		t.Fatal(e)
	}
}

func TestIndexParentMaintenanceNonphysicalProjectsKeepRestoreSemantics(t *testing.T) {
	for _, legacy := range []bool{false, true} {
		name := "empty"
		if legacy {
			name = "legacy_definition_only"
		}
		t.Run(name, func(t *testing.T) {
			db, p, r := legacyIndexPG(t)
			owner := uuid.New()
			if _, e := db.Exec(`ALTER TABLE projects ADD COLUMN developer_id UUID; ALTER TABLE projects ADD COLUMN status TEXT NOT NULL DEFAULT 'archived'; ALTER TABLE projects ADD COLUMN is_archived BOOLEAN NOT NULL DEFAULT TRUE; CREATE TABLE maintenance_audit(project_id UUID,actor_id UUID,receipt_id UUID,event TEXT)`); e != nil {
				t.Fatal(e)
			}
			if _, e := db.Exec(`UPDATE projects SET developer_id=$1`, owner); e != nil {
				t.Fatal(e)
			}
			for _, m := range dbmigrations.All {
				if m.Name == "database_008_project_index_maintenance" {
					if _, e := db.Exec(m.SQL); e != nil {
						t.Fatal(e)
					}
				}
			}
			if legacy {
				if _, e := r.Create(context.Background(), legacyIndexDefinition(p)); e != nil {
					t.Fatal(e)
				}
			}
			var beforeFence, afterFence int64
			var beforeParent, afterParent string
			if e := db.QueryRow(`SELECT f.version,p.xmin::text FROM projects p JOIN db_collection_project_fences f ON f.project_id=p.id WHERE p.id=$1`, p).Scan(&beforeFence, &beforeParent); e != nil {
				t.Fatal(e)
			}
			// No callback is needed when there is no destructive physical operation.
			if e := r.CleanupProjectIndexes(parentMaintenanceContext(owner), p); e != nil {
				t.Fatal(e)
			}
			called := false
			r.SetProjectMaintenanceAudit(func(context.Context, *sql.Tx, uuid.UUID, uuid.UUID, uuid.UUID, string) error {
				called = true
				return errors.New("unexpected physical cleanup audit")
			})
			if e := r.CleanupProjectIndexes(parentMaintenanceContext(owner), p); e != nil || called {
				t.Fatal("nonphysical cleanup entered audit", e)
			}
			if e := db.QueryRow(`SELECT f.version,p.xmin::text FROM projects p JOIN db_collection_project_fences f ON f.project_id=p.id WHERE p.id=$1`, p).Scan(&afterFence, &afterParent); e != nil {
				t.Fatal(e)
			}
			if beforeFence != afterFence || beforeParent != afterParent {
				t.Fatal("nonphysical cleanup advanced a durable fence")
			}
			var receipts int
			if e := db.QueryRow(`SELECT count(*) FROM db_project_index_maintenance WHERE project_id=$1`, p).Scan(&receipts); e != nil || receipts != 0 {
				t.Fatal("nonphysical cleanup installed receipt", e)
			}
			if _, e := db.Exec(`UPDATE projects SET status='active',is_archived=FALSE WHERE id=$1`, p); e != nil {
				t.Fatal("nonphysical cleanup blocked normal restore", e)
			}
		})
	}
}
func TestIndexParentMaintenanceMalformedBindingRejectedBeforeIntent(t *testing.T) {
	db, p, owner, idx, r := parentMaintenanceFixture(t)
	if _, e := db.Exec(`UPDATE db_indexes SET physical_names='["unbound_artifact"]' WHERE project_id=$1`, p); e != nil {
		t.Fatal(e)
	}
	started, completed := false, false
	r.SetProjectMaintenanceAudit(parentMaintenanceRecorder(&started, &completed))
	if e := r.CleanupProjectIndexes(parentMaintenanceContext(owner), p); e == nil {
		t.Fatal("unbound artifact accepted")
	}
	assertProjectLifecycleArtifacts(t, db, idx)
	var receipts, audits int
	if e := db.QueryRow(`SELECT (SELECT count(*) FROM db_project_index_maintenance),(SELECT count(*) FROM maintenance_audit)`).Scan(&receipts, &audits); e != nil || receipts != 0 || audits != 0 {
		t.Fatal("rejected binding committed physical intent", e)
	}
	if _, e := db.Exec(`UPDATE projects SET status='active',is_archived=FALSE WHERE id=$1`, p); e != nil {
		t.Fatal("rejected binding blocked restore", e)
	}
	if _, e := db.Exec(`DELETE FROM projects WHERE id=$1`, p); e == nil {
		t.Fatal("unbound artifact passed deletion guard")
	}
}
