package custody

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"testing"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
	"superso.io/core/internal/modules/functions/buildplane"
	"superso.io/core/internal/modules/functions/security"
	storageservice "superso.io/core/internal/modules/storage/service"
)

// Delegates actual AES/receipt IO, then changes native Storage authorization
// inside that same owned transaction before replay bytes can be exposed.
type recoveryStorageBucketGateway struct {
	buildplane.Gateway
	bucket uuid.UUID
}

func (g recoveryStorageBucketGateway) Open(ctx context.Context, spec buildplane.ObjectSpec) (io.ReadCloser, buildplane.Signed, error) {
	body, receipt, err := g.Gateway.Open(ctx, spec)
	if err != nil {
		return body, receipt, err
	}
	access, ok := CurrentAccess(ctx)
	if !ok {
		body.Close()
		return nil, receipt, ErrUnavailable
	}
	if _, err = access.Transaction.ExecContext(ctx, `UPDATE storage_buckets SET is_active=false WHERE id=$1`, g.bucket); err != nil {
		body.Close()
		return nil, receipt, err
	}
	return body, receipt, nil
}

func TestRecoveryStorageReplayRejectsPostCipherNativeBucketRevocation(t *testing.T) {
	f, bucket, _, request := storagePipelineFixture(t)
	first, err := f.call(request)
	if err != nil {
		t.Fatal(err)
	}
	clear(first.Output)
	objects := *f.base.s.Objects
	objects.Gateway = recoveryStorageBucketGateway{objects.Gateway, bucket}
	f.runtime.Results = &BrokerResults{DB: f.base.s.DB, Objects: &objects}
	out, err := f.call(request)
	defer clear(out.Output)
	if err == nil || len(out.Output) != 0 {
		t.Error("cached metadata released after same-transaction native bucket revocation")
	}
	var active bool
	if queryErr := f.base.s.DB.QueryRow(`SELECT is_active FROM storage_buckets WHERE id=$1`, bucket).Scan(&active); queryErr != nil {
		t.Fatal(queryErr)
	}
	if !active {
		t.Error("cipher callback committed changed native bucket authorization")
	}
}

func TestRecoveryStorageFreshPublicationRejectsPostCipherNativeBucketRevocation(t *testing.T) {
	f, bucket, _, request := storagePipelineFixture(t)
	objects := *f.base.s.Objects
	objects.Gateway = recoveryStorageBucketGateway{objects.Gateway, bucket}
	f.runtime.Results = &BrokerResults{DB: f.base.s.DB, Objects: &objects}
	out, err := f.call(request)
	defer clear(out.Output)
	if err == nil || len(out.Output) != 0 {
		t.Error("fresh metadata released after same-transaction native bucket revocation")
	}
	var active bool
	if queryErr := f.base.s.DB.QueryRow(`SELECT is_active FROM storage_buckets WHERE id=$1`, bucket).Scan(&active); queryErr != nil {
		t.Fatal(queryErr)
	}
	if !active {
		t.Error("fresh publication cipher committed changed native bucket authorization")
	}
}

func TestRecoveryStorageAbsentProviderNeverInitiatesOperation(t *testing.T) {
	for _, mode := range []string{"nil", "typed-nil"} {
		t.Run(mode, func(t *testing.T) {
			f, _, _, request := storagePipelineFixture(t)
			f.runtime.Storage = nil
			if mode == "typed-nil" {
				f.runtime.Storage = (*storageservice.StorageServices)(nil)
			}
			out, err := f.call(request)
			if !errors.Is(err, security.ErrUnavailable) || len(out.Output) != 0 {
				t.Fatal("missing optional native provider was not unavailable", err)
			}
			var count int
			if err := f.base.s.DB.QueryRow(`SELECT count(*) FROM functions_service_operations WHERE execution_id=$1`, f.base.execution.ID).Scan(&count); err != nil || count != 0 {
				t.Fatal("missing native provider created durable intent or hold", count, err)
			}
		})
	}
}

func TestRecoveryStorageNativeIntegerAndReplayTenantAncestry(t *testing.T) {
	f, _, file, request := storagePipelineFixture(t)
	if _, err := f.base.s.DB.Exec(`UPDATE storage_files SET size_bytes=9007199254740993 WHERE id=$1`, file); err != nil {
		t.Fatal(err)
	}
	first, err := f.call(request)
	defer clear(first.Output)
	var fields map[string]json.RawMessage
	if err != nil || json.Unmarshal(first.Output, &fields) != nil || string(fields["size_bytes"]) != "9007199254740993" || len(fields) != 4 {
		t.Fatal("native metadata integer/projection changed", err)
	}
	var before string
	if err := f.base.s.DB.QueryRow(`SELECT to_jsonb(o)::text FROM functions_service_operations o WHERE execution_id=$1`, f.base.execution.ID).Scan(&before); err != nil {
		t.Fatal(err)
	}
	var foreign uuid.UUID
	if err := f.base.s.DB.QueryRow(`INSERT INTO projects(developer_id,name,slug) SELECT developer_id,'Review unrelated','review-unrelated' FROM projects WHERE id=$1 RETURNING id`, f.base.scope.Principal.ProjectID).Scan(&foreign); err != nil {
		t.Fatal(err)
	}
	// File and bucket have independent project keys. Changing only the file
	// must not let a previously successful encrypted result bypass the join.
	if _, err := f.base.s.DB.Exec(`UPDATE storage_files SET project_id=$2 WHERE id=$1`, file, foreign); err != nil {
		t.Fatal(err)
	}
	out, err := f.call(request)
	defer clear(out.Output)
	if !errors.Is(err, security.ErrDenied) || len(out.Output) != 0 {
		t.Fatal("cached native metadata escaped changed file project", err)
	}
	var after string
	if err := f.base.s.DB.QueryRow(`SELECT to_jsonb(o)::text FROM functions_service_operations o WHERE execution_id=$1`, f.base.execution.ID).Scan(&after); err != nil || after != before {
		t.Fatal("rejected cached read reopened or changed settled operation", err)
	}
}

func TestRecoveryStorageForeignDatabaseNeverInitiatesOperation(t *testing.T) {
	f, _, _, request := storagePipelineFixture(t)
	f.runtime.Storage = storageservice.NewStorageServices(&database.DB{DB: &sql.DB{}})
	out, err := f.call(request)
	if !errors.Is(err, security.ErrUnavailable) || len(out.Output) != 0 {
		t.Fatal("foreign native metadata DB was not unavailable", err)
	}
	var count int
	if err := f.base.s.DB.QueryRow(`SELECT count(*) FROM functions_service_operations WHERE execution_id=$1`, f.base.execution.ID).Scan(&count); err != nil || count != 0 {
		t.Fatal("foreign native metadata DB created intent/hold", count, err)
	}
}
