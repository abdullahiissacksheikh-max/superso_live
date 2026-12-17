package main

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/google/uuid"
	"superso.io/core/internal/authz"
	dbmodel "superso.io/core/internal/modules/database/model"
	dbservice "superso.io/core/internal/modules/database/service"
)

func TestManagementPhysicalCompositeHTTPUsesStoredGrantAndCore(t *testing.T) {
	f := newCompositeManagementFixture(t)
	token := f.grant(t, []string{"configuration.read", "configuration.plan", "configuration.apply", "collections.read", "collections.write", "rules.read", "rules.write", "rules.deploy", "indexes.read", "indexes.write", "policies.read", "security.read", "operations.read", "resources.delete"})
	f.services.Index.(dbservice.ManagedIndexService).SetTTLDeleter(f.services.Document.(dbservice.TransactionalDocumentService).DeleteExpiredTx)
	prefix := "/v1/management/projects/" + f.project.String()
	config := map[string]any{"schema": "superso.infrastructure/v1", "project_id": f.project, "base_url": "http://127.0.0.1:8080/v1", "collections": []any{map[string]any{"path": "http_physical"}}, "indexes": []any{map[string]any{"collection_id": "ref:http_physical", "name": "by_title", "index_type": "single_field", "fields": []any{map[string]any{"field": "title", "type": "string", "order": "ASC"}}}}}
	plan := f.runPlan(t, token, "0", map[string]any{"configuration": config})
	var operationRaw []byte
	if e := f.db.QueryRow("SELECT document FROM management_operations WHERE project_id=$1 AND plan_id=$2", f.project, plan["id"]).Scan(&operationRaw); e != nil {
		t.Fatal(e)
	}
	var operation struct {
		State    string `json:"state"`
		Phase    string `json:"phase"`
		Revision string `json:"project_revision"`
	}
	if e := json.Unmarshal(operationRaw, &operation); e != nil {
		t.Fatal(e)
	}
	if operation.State != "succeeded" || operation.Phase != "retired" || operation.Revision != "1" {
		t.Fatalf("bad physical operation %+v", operation)
	}
	listed := f.request(t, "GET", prefix+"/database/indexes", token, nil, nil)
	requireCompositeStatus(t, listed, 200)
	items := compositeObject(t, listed)["items"].([]any)
	if len(items) != 1 {
		t.Fatal("missing real managed index")
	}
	index := items[0].(map[string]any)
	id := index["id"].(string)
	status := f.request(t, "GET", prefix+"/database/indexes/"+id+"/status", token, nil, nil)
	requireCompositeStatus(t, status, 200)
	physical := compositeObject(t, status)
	if physical["physical_verified"] != true || physical["state"] != "ready" {
		t.Fatalf("unverified physical resource %+v", physical)
	}
	// Application/dashboard credentials do not become management resource grants.
	requireCompositeStatus(t, f.request(t, "GET", prefix+"/database/indexes/"+id, f.dashboardJWT, nil, nil), 401)
	requireCompositeStatus(t, f.request(t, "GET", prefix+"/database/indexes/"+id, "fixture-public-application-key", nil, nil), 401)
	exported := f.request(t, "GET", prefix+"/configuration/export", token, nil, nil)
	requireCompositeStatus(t, exported, 200)
	var complete int
	if e := f.db.QueryRow("SELECT count(*) FROM db_index_jobs WHERE project_id=$1 AND state='completed'", f.project).Scan(&complete); e != nil || complete != 1 {
		t.Fatalf("success before job completion %d %v", complete, e)
	}
}

func TestManagementLegacyIndexFactoryRecorderSharesHeadSnapshotAndAudit(t *testing.T) {
	f := newCompositeManagementFixture(t)
	ctx := authz.WithMutationDetails(context.Background(), f.owner.String(), "client-supplied-action-ignored", "")
	if _, e := f.services.Collection.Create(ctx, f.project, "legacy_http", "legacy_http", nil); e != nil {
		t.Fatal(e)
	}
	idx, e := f.services.Index.Create(ctx, f.project, &dbmodel.Index{Collection: "legacy_http", Name: "by_count", IndexType: dbmodel.IndexTypeSingleField, Fields: []dbmodel.IndexField{{Field: "count", Type: "number", Order: "asc"}}})
	if e != nil {
		t.Fatal(e)
	}
	assertHead := func(expected int) {
		t.Helper()
		var rev int
		if e := f.db.QueryRow("SELECT revision FROM management_project_heads WHERE project_id=$1", f.project).Scan(&rev); e != nil || rev != expected {
			t.Fatalf("head %d expected%d %v", rev, expected, e)
		}
	}
	assertHead(2)
	var observed int
	if e = f.db.QueryRow("SELECT jsonb_array_length(configuration->'observed'->'indexes') FROM management_snapshots WHERE project_id=$1 AND revision=2", f.project).Scan(&observed); e != nil || observed != 1 {
		t.Fatalf("snapshot omitted legacy index %d %v", observed, e)
	}
	renamed, e := f.services.Index.Rename(ctx, f.project, idx.ID, "by_count_renamed")
	if e != nil {
		t.Fatal(e)
	}
	assertHead(3)
	again, e := f.services.Index.Rename(ctx, f.project, idx.ID, "by_count_renamed")
	if e != nil || again.Revision != renamed.Revision {
		t.Fatal("no-op changed resource revision", e)
	}
	assertHead(3)
	// Audit insertion failure must roll back the native SQL and snapshot together.
	if _, e = f.db.Exec(`CREATE FUNCTION reject_index_audit() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN IF NEW.event='dashboard.indexes.rename' THEN RAISE EXCEPTION 'synthetic audit failure'; END IF; RETURN NEW; END $$; CREATE TRIGGER reject_index_audit BEFORE INSERT ON management_audit FOR EACH ROW EXECUTE FUNCTION reject_index_audit()`); e != nil {
		t.Fatal(e)
	}
	if _, e = f.services.Index.Rename(ctx, f.project, idx.ID, "must_rollback"); e == nil {
		t.Fatal("audit failure committed")
	}
	assertHead(3)
	current, e := f.services.Index.Get(ctx, f.project, idx.ID)
	if e != nil || current.Name != "by_count_renamed" {
		t.Fatal("native rename escaped rollback", e)
	}
	if e = f.services.Index.Disable(ctx, f.project, idx.ID); e != nil {
		t.Fatal(e)
	}
	assertHead(4)
	if e = f.services.Index.Delete(ctx, f.project, idx.ID); e != nil {
		t.Fatal(e)
	}
	assertHead(5)
	var audit int
	if e = f.db.QueryRow("SELECT count(*) FROM management_audit WHERE project_id=$1 AND actor_id=$2 AND event LIKE 'dashboard.indexes.%'", f.project, f.owner).Scan(&audit); e != nil || audit != 4 {
		t.Fatalf("untruthful actor/events count%d %v", audit, e)
	}
	// A currently active operation fences the legacy wrapper before any metadata.
	if _, e = f.db.Exec("UPDATE management_project_heads SET active_operation=$1 WHERE project_id=$2", uuid.New(), f.project); e != nil {
		t.Fatal(e)
	}
	if _, e = f.services.Index.Create(ctx, f.project, &dbmodel.Index{Collection: "legacy_http", Name: "blocked", IndexType: dbmodel.IndexTypeSingleField, Fields: []dbmodel.IndexField{{Field: "count", Type: "number", Order: "asc"}}}); e == nil {
		t.Fatal("legacy write ignored active project operation")
	}
	assertHead(5)
}
