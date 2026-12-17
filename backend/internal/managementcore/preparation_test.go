package managementcore

import (
	"context"
	"database/sql"
	"encoding/json"
	"strconv"
	"testing"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
	"superso.io/core/internal/management"
	"superso.io/core/internal/modules/database/repository"
)

func preparedFixture(t *testing.T) (*database.DB, uuid.UUID, *PreparedCoreAdapter, context.Context) {
	t.Helper()
	db, p, owner, _, _, core, idx, _ := indexAdapterFixture(t)
	core.Indexes = idx
	ctx := indexActorContext(t, db, core, p, owner, []string{"configuration.apply", "indexes.write", "resources.delete", "collections.write", "rules.write", "rules.deploy"})
	a, e := NewPreparedAdapter(core)
	if e != nil {
		t.Fatal(e)
	}
	return db, p, a, ctx
}
func newPreparedCommands(p uuid.UUID, path string) []management.Command {
	spec, _ := json.Marshal(map[string]any{"collection_id": repository.ManagedCollectionID(p, path), "name": "by_title", "index_type": "single_field", "fields": []map[string]string{{"field": "title", "type": "string", "order": "ASC"}}})
	collection, _ := json.Marshal(collectionSpec{Path: path})
	return []management.Command{{ID: "collection", Method: "POST", Route: "/database/collections", Spec: collection, ExpectedRevision: "0", RequiredScopes: []string{"collections.write", "rules.write", "rules.deploy"}}, {ID: "index", Method: "POST", Route: "/database/indexes", Spec: spec, ExpectedRevision: "0", Dependencies: []string{"collection"}, RequiredScopes: []string{"indexes.write"}}}
}
func countPrepared(t *testing.T, db *database.DB, q string, args ...any) int {
	t.Helper()
	var n int
	if e := db.QueryRow(q, args...).Scan(&n); e != nil {
		t.Fatal(e)
	}
	return n
}
func TestPGPreparedCoreNewCollectionIndexHasNoEarlyMetadata(t *testing.T) {
	db, p, a, ctx := preparedFixture(t)
	commands := newPreparedCommands(p, "planned_notes")
	op := uuid.New()
	var staged, activated, final []management.Step
	if !a.RequiresPreparation(commands) || a.RequiresPreparation(commands[:1]) {
		t.Fatal("wrong preparation predicate")
	}
	before := countPrepared(t, db, `SELECT version FROM db_collection_project_fences WHERE project_id=$1`, p)
	e := idxTx(t, db, func(tx *sql.Tx) error { var e error; staged, e = a.Stage(ctx, tx, p, op, commands); return e })
	if e != nil {
		t.Fatal(e)
	}
	if len(staged) != 1 || staged[0].ID != "index" || staged[0].State != "staged" {
		t.Fatalf("wrong staged steps %+v", staged)
	}
	if countPrepared(t, db, `SELECT count(*) FROM db_collections WHERE project_id=$1 AND path='planned_notes'`, p) != 0 || countPrepared(t, db, `SELECT count(*) FROM db_rules WHERE project_id=$1 AND collection='planned_notes'`, p) != 0 {
		t.Fatal("staging published collection/rules")
	}
	if countPrepared(t, db, `SELECT version FROM db_collection_project_fences WHERE project_id=$1`, p) != before {
		t.Fatal("preview generation persisted")
	}
	if countPrepared(t, db, `SELECT count(*) FROM db_index_jobs WHERE project_id=$1 AND operation_id=$2`, p, op) != 1 {
		t.Fatal("missing durable job")
	}
	if e = a.Prepare(ctx, p, op); e != nil {
		t.Fatal(e)
	}
	if countPrepared(t, db, `SELECT count(*) FROM db_collections WHERE project_id=$1 AND path='planned_notes'`, p) != 0 {
		t.Fatal("preparation published collection")
	}
	e = idxTx(t, db, func(tx *sql.Tx) error {
		var e error
		activated, e = a.Activate(ctx, tx, p, op, commands, staged)
		return e
	})
	if e != nil {
		t.Fatal(e)
	}
	if len(activated) != 2 || activated[0].ID != "collection" || activated[1].ID != "index" {
		t.Fatalf("wrong ordered activation %+v", activated)
	}
	if countPrepared(t, db, `SELECT count(*) FROM db_collections WHERE project_id=$1 AND path='planned_notes' AND is_managed AND NOT is_deleted`, p) != 1 {
		t.Fatal("collection not activated")
	}
	live, e := a.RulesRepo.GetLive(ctx, p, func() *string { s := "planned_notes"; return &s }())
	if e != nil || live.Rules.Read != false {
		t.Fatal("authoritative deny initialization lost")
	}
	if e = a.Retire(ctx, p, op); e != nil {
		t.Fatal(e)
	}
	e = idxTx(t, db, func(tx *sql.Tx) error {
		var e error
		final, e = a.Finalize(ctx, tx, p, op, commands, activated)
		return e
	})
	if e != nil || len(final) != 2 {
		t.Fatalf("finalize %+v %v", final, e)
	}
}
func TestPGPreparedCoreDeleteFinalRevisionAndRetirementFence(t *testing.T) {
	db, p, a, ctx := preparedFixture(t)
	commands := newPreparedCommands(p, "delete_notes")
	op := uuid.New()
	var staged, steps []management.Step
	runStage := func(cs []management.Command) {
		t.Helper()
		if e := idxTx(t, db, func(tx *sql.Tx) error { var e error; staged, e = a.Stage(ctx, tx, p, op, cs); return e }); e != nil {
			t.Fatal(e)
		}
	}
	activate := func(cs []management.Command) {
		t.Helper()
		if e := a.Prepare(ctx, p, op); e != nil {
			t.Fatal(e)
		}
		if e := idxTx(t, db, func(tx *sql.Tx) error { var e error; steps, e = a.Activate(ctx, tx, p, op, cs, staged); return e }); e != nil {
			t.Fatal(e)
		}
	}
	runStage(commands)
	activate(commands)
	if e := a.Retire(ctx, p, op); e != nil {
		t.Fatal(e)
	}
	index := steps[1]
	op = uuid.New()
	commands = []management.Command{{ID: "delete", Method: "DELETE", Route: "/database/indexes/" + index.ResourceID, ExpectedRevision: index.Revision, Spec: json.RawMessage(`{}`), RequiredScopes: []string{"indexes.write", "resources.delete"}}}
	runStage(commands)
	activate(commands)
	if e := idxTx(t, db, func(tx *sql.Tx) error { _, e := a.Finalize(ctx, tx, p, op, commands, steps); return e }); e == nil {
		t.Fatal("finalized before retirement")
	}
	if e := a.Retire(ctx, p, op); e != nil {
		t.Fatal(e)
	}
	if e := idxTx(t, db, func(tx *sql.Tx) error {
		final, e := a.Finalize(ctx, tx, p, op, commands, steps)
		if e != nil {
			return e
		}
		old, _ := strconv.Atoi(steps[0].Revision)
		fresh, _ := strconv.Atoi(final[0].Revision)
		if fresh != old+1 {
			t.Fatalf("retirement revision stale %+v %+v", steps, final)
		}
		return nil
	}); e != nil {
		t.Fatal(e)
	}
}
func TestPGPreparedCoreActivationFailureRollsBackMetadata(t *testing.T) {
	db, p, a, ctx := preparedFixture(t)
	commands := newPreparedCommands(p, "rollback_notes")
	op := uuid.New()
	var staged []management.Step
	if e := idxTx(t, db, func(tx *sql.Tx) error { var e error; staged, e = a.Stage(ctx, tx, p, op, commands); return e }); e != nil {
		t.Fatal(e)
	}
	if e := a.Prepare(ctx, p, op); e != nil {
		t.Fatal(e)
	}
	staged[0].ResourceID = uuid.NewString()
	if e := idxTx(t, db, func(tx *sql.Tx) error { _, e := a.Activate(ctx, tx, p, op, commands, staged); return e }); e == nil {
		t.Fatal("unbound activation accepted")
	}
	if countPrepared(t, db, `SELECT count(*) FROM db_collections WHERE project_id=$1 AND path='rollback_notes'`, p) != 0 || countPrepared(t, db, `SELECT count(*) FROM db_rules WHERE project_id=$1 AND collection='rollback_notes'`, p) != 0 {
		t.Fatal("failed activation published metadata")
	}
	if e := a.Abort(ctx, p, op); e != nil {
		t.Fatal(e)
	}
	if countPrepared(t, db, `SELECT count(*) FROM db_indexes WHERE project_id=$1 AND state='cancelled' AND generation=0`, p) != 1 {
		t.Fatal("cancelled catalog residual not retained")
	}
}
func TestPGPreparedCorePublicNormalizationStaysStrictAndCollisionFails(t *testing.T) {
	db, p, a, ctx := preparedFixture(t)
	commands := newPreparedCommands(p, "collision_notes")
	op := uuid.New()
	if e := idxTx(t, db, func(tx *sql.Tx) error { _, _, e := a.Indexes.normalize(ctx, tx, p, commands[1].Spec); return e }); e == nil {
		t.Fatal("public normalization accepted absent collection")
	}
	if e := idxTx(t, db, func(tx *sql.Tx) error { _, e := a.Adapter.Apply(ctx, tx, p, commands[0]); return e }); e != nil {
		t.Fatal(e)
	}
	if e := idxTx(t, db, func(tx *sql.Tx) error { _, e := a.Stage(ctx, tx, p, op, commands); return e }); e == nil {
		t.Fatal("existing path collision accepted")
	}
	if countPrepared(t, db, `SELECT count(*) FROM db_index_jobs WHERE project_id=$1 AND operation_id=$2`, p, op) != 0 {
		t.Fatal("failed stage persisted jobs")
	}
}

func TestPGPreparedCoreMixedValidationPlanOnlyHasNoEffects(t *testing.T) {
	db, p, a, _ := preparedFixture(t)
	var owner uuid.UUID
	if e := db.QueryRow(`SELECT developer_id FROM projects WHERE id=$1`, p).Scan(&owner); e != nil {
		t.Fatal(e)
	}
	ctx := indexActorContext(t, db, a.Adapter, p, owner, []string{"configuration.plan"})
	commands := newPreparedCommands(p, "preview_only_notes")
	if e := idxTx(t, db, func(tx *sql.Tx) error {
		impact, e := a.Validate(ctx, tx, p, commands)
		if e != nil {
			return e
		}
		if _, ok := impact["index_changes"]; !ok {
			t.Fatal("missing index impact")
		}
		return nil
	}); e != nil {
		t.Fatal(e)
	}
	for _, q := range []string{`SELECT count(*) FROM db_collections WHERE project_id=$1 AND path='preview_only_notes'`, `SELECT count(*) FROM db_rules WHERE project_id=$1 AND collection='preview_only_notes'`, `SELECT count(*) FROM db_index_jobs WHERE project_id=$1`, `SELECT count(*) FROM db_indexes WHERE project_id=$1`} {
		if countPrepared(t, db, q, p) != 0 {
			t.Fatal("preview persisted state")
		}
	}
	if e := idxTx(t, db, func(tx *sql.Tx) error { _, e := a.Stage(ctx, tx, p, uuid.New(), commands); return e }); e == nil {
		t.Fatal("plan-only authorization staged mutation")
	}
}

func TestPGPreparedCoreCancelledCatalogRequiresExplicitReuse(t *testing.T) {
	db, p, a, ctx := preparedFixture(t)
	commands := newPreparedCommands(p, "recovery_notes")
	op := uuid.New()
	var staged []management.Step
	if e := idxTx(t, db, func(tx *sql.Tx) error { var e error; staged, e = a.Stage(ctx, tx, p, op, commands); return e }); e != nil {
		t.Fatal(e)
	}
	if e := a.Abort(ctx, p, op); e != nil {
		t.Fatal(e)
	}
	if e := idxTx(t, db, func(tx *sql.Tx) error { _, e := a.Stage(ctx, tx, p, uuid.New(), commands); return e }); e == nil {
		t.Fatal("cancelled index definition reservation silently reused")
	}
	// Native ports can reuse the exact logical cancelled index through an explicit
	// new operation and frozen rebuild command. Actual owner recovery approval and
	// residual/project fencing remain coordinator acceptance, not this fixture.
	commands[1] = management.Command{ID: "index-recovery", Method: "POST", Route: "/database/indexes/" + staged[0].ResourceID + "/rebuild", ExpectedRevision: staged[0].Revision, Spec: json.RawMessage(`{"expected_generation":"0"}`), RequiredScopes: []string{"indexes.write"}, Dependencies: []string{"collection"}}
	op = uuid.New()
	if e := idxTx(t, db, func(tx *sql.Tx) error { var e error; staged, e = a.Stage(ctx, tx, p, op, commands); return e }); e != nil {
		t.Fatal(e)
	}
	if e := a.Prepare(ctx, p, op); e != nil {
		t.Fatal(e)
	}
	var activated []management.Step
	if e := idxTx(t, db, func(tx *sql.Tx) error {
		var e error
		activated, e = a.Activate(ctx, tx, p, op, commands, staged)
		return e
	}); e != nil {
		t.Fatal(e)
	}
	if e := a.Retire(ctx, p, op); e != nil {
		t.Fatal(e)
	}
	if e := idxTx(t, db, func(tx *sql.Tx) error { _, e := a.Finalize(ctx, tx, p, op, commands, activated); return e }); e != nil {
		t.Fatal(e)
	}
}
func TestPGPreparedCoreNestedNewCollectionBinding(t *testing.T) {
	db, p, a, ctx := preparedFixture(t)
	commands := newPreparedCommands(p, "parents/document/children")
	parent := repository.ManagedCollectionID(p, "parents")
	childSpec, _ := json.Marshal(collectionSpec{Path: "parents/document/children", ParentID: &parent})
	commands[0].Spec = childSpec
	commands[0].Dependencies = []string{"parent"}
	commands = append([]management.Command{{ID: "parent", Method: "POST", Route: "/database/collections", Spec: json.RawMessage(`{"path":"parents"}`), ExpectedRevision: "0", RequiredScopes: []string{"collections.write", "rules.write", "rules.deploy"}}}, commands...)
	op := uuid.New()
	var staged, activated []management.Step
	if e := idxTx(t, db, func(tx *sql.Tx) error { var e error; staged, e = a.Stage(ctx, tx, p, op, commands); return e }); e != nil {
		t.Fatal(e)
	}
	if countPrepared(t, db, `SELECT count(*) FROM db_collections WHERE project_id=$1 AND path IN ('parents','parents/document/children')`, p) != 0 {
		t.Fatal("nested preview persisted metadata")
	}
	if e := a.Prepare(ctx, p, op); e != nil {
		t.Fatal(e)
	}
	if e := idxTx(t, db, func(tx *sql.Tx) error {
		var e error
		activated, e = a.Activate(ctx, tx, p, op, commands, staged)
		return e
	}); e != nil {
		t.Fatal(e)
	}
	if len(activated) != 3 || activated[0].ResourceID != parent.String() {
		t.Fatalf("wrong nested result %+v", activated)
	}
	if countPrepared(t, db, `SELECT count(*) FROM db_collections WHERE project_id=$1 AND path='parents/document/children' AND parent_path='parents/document'`, p) != 1 {
		t.Fatal("parent document path changed")
	}
	if e := a.Retire(ctx, p, op); e != nil {
		t.Fatal(e)
	}
}
