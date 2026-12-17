package main

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/google/uuid"
	"superso.io/core/internal/management"
)

// Owner confirmation is explicitly simulated by this fixture helper, never by
// application/management credentials or a production autoapproval path.
func runConfirmedDependencyPlan(t *testing.T, f *compositeManagementFixture, token, base string, commands []any) {
	t.Helper()
	prefix := "/v1/management/projects/" + f.project.String()
	planned := f.request(t, "POST", prefix+"/configuration/plans", token, map[string]any{"base_revision": base, "commands": commands}, nil)
	requireCompositeStatus(t, planned, 201)
	p := compositeObject(t, planned)
	id := p["id"].(string)
	names := p["impact"].(map[string]any)["confirmation_names"]
	if names == nil {
		names = []any{}
	}
	confirmed := f.request(t, "POST", "/api/v1/projects/"+f.project.String()+"/management/plans/"+id+"/confirm", f.dashboardJWT, map[string]any{"digest": p["digest"], "expected_revision": base, "decision": "approve", "confirmation_names": names}, nil)
	requireCompositeStatus(t, confirmed, 200)
	receipt := compositeObject(t, confirmed)
	queued := f.request(t, "POST", prefix+"/configuration/plans/"+id+"/apply", token, map[string]any{"approval_id": receipt["id"]}, map[string]string{"If-Match": "\"" + base + "\"", "Idempotency-Key": uuid.NewString()})
	requireCompositeStatus(t, queued, 202)
	op := compositeObject(t, queued)
	for i := 0; i < 8; i++ {
		if _, e := f.coordinator.RunOnce(context.Background()); e != nil {
			t.Fatal(e)
		}
		r := f.request(t, "GET", prefix+"/operations/"+op["id"].(string), token, nil, nil)
		requireCompositeStatus(t, r, 200)
		current := compositeObject(t, r)
		if current["state"] == "succeeded" {
			return
		}
		if current["state"] == "failed" || current["state"] == "recovery_required" {
			t.Fatalf("dependency operation failed: %v", current["state"])
		}
	}
	t.Fatal("dependency operation did not finish")
}
func TestManagementRestoreIndexDependencyRequiresSeparateApprovedPlans(t *testing.T) {
	f := newCompositeManagementFixture(t)
	token := f.grant(t, []string{"configuration.read", "configuration.plan", "configuration.apply", "collections.read", "collections.write", "rules.read", "indexes.read", "indexes.write", "operations.read", "resources.delete"})
	f.runPlan(t, token, "0", map[string]any{"commands": []any{map[string]any{"method": "POST", "route": "/database/collections", "spec": map[string]any{"path": "restored_items"}}}})
	collection, e := f.services.Collection.Get(context.Background(), f.project, "restored_items")
	if e != nil {
		t.Fatal(e)
	}
	id := collection.ID.String()
	runConfirmedDependencyPlan(t, f, token, "1", []any{map[string]any{"method": "DELETE", "route": "/database/collections/" + id, "expected_revision": "1", "spec": map[string]any{"mode": "soft_delete", "confirmation_name": collection.Name}}})
	restore := map[string]any{"id": "restore-first", "method": "POST", "route": "/database/collections/" + id + "/restore", "expected_revision": "2", "spec": map[string]any{"tombstone_revision": "2"}}
	index := map[string]any{"id": "index-next", "method": "POST", "route": "/database/indexes", "spec": map[string]any{"collection_id": id, "name": "by_title", "index_type": "single_field", "fields": []any{map[string]any{"field": "title", "type": "string", "order": "ASC"}}}, "dependencies": []string{"restore-first"}}
	prefix := "/v1/management/projects/" + f.project.String()
	rejected := f.request(t, "POST", prefix+"/configuration/plans", token, map[string]any{"base_revision": "2", "commands": []any{restore, index}}, nil)
	requireCompositeStatus(t, rejected, 422)
	if rejected.code != "COLLECTION_RESTORE_REQUIRES_SEPARATE_PLAN" {
		t.Fatal("non-actionable dependency failure", rejected.code)
	}
	var tombstone bool
	var rev string
	var count int
	if e = f.db.QueryRow(`SELECT managed_tombstone,managed_revision::text FROM db_collections WHERE project_id=$1 AND id=$2`, f.project, collection.ID).Scan(&tombstone, &rev); e != nil || !tombstone || rev != "2" {
		t.Fatal("rejected plan changed tombstone", e)
	}
	if e = f.db.QueryRow(`SELECT count(*) FROM db_indexes WHERE project_id=$1`, f.project).Scan(&count); e != nil || count != 0 {
		t.Fatal("rejected plan staged an index")
	}
	if e = f.db.QueryRow(`SELECT revision::text FROM management_project_heads WHERE project_id=$1`, f.project).Scan(&rev); e != nil || rev != "2" {
		t.Fatal("rejected plan changed project revision")
	}
	// Restore remains a separately owner-approved deny-live operation.
	runConfirmedDependencyPlan(t, f, token, "2", []any{restore})
	allowed, e := f.services.Rules.Evaluate(context.Background(), f.project, "restored_items", "read", nil)
	if e != nil || allowed {
		t.Fatal("restore enabled runtime access", e)
	}
	delete(index, "dependencies")
	runConfirmedDependencyPlan(t, f, token, "3", []any{index})
	if e = f.db.QueryRow(`SELECT count(*) FROM db_indexes WHERE project_id=$1 AND state='ready' AND physical_verified`, f.project).Scan(&count); e != nil || count != 1 {
		t.Fatal("fresh physical plan did not build", e)
	}
	var document []byte
	if e = f.db.QueryRow(`SELECT document FROM management_operations WHERE project_id=$1 AND document->>'project_revision'='4'`, f.project).Scan(&document); e != nil {
		t.Fatal(e)
	}
	var op management.Operation
	if e = json.Unmarshal(document, &op); e != nil || op.Phase != "retired" {
		t.Fatal("physical retirement incomplete", e)
	}
}
