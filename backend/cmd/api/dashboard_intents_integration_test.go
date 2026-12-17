package main

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"
	"superso.io/core/internal/dashboardmanagement"
	pkgauth "superso.io/core/pkg/auth"
)

// This is actual root composition plus isolated PostgreSQL/Core/native DDL,
// not shared Development/Staging, browser or provider acceptance.
func TestDashboardIntentCompositePhysicalIndexRequiresExplicitApproval(t *testing.T) {
	f := newCompositeManagementFixture(t)
	token := f.grant(t, []string{"configuration.read", "configuration.plan", "configuration.apply", "collections.read", "collections.write", "rules.read", "indexes.read", "operations.read"})
	f.runPlan(t, token, "0", map[string]any{"commands": []any{map[string]any{"method": "POST", "route": "/database/collections", "expected_revision": "0", "spec": map[string]any{"path": "intent_items"}}}})
	collection, e := f.services.Collection.Get(context.Background(), f.project, "intent_items")
	if e != nil {
		t.Fatal(e)
	}
	prefix := "/api/v1/projects/" + f.project.String() + "/management/intents"
	current := f.request(t, "GET", prefix+"/context", f.dashboardJWT, nil, nil)
	requireCompositeStatus(t, current, 200)
	base := compositeObject(t, current)["project_revision"]
	input := map[string]any{"kind": "index.create", "base_revision": base, "index": map[string]any{"collection_id": collection.ID, "name": "intent_title", "index_type": "single_field", "fields": []any{map[string]any{"field": "title", "type": "string", "order": "ASC"}}}}
	key := uuid.NewString()
	planned := f.request(t, "POST", prefix, f.dashboardJWT, input, map[string]string{"Idempotency-Key": key})
	requireCompositeStatus(t, planned, 201)
	var view dashboardmanagement.View
	if e = json.Unmarshal(planned.data, &view); e != nil {
		t.Fatal(e)
	}
	if view.Plan == nil || view.Approval != nil || view.Operation != nil {
		t.Fatal("preparation unexpectedly approved or queued")
	}
	path := prefix + "/" + view.ID.String()
	requireCompositeStatus(t, f.request(t, "POST", path+"/apply", f.dashboardJWT, map[string]any{"approval_id": uuid.NewString(), "expected_plan_digest": view.Plan.Digest}, nil), 412)
	var indexes int
	if e = f.db.QueryRow(`SELECT count(*) FROM db_indexes WHERE project_id=$1`, f.project).Scan(&indexes); e != nil || indexes != 0 {
		t.Fatal("unapproved plan created index metadata")
	}
	confirmed := f.request(t, "POST", "/api/v1/projects/"+f.project.String()+"/management/plans/"+view.Plan.ID.String()+"/confirm", f.dashboardJWT, map[string]any{"digest": view.Plan.Digest, "expected_revision": view.Plan.BaseRevision, "decision": "approve", "confirmation_names": []string{}}, nil)
	requireCompositeStatus(t, confirmed, 200)
	read := f.request(t, "GET", path, f.dashboardJWT, nil, nil)
	requireCompositeStatus(t, read, 200)
	if e = json.Unmarshal(read.data, &view); e != nil || view.Approval == nil {
		t.Fatal("explicit saved receipt missing", e)
	}
	for _, forbidden := range []string{"grant_id", "dashboard_intent_id", "token_hash", "approved_scopes"} {
		if strings.Contains(string(read.data), forbidden) {
			t.Fatal("internal authority leaked")
		}
	}
	apply := map[string]any{"approval_id": view.Approval.ID, "expected_plan_digest": view.Plan.Digest}
	queued := f.request(t, "POST", path+"/apply", f.dashboardJWT, apply, nil)
	requireCompositeStatus(t, queued, 202)
	var queuedView dashboardmanagement.View
	if e = json.Unmarshal(queued.data, &queuedView); e != nil || queuedView.Operation == nil {
		t.Fatal("queue missing", e)
	}
	replay := f.request(t, "POST", path+"/apply", f.dashboardJWT, apply, nil)
	requireCompositeStatus(t, replay, 202)
	if e = json.Unmarshal(replay.data, &view); e != nil || view.Operation == nil || view.Operation.ID != queuedView.Operation.ID {
		t.Fatal("apply created duplicate")
	}
	for i := 0; i < 8; i++ {
		if _, e = f.coordinator.RunOnce(context.Background()); e != nil {
			t.Fatal("native owner intent worker", e)
		}
		read = f.request(t, "GET", path, f.dashboardJWT, nil, nil)
		requireCompositeStatus(t, read, 200)
		if e = json.Unmarshal(read.data, &view); e != nil {
			t.Fatal(e)
		}
		if view.Operation != nil && view.Operation.State == "succeeded" {
			break
		}
	}
	if view.Operation == nil || view.Operation.State != "succeeded" || view.Operation.Phase != "retired" {
		t.Fatalf("native lifecycle incomplete: %+v", view.Operation)
	}
	if e = f.db.QueryRow(`SELECT count(*) FROM db_indexes WHERE project_id=$1 AND state='ready' AND physical_verified AND generation=1`, f.project).Scan(&indexes); e != nil || indexes != 1 {
		t.Fatal("physical catalog verification missing")
	}
	var jobs int
	if e = f.db.QueryRow(`SELECT count(*) FROM db_index_jobs WHERE project_id=$1 AND state='completed'`, f.project).Scan(&jobs); e != nil || jobs != 1 {
		t.Fatal("physical retirement incomplete")
	}
	// Neither public application-style input nor an external management grant is
	// a dashboard owner session. Raw HTTP is checked, not SDK restrictions.
	for _, credential := range []string{"", "synthetic-public-application-key", token} {
		r := f.request(t, "GET", prefix+"/context", credential, nil, nil)
		if r.status < 400 || r.status >= 500 {
			t.Fatalf("non-owner credential status%d", r.status)
		}
	}
}

func TestDashboardIntentCompositeRejectsForeignOwnersAndStaleSessions(t *testing.T) {
	f := newCompositeManagementFixture(t)
	prefix := "/api/v1/projects/" + f.project.String() + "/management/intents"
	otherJWT, e := pkgauth.GenerateVersionedToken(f.otherOwner, "fixture@example.invalid", "developer", 1, compositeSigningSecret)
	if e != nil {
		t.Fatal(e)
	}
	r := f.request(t, "GET", prefix+"/context", otherJWT, nil, nil)
	if r.status != 403 && r.status != 404 {
		t.Fatalf("foreign owner status%d", r.status)
	}
	foreignProject := uuid.New()
	if _, e = f.db.Exec(`INSERT INTO projects(id,developer_id) VALUES($1,$2)`, foreignProject, f.otherOwner); e != nil {
		t.Fatal(e)
	}
	r = f.request(t, "GET", "/api/v1/projects/"+foreignProject.String()+"/management/intents/context", f.dashboardJWT, nil, nil)
	if r.status != 403 && r.status != 404 {
		t.Fatalf("cross-project context status%d", r.status)
	}
	if _, e = f.db.Exec(`UPDATE admins SET session_version=session_version+1 WHERE id=$1`, f.owner); e != nil {
		t.Fatal(e)
	}
	r = f.request(t, "GET", prefix+"/context", f.dashboardJWT, nil, nil)
	if r.status != 401 {
		t.Fatalf("stale session status%d", r.status)
	}
	var rows int
	if e = f.db.QueryRow(`SELECT count(*) FROM management_dashboard_intents`).Scan(&rows); e != nil || rows != 0 {
		t.Fatal("denied read issued an intent")
	}
}
