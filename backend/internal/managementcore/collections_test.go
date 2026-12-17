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
	"superso.io/core/internal/management"
	"superso.io/core/internal/modules/database/repository"
)

// The explicit test dispatcher exercises helpers before main/adapter dispatch
// integration; it is not evidence that the public route has been wired.
type collectionTestDispatcher struct{ *Adapter }

func (a collectionTestDispatcher) Apply(ctx context.Context, tx *sql.Tx, p uuid.UUID, c management.Command) (management.Step, error) {
	if strings.HasPrefix(c.Route, "/database/collections") {
		return a.applyCollection(ctx, tx, p, c)
	}
	return a.Adapter.Apply(ctx, tx, p, c)
}
func (a collectionTestDispatcher) Validate(ctx context.Context, tx *sql.Tx, p uuid.UUID, cs []management.Command) (map[string]any, error) {
	if e := management.LockProject(ctx, tx, p); e != nil {
		return nil, e
	}
	if _, e := tx.ExecContext(ctx, "SAVEPOINT collection_test_preview"); e != nil {
		return nil, e
	}
	for _, c := range cs {
		if _, e := a.Apply(ctx, tx, p, c); e != nil {
			tx.ExecContext(ctx, "ROLLBACK TO SAVEPOINT collection_test_preview")
			tx.ExecContext(ctx, "RELEASE SAVEPOINT collection_test_preview")
			return nil, e
		}
	}
	if _, e := tx.ExecContext(ctx, "ROLLBACK TO SAVEPOINT collection_test_preview"); e != nil {
		return nil, e
	}
	if _, e := tx.ExecContext(ctx, "RELEASE SAVEPOINT collection_test_preview"); e != nil {
		return nil, e
	}
	return map[string]any{}, nil
}
func TestPGCollectionManagementLifecycleAndCAS(t *testing.T) {
	db, p, owner, _, svcs, a := coreFixture(t)
	ctx := context.Background()
	s := management.New(db, collectionTestDispatcher{a}, func(context.Context, management.Actor) error { return nil })
	var e error
	a.Collections, e = NewCollectionAdapter(svcs.Collection, repository.NewCollectionRepository(db), s)
	if e != nil {
		t.Fatal(e)
	}
	actor := management.Actor{ProjectID: p, ActorID: owner, GrantID: uuid.New(), ExpiresAt: time.Now().Add(time.Hour), Scopes: []string{"configuration.read", "configuration.plan", "configuration.apply", "operations.read", "collections.write", "collections.read", "resources.delete"}}
	base := 0
	run := func(c management.Command) (*management.Operation, error) {
		plan, e := s.Plan(ctx, actor, management.PlanInput{Commands: []management.Command{c}, BaseRevision: fmt.Sprint(base)}, "collection-test")
		if e != nil {
			return nil, e
		}
		approval, e := s.ConfirmOwner(ctx, owner, p, plan.ID, plan.Digest, fmt.Sprint(base), "collection-test")
		if e != nil {
			return nil, e
		}
		op, e := s.Apply(ctx, actor, plan.ID, approval.ID, uuid.New(), fmt.Sprint(base), "collection-test")
		if e != nil {
			return nil, e
		}
		if _, e = s.RunOnce(ctx); e != nil {
			return nil, e
		}
		got, e := s.GetOperation(ctx, actor, op.ID)
		if e == nil && got.State == "succeeded" {
			base++
		}
		return got, e
	}
	op, e := run(management.Command{Method: "POST", Route: "/database/collections", Spec: json.RawMessage(`{"path":"alpha"}`)})
	if e != nil || op.State != "succeeded" {
		t.Fatalf("create %+v %v", op, e)
	}
	id := op.Steps[0].ResourceID
	// A protected role-source reference must block destructive management plans.
	if _, e = db.Exec(`INSERT INTO project_policies(project_id,name,expression)VALUES($1,'users.read','{"role":{"collection":"alpha","field":"role","in":["admin"]}}')`, p); e != nil {
		t.Fatal(e)
	}
	if _, e = run(management.Command{Method: "DELETE", Route: "/database/collections/" + id, ExpectedRevision: op.Steps[0].Revision, Spec: json.RawMessage(`{"mode":"soft_delete","confirmation_name":"alpha"}`)}); e == nil {
		t.Fatal("role-source dependency deletion accepted")
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	c, err := a.collectionByID(ctx, tx, p, uuid.MustParse(id))
	if err != nil {
		t.Fatal(err)
	}
	v, err := a.collectionDTO(ctx, tx, p, c)
	tx.Rollback()
	if err != nil || len(v.RoleSources) != 1 || v.RoleSources[0] != "policy:users.read" {
		t.Fatalf("missing role dependency %+v %v", v, err)
	}
	if _, e = db.Exec(`DELETE FROM project_policies WHERE project_id=$1 AND name='users.read'`, p); e != nil {
		t.Fatal(e)
	}
	rev := op.Steps[0].Revision
	allowed, e := svcs.Rules.Allow(ctx, p, "alpha", "read", "user", nil)
	if e != nil || allowed {
		t.Fatalf("create not deny-live %v %v", allowed, e)
	}
	if _, e = db.Exec(`INSERT INTO db_documents(project_id,collection,doc_id,path,data)VALUES($1,'alpha','retained','alpha/retained','{}')`, p); e != nil {
		t.Fatal(e)
	}
	child, e := run(management.Command{Method: "POST", Route: "/database/collections", Spec: json.RawMessage(`{"path":"alpha/document/child","parent_id":"` + id + `"}`)})
	if e != nil || child.State != "succeeded" {
		t.Fatalf("nested provision %+v %v", child, e)
	}
	impactTx, e := db.BeginTx(ctx, nil)
	if e != nil {
		t.Fatal(e)
	}
	impact, e := a.collectionImpact(ctx, impactTx, p, management.Command{Method: "DELETE", Route: "/database/collections/" + id})
	impactTx.Rollback()
	if e != nil || len(impact["affected_collections"].([]collectionView)) != 2 || impact["retained_documents"].(int64) != 1 || impact["documents_deleted"] != false || impact["confirmation_names"].([]string)[0] != "alpha" {
		t.Fatalf("incomplete destructive impact %+v %v", impact, e)
	}
	if _, e = run(management.Command{Method: "DELETE", Route: "/database/collections/" + id, ExpectedRevision: "999", Spec: json.RawMessage(`{"mode":"soft_delete","confirmation_name":"alpha"}`)}); e == nil {
		t.Fatal("stale deletion accepted")
	}
	op, e = run(management.Command{Method: "DELETE", Route: "/database/collections/" + id, ExpectedRevision: rev, Spec: json.RawMessage(`{"mode":"soft_delete","confirmation_name":"alpha"}`)})
	if e != nil || op.State != "succeeded" {
		t.Fatalf("delete %+v %v", op, e)
	}
	rev = op.Steps[0].Revision
	if e = svcs.Collection.(interface {
		Guard(context.Context, uuid.UUID, string) error
	}).Guard(ctx, p, "alpha"); e == nil {
		t.Fatal("tombstone not enforced")
	}
	var count int
	if e = db.QueryRow(`SELECT count(*) FROM db_documents WHERE project_id=$1 AND collection='alpha'`, p).Scan(&count); e != nil || count != 1 {
		t.Fatal("delete removed document", e)
	}
	op, e = run(management.Command{Method: "POST", Route: "/database/collections/" + id + "/restore", ExpectedRevision: rev, Spec: json.RawMessage(`{"tombstone_revision":"` + rev + `"}`)})
	if e != nil || op.State != "succeeded" {
		t.Fatalf("restore %+v %v", op, e)
	}
	allowed, e = svcs.Rules.Allow(ctx, p, "alpha", "read", "user", nil)
	if e != nil || allowed {
		t.Fatal("restore did not install deny-live", e)
	}
}

func TestPGCollectionManagementValidationPaginationAndIsolation(t *testing.T) {
	db, p, _, notes, svcs, a := coreFixture(t)
	ctx := context.Background()
	s := management.New(db, a, nil)
	var e error
	a.Collections, e = NewCollectionAdapter(svcs.Collection, repository.NewCollectionRepository(db), s)
	if e != nil {
		t.Fatal(e)
	}
	tx, e := db.BeginTx(ctx, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback()
	for _, raw := range []string{`{"path":"fresh"}`, `{"path":"notes/document/children","parent_id":"` + notes.String() + `"}`, `{"path":"notes/document/derived"}`} {
		v, e := a.validateCollection(ctx, tx, p, json.RawMessage(raw))
		if e != nil || !v.Valid || v.Digest == "" {
			t.Fatalf("validation %s %+v %v", raw, v, e)
		}
	}
	for _, raw := range []string{`{"path":"../escape"}`, `{"path":"notes"}`, `{"path":"wrong/document/children","parent_id":"` + notes.String() + `"}`, `{"path":"new","parent_id":"` + uuid.NewString() + `"}`, `{"path":"new","unknown":true}`} {
		v, e := a.validateCollection(ctx, tx, p, json.RawMessage(raw))
		if e != nil || v.Valid || len(v.Errors) == 0 {
			t.Fatalf("invalid accepted %s %+v %v", raw, v, e)
		}
	}
	var n int
	if e = tx.QueryRow(`SELECT count(*) FROM db_collections WHERE project_id=$1`, p).Scan(&n); e != nil || n != 1 {
		t.Fatalf("validation persisted metadata %d %v", n, e)
	}
	if _, e = tx.Exec(`INSERT INTO db_collections(project_id,path,name)VALUES($1,'other','other')`, p); e != nil {
		t.Fatal(e)
	}
	read := func(q url.Values) (map[string]any, error) {
		v, _, e := a.readCollection(ctx, tx, p, "/database/collections", q)
		if e != nil {
			return nil, e
		}
		return v.(map[string]any), nil
	}
	if _, e = tx.Exec(`INSERT INTO db_collections(project_id,path,name,parent_path)VALUES($1,'notes/document/children','children','notes/document')`, p); e != nil {
		t.Fatal(e)
	}
	parentPage, e := read(url.Values{"parent_id": {notes.String()}})
	if e != nil {
		t.Fatal(e)
	}
	children := parentPage["items"].([]collectionView)
	if len(children) != 1 || children[0].Path != "notes/document/children" || children[0].ParentID == nil || *children[0].ParentID != notes {
		t.Fatalf("parent collection/document distinction %+v", children)
	}
	first, e := read(url.Values{"limit": {"1"}})
	if e != nil {
		t.Fatal(e)
	}
	cursor := first["next_cursor"].(string)
	if cursor == "" {
		t.Fatal("missing continuation")
	}
	second, e := read(url.Values{"limit": {"1"}, "cursor": {cursor}})
	if e != nil {
		t.Fatal(e)
	}
	if first["items"].([]collectionView)[0].ID == second["items"].([]collectionView)[0].ID {
		t.Fatal("pagination repeated row")
	}
	if _, _, e = a.readCollection(ctx, tx, uuid.New(), "/database/collections", url.Values{"limit": {"1"}, "cursor": {cursor}}); e == nil {
		t.Fatal("cross-project cursor accepted")
	}
	if _, e = read(url.Values{"limit": {"1"}, "cursor": {cursor + "x"}}); e == nil {
		t.Fatal("tampered cursor accepted")
	}
	if _, e = read(url.Values{"limit": {"1"}, "state": {"active"}, "cursor": {cursor}}); e == nil {
		t.Fatal("filter reuse accepted")
	}
	if _, _, e = a.readCollection(ctx, tx, uuid.New(), "/database/collections/"+notes.String(), nil); e == nil {
		t.Fatal("foreign get accepted")
	}
	exact, e := read(url.Values{"path": {"notes"}})
	if e != nil || len(exact["items"].([]collectionView)) != 1 {
		t.Fatal("exact path existence filter failed", e)
	}
	if _, e = tx.Exec(`INSERT INTO management_project_heads(project_id,revision)VALUES($1,1)`, p); e != nil {
		t.Fatal(e)
	}
	if _, e = read(url.Values{"limit": {"1"}, "cursor": {cursor}}); e == nil {
		t.Fatal("drifted cursor accepted")
	}
	if _, e = a.applyCollection(ctx, tx, p, management.Command{Method: "POST", Route: "/database/collections", Spec: json.RawMessage(`{"path":"unauthorized"}`)}); e == nil {
		t.Fatal("missing actor accepted")
	}
}
