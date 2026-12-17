package custody

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
	core "superso.io/core/internal/migrations"
	"superso.io/core/internal/modules/functions/broker"
	"superso.io/core/internal/modules/functions/management"
	"superso.io/core/internal/modules/functions/security"
	"superso.io/core/internal/modules/functions/workerengine"
	storage "superso.io/core/internal/modules/storage/migrations"
	storageservice "superso.io/core/internal/modules/storage/service"
)

// Actual native Storage SQL/service + Core leases/capabilities + encrypted
// response custody; only physical worker/host and key qualification are simulated.
func storagePipelineFixture(t *testing.T) (brokerPipelineFixture, uuid.UUID, uuid.UUID, broker.Call) {
	t.Helper()
	f := setupBrokerPipeline(t, "service", 4096)
	db := f.base.s.DB
	wrapped := &database.DB{DB: db}
	if err := core.NewRunner(wrapped).Run(context.Background(), storage.All); err != nil {
		t.Fatal(err)
	}
	project := f.base.scope.Principal.ProjectID
	var bucket, file uuid.UUID
	if err := db.QueryRow(`INSERT INTO storage_buckets(project_id,name,provider) VALUES($1,'functions-metadata','local') RETURNING id`, project).Scan(&bucket); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`INSERT INTO storage_files(project_id,bucket_id,name,path,mime_type,size_bytes,checksum,provider,provider_id,provider_url,metadata)
	 VALUES($1,$2,'report.txt','never-projected','text/plain',19,'fixture','local','never-projected','never-projected',jsonb_build_object('unrelated',repeat('z',1048576))) RETURNING id`, project, bucket).Scan(&file); err != nil {
		t.Fatal(err)
	}
	resource := "storage/files/" + file.String()
	cfg := management.ConfigurationCreate{EnvironmentVariables: map[string]string{}, Secrets: []management.SecretBinding{}, Grants: []management.Grant{
		{Service: "database", Actions: []string{"database.document.create", "database.document.delete", "database.document.get", "database.document.update"}, Resources: []string{"database/collections/items"}, Mode: "service", MaxCalls: 100, Limits: management.GrantLimits{MaxBytes: 4096}},
		{Service: "storage", Actions: []string{"storage.file.metadata"}, Resources: []string{resource}, Mode: "service", MaxCalls: 100, Limits: management.GrantLimits{MaxBytes: 4096}},
	}, Limits: management.ResourceLimits{MemoryMiB: 256, CPUMillis: 500, DeadlineSeconds: 30, TmpMiB: 64}, InvocationPolicy: management.InvocationPolicy{Mode: "authenticated", AllowedKeyIDs: []uuid.UUID{}, MaxPerMinute: 60}, RetryPolicy: management.RetryPolicy{Mode: "none", MaxAttempts: 1, SideEffects: "broker_idempotent"}}
	raw, _ := json.Marshal(cfg)
	actions, _ := json.Marshal(cfg.Grants[1].Actions)
	resources, _ := json.Marshal(cfg.Grants[1].Resources)
	if _, err := db.Exec(`INSERT INTO functions_grants(project_id,environment,configuration_id,service,actions,resources,mode,limits) VALUES($1,'development',$2,'storage',$3,$4,'service','{"max_calls":100,"max_bytes":4096}')`, project, f.base.configuration, actions, resources); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE functions_configurations SET content_hash=$2 WHERE id=$1`, f.base.configuration, digest(raw)); err != nil {
		t.Fatal(err)
	}
	f.runtime.Storage = storageservice.NewStorageServices(wrapped)
	capability, err := f.runtime.Issue(context.Background(), f.base.peer, f.base.lease.JobID, workerengine.Proof{LeaseID: f.base.lease.LeaseID, Generation: f.base.lease.Generation, LeaseToken: f.base.lease.LeaseToken})
	if err != nil {
		t.Fatal("current native Storage grant capability", err)
	}
	f.token = capability.Token
	r := broker.Call{ExecutionID: f.base.execution.ID, AttemptID: *f.base.lease.ExecutionAttemptID, Generation: f.base.lease.Generation, OperationID: uuid.New(), Service: "storage", Action: "storage.file.metadata", Resource: resource, Input: json.RawMessage(`{}`)}
	return f, bucket, file, r
}

func TestStoragePipelineActualNativeProjectionAndEncryptedReplay(t *testing.T) {
	f, bucket, file, request := storagePipelineFixture(t)
	first, err := f.call(request)
	if err != nil {
		t.Fatal("native metadata", err)
	}
	defer clear(first.Output)
	var result map[string]json.RawMessage
	if json.Unmarshal(first.Output, &result) != nil || len(result) != 4 || string(result["name"]) != `"report.txt"` || string(result["size_bytes"]) != "19" || bytes.Contains(first.Output, []byte("never-projected")) {
		t.Fatal("not the exact approved projection")
	}
	if _, err = f.base.s.DB.Exec(`UPDATE storage_files SET name='new-name.txt' WHERE id=$1`, file); err != nil {
		t.Fatal(err)
	}
	again, err := f.call(request)
	defer clear(again.Output)
	if err != nil || !bytes.Equal(first.Output, again.Output) {
		t.Fatal("replay returned fresh metadata instead of encrypted original", err)
	}
	if _, err = f.base.s.DB.Exec(`UPDATE storage_buckets SET is_active=false WHERE id=$1`, bucket); err != nil {
		t.Fatal(err)
	}
	denied, err := f.call(request)
	if !errors.Is(err, security.ErrDenied) || len(denied.Output) != 0 {
		t.Fatal("inactive bucket allowed stored metadata release", err)
	}
	var exact bool
	if err = f.base.s.DB.QueryRow(`SELECT count(*)=1 AND bool_and(state='succeeded' AND response_settled_at IS NOT NULL) FROM functions_service_operations WHERE execution_id=$1`, f.base.execution.ID).Scan(&exact); err != nil || !exact {
		t.Fatal("replay created/reopened operation holds", exact, err)
	}
}

func TestStoragePipelineNativeActiveBucketAndBoundedProjection(t *testing.T) {
	for _, mode := range []string{"inactive-bucket", "deleted-file", "deleted-at", "foreign-bucket", "large-name", "negative-size"} {
		t.Run(mode, func(t *testing.T) {
			f, bucket, file, request := storagePipelineFixture(t)
			db := f.base.s.DB
			var err error
			switch mode {
			case "inactive-bucket":
				_, err = db.Exec(`UPDATE storage_buckets SET is_active=false WHERE id=$1`, bucket)
			case "deleted-file":
				_, err = db.Exec(`UPDATE storage_files SET is_deleted=true WHERE id=$1`, file)
			case "deleted-at":
				_, err = db.Exec(`UPDATE storage_files SET deleted_at=clock_timestamp() WHERE id=$1`, file)
			case "large-name":
				_, err = db.Exec(`UPDATE storage_files SET name=repeat('x',4097) WHERE id=$1`, file)
			case "negative-size":
				_, err = db.Exec(`UPDATE storage_files SET size_bytes=-1 WHERE id=$1`, file)
			case "foreign-bucket":
				var foreign uuid.UUID
				if err = db.QueryRow(`INSERT INTO projects(developer_id,name,slug) SELECT developer_id,'Storage unrelated','storage-unrelated' FROM projects WHERE id=$1 RETURNING id`, f.base.scope.Principal.ProjectID).Scan(&foreign); err == nil {
					_, err = db.Exec(`UPDATE storage_buckets SET project_id=$2 WHERE id=$1`, bucket, foreign)
				}
			}
			if err != nil {
				t.Fatal(err)
			}
			out, err := f.call(request)
			if !errors.Is(err, security.ErrDenied) || len(out.Output) != 0 {
				t.Fatal("ineligible native read did not fail before initiation", err)
			}
		})
	}
}
