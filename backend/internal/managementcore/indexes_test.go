package managementcore

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
	"superso.io/core/internal/management"
	"superso.io/core/internal/modules/database/repository"
	"superso.io/core/internal/modules/database/service"
)

// Captures Core's authenticated delegation context through the real coordinator
// port. Authorization callback is synthetic; no real grant/HTTP journey implied.
type indexContextCapture struct {
	*Adapter
	Captured context.Context
}

func (a *indexContextCapture) Plan(context.Context, *sql.Tx, uuid.UUID, json.RawMessage) ([]management.Command, error) {
	return []management.Command{}, nil
}
func (a *indexContextCapture) Validate(ctx context.Context, _ *sql.Tx, _ uuid.UUID, _ []management.Command) (map[string]any, error) {
	a.Captured = ctx
	return map[string]any{}, nil
}
func indexActorContext(t *testing.T, db *database.DB, a *Adapter, p, owner uuid.UUID, scopes []string) context.Context {
	t.Helper()
	capture := &indexContextCapture{Adapter: a}
	s := management.New(db, capture, func(context.Context, management.Actor) error { return nil })
	actor := management.Actor{ProjectID: p, ActorID: owner, GrantID: uuid.New(), Scopes: append([]string{"configuration.plan"}, scopes...), ExpiresAt: time.Now().Add(time.Hour)}
	if _, e := s.Plan(context.Background(), actor, management.PlanInput{BaseRevision: "0", Configuration: json.RawMessage(`{}`)}, "index-port-fixture"); e != nil {
		t.Fatal(e)
	}
	if capture.Captured == nil {
		t.Fatal("missing authenticated context")
	}
	return capture.Captured
}
func indexAdapterFixture(t *testing.T) (*database.DB, uuid.UUID, uuid.UUID, uuid.UUID, *service.DatabaseServices, *Adapter, *IndexAdapter, context.Context) {
	t.Helper()
	db, p, owner, col, svcs, a := coreFixture(t)
	coordinator := management.New(db, a, nil)
	idx, e := NewIndexAdapter(svcs.Index, repository.NewIndexRepository(db), coordinator)
	if e != nil {
		t.Fatal(e)
	}
	idx.Service.SetPreparationAuthorizer(func(_ context.Context, project, op uuid.UUID) error {
		if project != p || op == uuid.Nil {
			return fmt.Errorf("fixture authorization rejected")
		}
		return nil
	})
	idx.Service.SetTTLDeleter(svcs.Document.(service.TransactionalDocumentService).DeleteExpiredTx)
	ctx := indexActorContext(t, db, a, p, owner, []string{"configuration.apply", "indexes.write", "resources.delete"})
	return db, p, owner, col, svcs, a, idx, ctx
}
func idxTx(t *testing.T, db *database.DB, fn func(*sql.Tx) error) error {
	t.Helper()
	tx, e := db.BeginTx(context.Background(), nil)
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback()
	if e = fn(tx); e != nil {
		return e
	}
	return tx.Commit()
}
func TestPGIndexAdapterPhysicalLifecycleAndTTLOnlyActivation(t *testing.T) {
	db, p, _, col, _, _, a, ctx := indexAdapterFixture(t)
	run := func(c management.Command) ([]management.Step, error) {
		op := uuid.New()
		var staged []management.Step
		e := idxTx(t, db, func(tx *sql.Tx) error {
			var e error
			staged, e = a.StageTx(ctx, tx, p, op, []management.Command{c})
			return e
		})
		if e != nil {
			return nil, e
		}
		if e = a.Prepare(ctx, p, op); e != nil {
			return nil, e
		}
		var result []management.Step
		e = idxTx(t, db, func(tx *sql.Tx) error {
			var e error
			result, e = a.ActivateTx(ctx, tx, p, op, []management.Command{c}, staged)
			return e
		})
		if e != nil {
			return nil, e
		}
		if e = a.Retire(ctx, p, op); e != nil {
			return nil, e
		}
		return result, nil
	}
	create := func(kind, name, fields, extra string) (uuid.UUID, string) {
		t.Helper()
		raw := fmt.Sprintf(`{"collection_id":%q,"name":%q,"index_type":%q,"fields":%s%s}`, col.String(), name, kind, fields, extra)
		steps, e := run(management.Command{ID: name, Method: "POST", Route: "/database/indexes", Spec: json.RawMessage(raw)})
		if e != nil || len(steps) != 1 {
			t.Fatalf("create %s %+v %v", kind, steps, e)
		}
		return uuid.MustParse(steps[0].ResourceID), steps[0].Revision
	}
	id, rev := create("single_field", "by_title", `[{"field":"title","type":"string","order":"ASC"}]`, "")
	for _, tc := range []struct{ kind, fields string }{{"composite", `[{"field":"title","type":"string","order":"asc"},{"field":"count","type":"number","order":"desc"}]`}, {"unique", `[{"field":"serial","type":"string","order":"asc"}]`}, {"text", `[{"field":"body","type":"string"}]`}} {
		create(tc.kind, "by_"+tc.kind, tc.fields, "")
	}
	tx, e := db.Begin()
	if e != nil {
		t.Fatal(e)
	}
	view, e := a.Status(ctx, tx, p, id)
	tx.Rollback()
	if e != nil || !view.PhysicalVerified || view.Generation != "1" || view.LastHeartbeat == nil {
		t.Fatalf("physical status %+v %v", view, e)
	}
	raw, _ := json.Marshal(view)
	for _, internal := range []string{"sxi_", "physical_names", "pg_index_name", "lease_id", "CREATE INDEX"} {
		if strings.Contains(string(raw), internal) {
			t.Fatalf("unsafe public metadata %s", internal)
		}
	}
	previewTx, e := db.Begin()
	if e != nil {
		t.Fatal(e)
	}
	impact, e := a.PreviewTx(ctx, previewTx, p, uuid.New(), []management.Command{{ID: "preview_rebuild", Method: "POST", Route: "/database/indexes/" + id.String() + "/rebuild", ExpectedRevision: rev, Spec: json.RawMessage(`{"expected_generation":"1"}`)}})
	previewTx.Rollback()
	if e != nil || len(impact["resources_before"].([]IndexView)) != 1 {
		t.Fatalf("missing safe before metadata %+v %v", impact, e)
	}
	impactRaw, _ := json.Marshal(impact)
	if strings.Contains(string(impactRaw), "sxi_") {
		t.Fatal("preview exposed physical SQL name")
	}
	if _, e = run(management.Command{ID: "stale", Method: "POST", Route: "/database/indexes/" + id.String() + "/rebuild", ExpectedRevision: "999", Spec: json.RawMessage(`{"expected_generation":"1"}`)}); e == nil {
		t.Fatal("stale CAS accepted")
	}
	rebuilt, e := run(management.Command{ID: "rebuild", Method: "POST", Route: "/database/indexes/" + id.String() + "/rebuild", ExpectedRevision: rev, Spec: json.RawMessage(`{"expected_generation":"1"}`)})
	if e != nil {
		t.Fatal(e)
	}
	rev = rebuilt[0].Revision
	ttl, ttlRev := create("ttl", "by_expiry", `[{"field":"expiry","type":"timestamp"}]`, `,"expire_after_seconds":0`)
	tx, e = db.Begin()
	if e != nil {
		t.Fatal(e)
	}
	ttlView, e := a.GetTx(ctx, tx, p, ttl)
	tx.Rollback()
	if e != nil || ttlView.TTL == nil || ttlView.TTL.State != "paused" || ttlView.TTL.ActivationCutoff != nil {
		t.Fatalf("TTL not paused %+v %v", ttlView, e)
	}
	ttlOp := management.Command{ID: "activate_ttl", Method: "PATCH", Route: "/database/indexes/" + ttl.String() + "/ttl", ExpectedRevision: ttlRev, Spec: json.RawMessage(`{"state":"active","grace_seconds":86400}`)}
	result, e := run(ttlOp)
	if e != nil {
		t.Fatalf("TTL-only phase must not require DDL job: %v", e)
	}
	tx, e = db.Begin()
	if e != nil {
		t.Fatal(e)
	}
	ttlView, e = a.GetTx(ctx, tx, p, ttl)
	tx.Rollback()
	if e != nil || ttlView.TTL.State != "active" || ttlView.TTL.ActivationCutoff == nil || ttlView.Revision != result[0].Revision {
		t.Fatalf("TTL not installed %+v %v", ttlView, e)
	}
	deleted, e := run(management.Command{ID: "delete", Method: "DELETE", Route: "/database/indexes/" + id.String(), ExpectedRevision: rev, Spec: json.RawMessage(`{}`)})
	if e != nil || len(deleted) != 1 {
		t.Fatal("retirement failed", e)
	}
	tx, e = db.Begin()
	if e != nil {
		t.Fatal(e)
	}
	view, e = a.GetTx(ctx, tx, p, id)
	tx.Rollback()
	if e != nil || view.State != "deleted" || view.PhysicalVerified {
		t.Fatalf("deleted still active %+v %v", view, e)
	}
}
func TestPGIndexAdapterSchemaPaginationAndBoundaries(t *testing.T) {
	db, p, owner, col, _, core, a, ctx := indexAdapterFixture(t)
	spec := fmt.Sprintf(`{"collection_id":%q,"name":"valid","index_type":"single_field","fields":[{"field":"a","type":"string","order":"asc"}]}`, col.String())
	for _, tc := range []struct{ name, raw string }{{"valid", spec}, {"foreign", strings.Replace(spec, col.String(), uuid.NewString(), 1)}, {"physical-state", strings.TrimSuffix(spec, "}") + `,"physical_verified":true}`}, {"generation", strings.TrimSuffix(spec, "}") + `,"generation":"1"}`}, {"sql-name", strings.TrimSuffix(spec, "}") + `,"physical_names":["unsafe"]}`}, {"active-ttl", fmt.Sprintf(`{"collection_id":%q,"name":"ttl","index_type":"ttl","fields":[{"field":"expiry","type":"timestamp"}],"expire_after_seconds":0,"ttl":{"state":"active","grace_seconds":86400}}`, col.String())}} {
		t.Run(tc.name, func(t *testing.T) {
			tx, e := db.Begin()
			if e != nil {
				t.Fatal(e)
			}
			defer tx.Rollback()
			v, e := a.ValidateTx(ctx, tx, p, json.RawMessage(tc.raw))
			if e != nil {
				t.Fatal(e)
			}
			if v.Valid != (tc.name == "valid") {
				t.Fatalf("validation %+v", v)
			}
		})
	}
	if e := idxTx(t, db, func(tx *sql.Tx) error {
		_, e := a.StageTx(context.Background(), tx, p, uuid.New(), []management.Command{{ID: "no-auth", Method: "POST", Route: "/database/indexes", Spec: json.RawMessage(spec)}})
		return e
	}); e == nil {
		t.Fatal("absent actor accepted")
	}
	noScope := indexActorContext(t, db, core, p, owner, nil)
	if e := idxTx(t, db, func(tx *sql.Tx) error {
		_, e := a.StageTx(noScope, tx, p, uuid.New(), []management.Command{{ID: "no-scope", Method: "POST", Route: "/database/indexes", Spec: json.RawMessage(spec)}})
		return e
	}); e == nil {
		t.Fatal("absent write scopes accepted")
	}
	// Plan-only authority can preview under a savepoint, never stage persistently.
	if e := idxTx(t, db, func(tx *sql.Tx) error {
		impact, e := a.PreviewTx(noScope, tx, p, uuid.New(), []management.Command{{ID: "preview", Method: "POST", Route: "/database/indexes", Spec: json.RawMessage(spec)}})
		if e != nil {
			return e
		}
		if impact["candidate_ids_are_preview_only"] != true {
			return fmt.Errorf("preview mislabeled")
		}
		var count int
		if e = tx.QueryRow(`SELECT (SELECT count(*) FROM db_indexes WHERE project_id=$1)+(SELECT count(*) FROM db_index_jobs WHERE project_id=$1)`, p).Scan(&count); e != nil {
			return e
		}
		if count != 0 {
			return fmt.Errorf("preview persisted %d rows", count)
		}
		v, e := a.ValidateTx(noScope, tx, p, json.RawMessage(spec))
		if e != nil {
			return e
		}
		if !v.Valid {
			return fmt.Errorf("read validation required apply scope")
		}
		return nil
	}); e != nil {
		t.Fatal(e)
	}
	if e := idxTx(t, db, func(tx *sql.Tx) error {
		_, previewErr := a.PreviewTx(noScope, tx, p, uuid.New(), []management.Command{{ID: "first", Method: "POST", Route: "/database/indexes", Spec: json.RawMessage(spec)}, {ID: "duplicate", Method: "POST", Route: "/database/indexes", Spec: json.RawMessage(spec)}})
		if previewErr == nil {
			return fmt.Errorf("duplicate preview accepted")
		}
		var count int
		if e := tx.QueryRow(`SELECT (SELECT count(*) FROM db_indexes WHERE project_id=$1)+(SELECT count(*) FROM db_index_jobs WHERE project_id=$1)`, p).Scan(&count); e != nil {
			return e
		}
		if count != 0 {
			return fmt.Errorf("failed preview retained rows")
		}
		return nil
	}); e != nil {
		t.Fatal(e)
	}
	if e := idxTx(t, db, func(tx *sql.Tx) error {
		_, e := a.StageTx(ctx, tx, p, uuid.New(), []management.Command{{ID: "staged", Method: "POST", Route: "/database/indexes", Spec: json.RawMessage(spec)}})
		return e
	}); e != nil {
		t.Fatal(e)
	}
	// Additional definitions are fixture metadata only: pagination does not claim
	// these legacy rows are physically installed.
	if _, e := db.Exec(`INSERT INTO db_indexes(project_id,collection,name,index_type,fields)VALUES($1,'notes','legacy','single_field','[{"field":"b","type":"string","order":"asc"}]')`, p); e != nil {
		t.Fatal(e)
	}
	tx, e := db.Begin()
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback()
	page, rev, e := a.ListTx(ctx, tx, p, url.Values{"limit": {"1"}})
	if e != nil {
		t.Fatal(e)
	}
	m := page.(map[string]any)
	cursor, ok := m["next_cursor"].(string)
	if !ok || cursor == "" || m["project_revision"] != rev {
		t.Fatalf("bad wire page %+v", m)
	}
	second, _, e := a.ListTx(ctx, tx, p, url.Values{"limit": {"1"}, "cursor": {cursor}})
	if e != nil {
		t.Fatal(e)
	}
	last := second.(map[string]any)
	if last["next_cursor"] != nil {
		t.Fatalf("terminal cursor must be null %+v", last)
	}
	for _, q := range []url.Values{{"limit": {"1"}, "cursor": {cursor + "x"}}, {"limit": {"1"}, "cursor": {cursor}, "state": {"queued"}}, {"limit": {"101"}}, {"state": {"error"}}, {"limit": {"1", "2"}}} {
		if _, _, e = a.ListTx(ctx, tx, p, q); e == nil {
			t.Fatalf("invalid query accepted %+v", q)
		}
	}
	if _, _, e = a.ListTx(ctx, tx, uuid.New(), url.Values{"limit": {"1"}, "cursor": {cursor}}); e == nil {
		t.Fatal("cross-project cursor accepted")
	}
	if _, e = a.GetTx(ctx, tx, uuid.New(), m["items"].([]IndexView)[0].ID); e == nil {
		t.Fatal("cross-project resource accepted")
	}
	if _, e = tx.Exec(`UPDATE management_project_heads SET revision=1 WHERE project_id=$1`, p); e != nil {
		t.Fatal(e)
	}
	if _, _, e = a.ListTx(ctx, tx, p, url.Values{"limit": {"1"}, "cursor": {cursor}}); e == nil {
		t.Fatal("drifted cursor accepted")
	}
}

func TestIndexPublicErrorCodesNeverExposeRawStorageMessages(t *testing.T) {
	if safeIndexCode("SQL sxi_private physical build failure") != "INDEX_BUILD_FAILED" {
		t.Fatal("raw storage message escaped")
	}
	if safeIndexCode("INDEX_PHYSICAL_INVALID") != "INDEX_PHYSICAL_INVALID" {
		t.Fatal("safe error code lost")
	}
}
