package service_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"superso.io/core/internal/database"
	"superso.io/core/internal/modules/database/dto"
	dbErrors "superso.io/core/internal/modules/database/errors"
	"superso.io/core/internal/modules/database/indexengine"
	dbMigrations "superso.io/core/internal/modules/database/migrations"
	"superso.io/core/internal/modules/database/model"
	"superso.io/core/internal/modules/database/repository"
	"superso.io/core/internal/modules/database/service"
)

func indexesPG(t *testing.T) (*database.DB, uuid.UUID, service.ManagedIndexService, *service.DatabaseServices) {
	t.Helper()
	raw := os.Getenv("PROG14_INDEXES_TEST_DSN")
	if raw == "" {
		t.Skip("explicit workspace PostgreSQL PROG14_INDEXES_TEST_DSN required")
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "postgres" || u.Host != "" || u.Path != "/prog14_indexes" || u.Query().Get("user") != "postgres" || !filepath.IsAbs(u.Query().Get("host")) || !strings.Contains(u.Query().Get("host"), "/superso_live/.run/") {
		t.Fatal("refusing nonfixture index database")
	}
	admin, err := database.Connect(raw)
	if err != nil {
		t.Fatal("fixture unavailable")
	}
	schema := "indexes_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if _, err = admin.Exec("CREATE SCHEMA " + schema); err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	q.Set("search_path", schema)
	u.RawQuery = q.Encode()
	db, err := database.Connect(u.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close(); admin.Exec("DROP SCHEMA " + schema + " CASCADE"); admin.Close() })
	if _, err = db.Exec(`CREATE TABLE projects(id uuid PRIMARY KEY,status text NOT NULL DEFAULT 'active');CREATE TABLE project_policies(project_id uuid,name text,expression jsonb)`); err != nil {
		t.Fatal(err)
	}
	p := uuid.New()
	if _, err = db.Exec(`INSERT INTO projects(id)VALUES($1)`, p); err != nil {
		t.Fatal(err)
	}
	for _, m := range dbMigrations.All {
		tx, err := db.Begin()
		if err != nil {
			t.Fatal(err)
		}
		if _, err = tx.Exec(m.SQL); err != nil {
			tx.Rollback()
			t.Fatalf("%s: %v", m.Name, err)
		}
		if err = tx.Commit(); err != nil {
			t.Fatal(err)
		}
	}
	svcs := service.NewDatabaseServices(db)
	idx := svcs.Index.(service.ManagedIndexService)
	idx.SetPreparationAuthorizer(func(context.Context, uuid.UUID, uuid.UUID) error { return nil })
	return db, p, idx, svcs
}
func indexTx(t *testing.T, db *database.DB, fn func(*sql.Tx) error) error {
	t.Helper()
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if err = fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}
func declareIndex(t *testing.T, db *database.DB, p uuid.UUID, svc service.ManagedIndexService, spec *model.Index) (uuid.UUID, uuid.UUID) {
	t.Helper()
	op := uuid.New()
	zero := int64(0)
	var job *model.IndexJob
	if err := indexTx(t, db, func(tx *sql.Tx) error {
		var err error
		job, err = svc.EnqueueTx(context.Background(), tx, p, op, spec, &zero, "create")
		return err
	}); err != nil {
		t.Fatal(err)
	}
	return job.IndexID, op
}
func activateIndex(t *testing.T, db *database.DB, p, op uuid.UUID, svc service.ManagedIndexService) {
	t.Helper()
	if err := svc.Prepare(context.Background(), p, op); err != nil {
		t.Fatal(err)
	}
	if err := indexTx(t, db, func(tx *sql.Tx) error { return svc.ActivateTx(context.Background(), tx, p, op) }); err != nil {
		t.Fatal(err)
	}
	if err := svc.Retire(context.Background(), p, op); err != nil {
		t.Fatal(err)
	}
}
func seedIndexDocument(t *testing.T, db *database.DB, p uuid.UUID, col, id, data string) {
	t.Helper()
	if _, err := db.Exec(`INSERT INTO db_documents(project_id,collection,doc_id,path,data)VALUES($1,$2,$3,$4,$5)`, p, col, id, col+"/"+id, data); err != nil {
		t.Fatal(err)
	}
}
func physicalExists(t *testing.T, db *database.DB, name string) bool {
	t.Helper()
	var exists bool
	if err := db.QueryRow(`SELECT EXISTS(SELECT 1 FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace WHERE n.nspname=current_schema() AND c.relname=$1)`, name).Scan(&exists); err != nil {
		t.Fatal(err)
	}
	return exists
}
func TestPROG14AllFivePhysicalTypesAndNoFakeReady(t *testing.T) {
	db, p, svc, _ := indexesPG(t)
	ctx := context.Background()
	seedIndexDocument(t, db, p, "items", "one", `{"title":"alpha","amount":1.25,"enabled":true,"code":"a","body":"searchable words","expires":"2030-01-01T00:00:00Z"}`)
	seedIndexDocument(t, db, p, "items", "two", `{"title":"beta","amount":2,"enabled":false,"code":"b","body":"other words","expires":"2031-01-01T00:00:00Z"}`)
	expiry := int64(0)
	specs := []*model.Index{
		{Name: "idx_title", Collection: "items", IndexType: model.IndexTypeSingleField, Fields: []model.IndexField{{Field: "title", Type: "string", Order: "asc"}}},
		{Name: "idx_enabled", Collection: "items", IndexType: model.IndexTypeSingleField, Fields: []model.IndexField{{Field: "enabled", Type: "boolean", Order: "desc"}}},
		{Name: "idx_compound", Collection: "items", IndexType: model.IndexTypeComposite, Fields: []model.IndexField{{Field: "amount", Type: "number", Order: "desc"}, {Field: "title", Type: "string", Order: "asc"}}},
		{Name: "idx_unique", Collection: "items", IndexType: model.IndexTypeUnique, Fields: []model.IndexField{{Field: "code", Type: "string", Order: "asc"}}},
		{Name: "idx_text", Collection: "items", IndexType: model.IndexTypeText, Fields: []model.IndexField{{Field: "body", Type: "string"}}},
		{Name: "idx_ttl", Collection: "items", IndexType: model.IndexTypeTTL, Fields: []model.IndexField{{Field: "expires", Type: "timestamp", Order: "asc"}}, ExpireAfterSeconds: &expiry, TTL: &model.IndexTTL{State: "paused", GraceSeconds: 86400}},
	}
	for _, spec := range specs {
		t.Run(string(spec.IndexType)+"/"+spec.Fields[0].Type, func(t *testing.T) {
			id, op := declareIndex(t, db, p, svc, spec)
			queued, err := svc.Get(ctx, p, id)
			if err != nil {
				t.Fatal(err)
			}
			if queued.PhysicalVerified || queued.Status == model.IndexStatusReady || queued.State != "queued" {
				t.Fatal("declared index falsely ready")
			}
			if err = svc.Enable(ctx, p, id); err == nil {
				t.Fatal("legacy enable fabricated managed readiness")
			}
			if err = svc.Prepare(ctx, p, op); err != nil {
				t.Fatal(err)
			}
			prepared, err := svc.Get(ctx, p, id)
			if err != nil {
				t.Fatal(err)
			}
			if prepared.PhysicalVerified {
				t.Fatal("preparation silently activated metadata")
			}
			jobs, err := svc.Jobs(ctx, p, op)
			if err != nil || len(jobs) != 1 || jobs[0].State != "prepared" {
				t.Fatal("durable preparation state missing", err)
			}
			for _, name := range jobs[0].PhysicalNames {
				if !physicalExists(t, db, name) {
					t.Fatal("physical generation missing")
				}
			}
			if spec.IndexType == model.IndexTypeUnique {
				_, err = db.Exec(`INSERT INTO db_documents(project_id,collection,doc_id,path,data)VALUES($1,'items','duplicate','items/duplicate','{"code":"a"}')`, p)
				var pg *pgconn.PgError
				if !errors.As(err, &pg) || pg.Code != "23505" {
					t.Fatalf("approved unique prepare constraint not real: %v", err)
				}
			}
			if err = svc.Prepare(ctx, p, op); err != nil {
				t.Fatal("preparation retry was not idempotent", err)
			}
			if err = indexTx(t, db, func(tx *sql.Tx) error { return svc.ActivateTx(ctx, tx, p, op) }); err != nil {
				t.Fatal(err)
			}
			if err = svc.Retire(ctx, p, op); err != nil {
				t.Fatal(err)
			}
			active, err := svc.Get(ctx, p, id)
			if err != nil {
				t.Fatal(err)
			}
			if !active.PhysicalVerified || active.State != "ready" || active.Generation != 1 || active.ImplementationState != "managed" {
				t.Fatal("verified generation not activated")
			}
			for _, name := range active.PhysicalNames {
				var valid bool
				if err = db.QueryRow(`SELECT i.indisvalid AND i.indisready FROM pg_index i JOIN pg_class c ON c.oid=i.indexrelid JOIN pg_namespace n ON n.oid=c.relnamespace WHERE n.nspname=current_schema() AND c.relname=$1`, name).Scan(&valid); err != nil || !valid {
					t.Fatal("invalid physical readiness", err)
				}
			}
		})
	}
}
func TestPROG14UniqueFailureCleanupAndInvalidFutureValue(t *testing.T) {
	db, p, svc, _ := indexesPG(t)
	ctx := context.Background()
	seedIndexDocument(t, db, p, "duplicates", "one", `{"code":"same"}`)
	seedIndexDocument(t, db, p, "duplicates", "two", `{"code":"same"}`)
	id, op := declareIndex(t, db, p, svc, &model.Index{Name: "duplicate_unique", Collection: "duplicates", IndexType: model.IndexTypeUnique, Fields: []model.IndexField{{Field: "code", Type: "string", Order: "asc"}}})
	if err := svc.Prepare(ctx, p, op); err == nil || err.Error() != "UNIQUE_CONFLICT" {
		t.Fatalf("duplicate build error not safe/exact: %v", err)
	}
	jobs, err := svc.Jobs(ctx, p, op)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range jobs[0].PhysicalNames {
		if physicalExists(t, db, name) {
			t.Fatal("failed unique build left undisclosed constraint")
		}
	}
	failed, err := svc.Get(ctx, p, id)
	if err != nil {
		t.Fatal(err)
	}
	if failed.PhysicalVerified || failed.ConstraintEnforced || jobs[0].State != "failed" {
		t.Fatal("failed generation falsely active")
	}
	goodID, goodOp := declareIndex(t, db, p, svc, &model.Index{Name: "number_unique", Collection: "numbers", IndexType: model.IndexTypeUnique, Fields: []model.IndexField{{Field: "n", Type: "number", Order: "asc"}}})
	activateIndex(t, db, p, goodOp, svc)
	seedIndexDocument(t, db, p, "numbers", "one", `{"n":1}`)
	if _, err = db.Exec(`INSERT INTO db_documents(project_id,collection,doc_id,path,data)VALUES($1,'numbers','equivalent','numbers/equivalent','{"n":"1.0"}')`, p); err == nil {
		t.Fatal("normalized numeric unique bypass")
	}
	if _, err = db.Exec(`INSERT INTO db_documents(project_id,collection,doc_id,path,data)VALUES($1,'numbers','invalid','numbers/invalid','{"n":"not-a-number"}')`, p); err == nil || !strings.Contains(err.Error(), "INDEX_VALUE_INVALID") {
		t.Fatal("invalid values bypass typed unique", err)
	}
	// Missing/null values intentionally do not participate in unique tuples.
	seedIndexDocument(t, db, p, "numbers", "missing", `{}`)
	seedIndexDocument(t, db, p, "numbers", "null", `{"n":null}`)
	index, err := svc.Get(ctx, p, goodID)
	if err != nil || !index.ConstraintEnforced {
		t.Fatal("unique state missing", err)
	}
}
func TestPROG14RebuildPreservesOldGoodAndDeleteRetiresAfterActivation(t *testing.T) {
	db, p, svc, _ := indexesPG(t)
	ctx := context.Background()
	seedIndexDocument(t, db, p, "items", "one", `{"title":"alpha"}`)
	id, op := declareIndex(t, db, p, svc, &model.Index{Name: "idx_title", Collection: "items", IndexType: model.IndexTypeSingleField, Fields: []model.IndexField{{Field: "title", Type: "string", Order: "asc"}}})
	activateIndex(t, db, p, op, svc)
	old, err := svc.Get(ctx, p, id)
	if err != nil {
		t.Fatal(err)
	}
	rebuild := uuid.New()
	expected := old.Revision
	if err = indexTx(t, db, func(tx *sql.Tx) error {
		_, err := svc.EnqueueTx(ctx, tx, p, rebuild, &model.Index{ID: id}, &expected, "rebuild")
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if err = svc.Prepare(ctx, p, rebuild); err != nil {
		t.Fatal(err)
	}
	if !physicalExists(t, db, old.PhysicalNames[0]) {
		t.Fatal("old good index removed during prepare")
	}
	if err = svc.Abort(ctx, p, rebuild); err != nil {
		t.Fatal(err)
	}
	if !physicalExists(t, db, old.PhysicalNames[0]) {
		t.Fatal("abort dropped prior good generation")
	}
	// Invalid existing values reject a replacement without disabling last good.
	seedIndexDocument(t, db, p, "items", "mixed", `{"title":42}`)
	failedOp := uuid.New()
	if err = indexTx(t, db, func(tx *sql.Tx) error {
		_, err := svc.EnqueueTx(ctx, tx, p, failedOp, &model.Index{ID: id}, &expected, "rebuild")
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if err = svc.Prepare(ctx, p, failedOp); err == nil || err.Error() != "INDEX_VALUE_INVALID" {
		t.Fatal("mixed data rebuild must fail safely", err)
	}
	still, err := svc.Get(ctx, p, id)
	if err != nil || still.Generation != old.Generation || !still.PhysicalVerified || still.State != "ready" {
		t.Fatal("failed replacement lost old good", err)
	}
	deletion := uuid.New()
	if err = indexTx(t, db, func(tx *sql.Tx) error {
		_, err := svc.EnqueueTx(ctx, tx, p, deletion, &model.Index{ID: id}, &expected, "delete")
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if err = svc.Prepare(ctx, p, deletion); err != nil {
		t.Fatal(err)
	}
	if !physicalExists(t, db, old.PhysicalNames[0]) {
		t.Fatal("delete preparation weakened physical index")
	}
	if err = indexTx(t, db, func(tx *sql.Tx) error { return svc.ActivateTx(ctx, tx, p, deletion) }); err != nil {
		t.Fatal(err)
	}
	if !physicalExists(t, db, old.PhysicalNames[0]) {
		t.Fatal("metadata activation unexpectedly executed DDL")
	}
	if err = svc.Retire(ctx, p, deletion); err != nil {
		t.Fatal(err)
	}
	if physicalExists(t, db, old.PhysicalNames[0]) {
		t.Fatal("approved deletion did not retire physical index")
	}
	var docs int
	if err = db.QueryRow(`SELECT count(*) FROM db_documents WHERE project_id=$1`, p).Scan(&docs); err != nil || docs != 2 {
		t.Fatal("index deletion changed documents", err)
	}
}
func TestPROG14PreparationAuthorityTenantIsolationAndConcurrentLease(t *testing.T) {
	db, p, svc, _ := indexesPG(t)
	ctx := context.Background()
	id, op := declareIndex(t, db, p, svc, &model.Index{Name: "idx_title", Collection: "items", IndexType: model.IndexTypeSingleField, Fields: []model.IndexField{{Field: "title", Type: "string", Order: "asc"}}})
	svc.SetPreparationAuthorizer(nil)
	if err := svc.Prepare(ctx, p, op); !errors.Is(err, model.ErrIndexUnauthorized) {
		t.Fatal("unqualified worker prepared DDL", err)
	}
	other := uuid.New()
	if _, err := db.Exec(`INSERT INTO projects(id)VALUES($1)`, other); err != nil {
		t.Fatal(err)
	}
	svc.SetPreparationAuthorizer(func(context.Context, uuid.UUID, uuid.UUID) error { return nil })
	if err := svc.Prepare(ctx, other, op); !errors.Is(err, dbErrors.ErrIndexNotFound) {
		t.Fatal("foreign operation prepared", err)
	}
	one := int64(1)
	if err := indexTx(t, db, func(tx *sql.Tx) error {
		_, err := svc.EnqueueTx(ctx, tx, other, uuid.New(), &model.Index{ID: id}, &one, "delete")
		return err
	}); !errors.Is(err, dbErrors.ErrIndexNotFound) {
		t.Fatal("known foreign UUID lifecycle mutation", err)
	}
	started := make(chan struct{})
	release := make(chan struct{})
	var calls atomic.Int32
	svc.SetPreparationAuthorizer(func(context.Context, uuid.UUID, uuid.UUID) error {
		if calls.Add(1) == 2 {
			close(started)
			<-release
		}
		return nil
	})
	first := make(chan error, 1)
	go func() { first <- svc.Prepare(ctx, p, op) }()
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("first worker did not claim session")
	}
	err := svc.Prepare(ctx, p, op)
	close(release)
	if !errors.Is(err, model.ErrIndexQuota) {
		t.Fatal("second worker entered same durable job", err)
	}
	if err = <-first; err != nil {
		t.Fatal(err)
	}
}
func TestPROG14TTLActivationRequiresAuthoritativeCallbackAndPausedSchedule(t *testing.T) {
	db, p, svc, _ := indexesPG(t)
	ctx := context.Background()
	expiry := int64(0)
	id, op := declareIndex(t, db, p, svc, &model.Index{Name: "expiry", Collection: "items", IndexType: model.IndexTypeTTL, Fields: []model.IndexField{{Field: "expires", Type: "timestamp", Order: "asc"}}, ExpireAfterSeconds: &expiry, TTL: &model.IndexTTL{State: "paused", GraceSeconds: 86400}})
	activateIndex(t, db, p, op, svc)
	idx, err := svc.Get(ctx, p, id)
	if err != nil {
		t.Fatal(err)
	}
	settings := model.IndexTTL{State: "active", GraceSeconds: 86400}
	if err = indexTx(t, db, func(tx *sql.Tx) error { return svc.UpdateTTLTx(ctx, tx, p, uuid.New(), id, idx.Revision, settings) }); !errors.Is(err, model.ErrTTLDeleterUnavailable) {
		t.Fatal("TTL activated without authoritative delete capability", err)
	}
	if n, err := svc.RunTTLBatch(ctx, p, id, 100); n != 0 || !errors.Is(err, model.ErrTTLDeleterUnavailable) {
		t.Fatal("unwired TTL worker silently pretended success")
	}
	// This controlled callback is a fixture, not production DocumentService proof.
	var callbacks int
	svc.SetTTLDeleter(func(ctx context.Context, tx *sql.Tx, project uuid.UUID, col, doc string, version int64, expires time.Time, index uuid.UUID, revision int64, generation int) error {
		callbacks++
		if project != p || col != "items" || doc != "expired" || index != id || revision != idx.Revision+1 {
			return errors.New("wrong installed TTL authority")
		}
		result, err := tx.ExecContext(ctx, `UPDATE db_documents SET is_deleted=TRUE,version=version+1 WHERE project_id=$1 AND collection=$2 AND doc_id=$3 AND version=$4 AND NOT is_deleted`, project, col, doc, version)
		if err != nil {
			return err
		}
		n, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if n != 1 {
			return errors.New("TTL row version mismatch")
		}
		return nil
	})
	now := time.Now().UTC()
	past := now.Add(-72 * time.Hour).Format(time.RFC3339)
	future := now.Add(72 * time.Hour).Format(time.RFC3339)
	seedIndexDocument(t, db, p, "items", "expired", fmt.Sprintf(`{"expires":%q}`, past))
	seedIndexDocument(t, db, p, "items", "refreshed", fmt.Sprintf(`{"expires":%q}`, past))
	seedIndexDocument(t, db, p, "items", "future", fmt.Sprintf(`{"expires":%q}`, future))
	if _, err = db.Exec(`UPDATE db_documents SET updated_at=NOW()-INTERVAL '72 hours' WHERE project_id=$1 AND doc_id IN ('expired','future')`, p); err != nil {
		t.Fatal(err)
	}
	settings.CatchUpThrough = &now
	if err = indexTx(t, db, func(tx *sql.Tx) error { return svc.UpdateTTLTx(ctx, tx, p, uuid.New(), id, idx.Revision, settings) }); err != nil {
		t.Fatal(err)
	}
	if n, err := svc.RunTTLBatch(ctx, p, id, 100); err != nil || n != 1 || callbacks != 1 {
		t.Fatalf("TTL bounded fixture callback n=%d count=%d err=%v", n, callbacks, err)
	}
	if n, err := svc.RunTTLBatch(ctx, p, id, 100); err != nil || n != 0 || callbacks != 1 {
		t.Fatal("TTL restart/retry duplicated callback", err)
	}
	current, err := svc.Get(ctx, p, id)
	if err != nil {
		t.Fatal(err)
	}
	if err = indexTx(t, db, func(tx *sql.Tx) error {
		return svc.UpdateTTLTx(ctx, tx, p, uuid.New(), id, current.Revision, model.IndexTTL{State: "paused", GraceSeconds: 86400})
	}); err != nil {
		t.Fatal(err)
	}
	if n, err := svc.RunTTLBatch(ctx, p, id, 100); n != 0 || !errors.Is(err, model.ErrIndexPreparationRequired) {
		t.Fatal("paused schedule executed", err)
	}
}
func TestPROG14CompilerStrictTypesOrdersAndInjectionBoundaries(t *testing.T) {
	base := model.Index{Name: "valid", Collection: "items", IndexType: model.IndexTypeSingleField, Fields: []model.IndexField{{Field: "x", Type: "string", Order: "asc"}}}
	for _, kind := range []string{"string", "number", "boolean", "timestamp"} {
		for _, order := range []string{"asc", "desc"} {
			copy := base
			copy.Fields = []model.IndexField{{Field: "nested.x", Type: kind, Order: order}}
			if err := indexengine.Validate(&copy); err != nil {
				t.Fatalf("%s/%s rejected: %v", kind, order, err)
			}
		}
	}
	for _, field := range []model.IndexField{{Field: "x'); DROP TABLE db_documents; --", Type: "string", Order: "asc"}, {Field: "x", Type: "sql", Order: "asc"}, {Field: "x", Type: "string", Order: "SIDEWAYS"}, {Field: "x", Type: "number"}} {
		copy := base
		copy.Fields = []model.IndexField{field}
		if err := indexengine.Validate(&copy); err == nil {
			t.Fatal("invalid index definition accepted")
		}
	}
}

var _ repository.IndexPreparationAuthorizer = func(context.Context, uuid.UUID, uuid.UUID) error { return nil }

func TestPROG14QueryCompilerMatchesPhysicalPlansAndLegacyOrdering(t *testing.T) {
	db, p, svc, _ := indexesPG(t)
	ctx := context.Background()
	if _, err := db.Exec(`INSERT INTO db_documents(project_id,collection,doc_id,path,data) SELECT $1,'items',i::text,'items/'||i::text,jsonb_build_object('n',i%1000,'body',CASE WHEN i=1 THEN 'rare needle token' ELSE 'common content' END) FROM generate_series(1,4000)i`, p); err != nil {
		t.Fatal(err)
	}
	numeric, numericOp := declareIndex(t, db, p, svc, &model.Index{Name: "numeric", Collection: "items", IndexType: model.IndexTypeSingleField, Fields: []model.IndexField{{Field: "n", Type: "number", Order: "asc"}}})
	activateIndex(t, db, p, numericOp, svc)
	text, textOp := declareIndex(t, db, p, svc, &model.Index{Name: "fulltext", Collection: "items", IndexType: model.IndexTypeText, Fields: []model.IndexField{{Field: "body", Type: "string"}}})
	activateIndex(t, db, p, textOp, svc)
	nIndex, err := svc.Get(ctx, p, numeric)
	if err != nil {
		t.Fatal(err)
	}
	tIndex, err := svc.Get(ctx, p, text)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(`ANALYZE db_documents`); err != nil {
		t.Fatal(err)
	}
	// A single fixture connection forces index eligibility for structural evidence.
	// This is actual EXPLAIN ANALYZE, not a claim about normal planner choices.
	db.SetMaxOpenConns(1)
	if _, err = db.Exec(`SET enable_seqscan=off`); err != nil {
		t.Fatal(err)
	}
	queries := []struct {
		name     string
		q        model.Query
		physical string
	}{
		{"guarded numeric range", model.Query{Collection: "items", Where: []model.QueryFilter{{Field: "n", Operator: model.OpGreaterThan, Value: 995}}, Limit: 100, Explain: true}, nIndex.PhysicalNames[0]},
		{"legacy text equality", model.Query{Collection: "items", Where: []model.QueryFilter{{Field: "n", Operator: model.OpEqual, Value: 5}}, Limit: 100, Explain: true}, nIndex.PhysicalNames[1]},
		{"explicit keyset tie-breaker", model.Query{Collection: "items", Where: []model.QueryFilter{{Field: "n", Operator: model.OpEqual, Value: 5}}, OrderBy: []model.QueryOrderBy{{Field: "n", Direction: "asc"}}, StartAfter: &model.QueryCursor{DocumentID: "1005"}, Limit: 100, Explain: true}, nIndex.PhysicalNames[1]},
		{"English full-text", model.Query{Collection: "items", Where: []model.QueryFilter{{Field: "body", Operator: model.OpTextSearch, Value: "needle"}}, Limit: 100, Explain: true}, tIndex.PhysicalNames[0]},
	}
	repo := repository.NewQueryRepository(db)
	for _, tc := range queries {
		t.Run(tc.name, func(t *testing.T) {
			result, err := repo.Execute(ctx, p, &tc.q)
			if err != nil {
				t.Fatal(err)
			}
			if result.Explain == nil {
				t.Fatal("missing real plan")
			}
			raw, err := json.Marshal(result.Explain.RawPlan)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(raw), tc.physical) {
				t.Fatalf("intended physical expression not used: %s", raw)
			}
			if len(result.Documents) == 0 {
				t.Fatal("query returned no fixture rows")
			}
		})
	}
	if _, err = db.Exec(`SET enable_seqscan=on`); err != nil {
		t.Fatal(err)
	}
	seedIndexDocument(t, db, p, "lexical", "ten", `{"n":10}`)
	seedIndexDocument(t, db, p, "lexical", "two", `{"n":2}`)
	result, err := repo.Execute(ctx, p, &model.Query{Collection: "lexical", OrderBy: []model.QueryOrderBy{{Field: "n", Direction: "asc"}}, Limit: 10})
	if err != nil || len(result.Documents) != 2 || result.Documents[0].DocID != "ten" || result.Documents[1].DocID != "two" {
		t.Fatal("legacy custom ordering silently became numeric", err)
	}
}
func TestPROG14UniqueConcurrentWritersAndTypedRepositoryErrors(t *testing.T) {
	db, p, svc, _ := indexesPG(t)
	ctx := context.Background()
	_, op := declareIndex(t, db, p, svc, &model.Index{Name: "unique_n", Collection: "items", IndexType: model.IndexTypeUnique, Fields: []model.IndexField{{Field: "n", Type: "number", Order: "asc"}}})
	activateIndex(t, db, p, op, svc)
	repo := repository.NewDocumentRepository(db)
	results := make(chan error, 2)
	for _, id := range []string{"one", "two"} {
		go func(id string) {
			_, err := repo.Create(ctx, &model.Document{ProjectID: p, Collection: "items", DocID: id, Path: "items/" + id, Data: map[string]interface{}{"n": 1}})
			results <- err
		}(id)
	}
	successes, conflicts := 0, 0
	for i := 0; i < 2; i++ {
		err := <-results
		if err == nil {
			successes++
			continue
		}
		var coded *dbErrors.DatabaseError
		if !errors.As(err, &coded) || coded.Code != "UNIQUE_CONFLICT" || coded.StatusCode != 409 {
			t.Fatalf("unsafe unique writer error: %v", err)
		}
		conflicts++
	}
	if successes != 1 || conflicts != 1 {
		t.Fatal("DB uniqueness did not fence race")
	}
	_, err := repo.Create(ctx, &model.Document{ProjectID: p, Collection: "items", DocID: "invalid", Path: "items/invalid", Data: map[string]interface{}{"n": "invalid"}})
	var coded *dbErrors.DatabaseError
	if !errors.As(err, &coded) || coded.Code != "INDEX_VALUE_INVALID" || coded.StatusCode != 422 {
		t.Fatal("invalid managed value not typed", err)
	}
	var winner string
	if err = db.QueryRow(`SELECT doc_id FROM db_documents WHERE project_id=$1 AND collection='items' AND NOT is_deleted LIMIT 1`, p).Scan(&winner); err != nil {
		t.Fatal(err)
	}
	if _, err = repo.Create(ctx, &model.Document{ProjectID: p, Collection: "items", DocID: winner, Path: "items/" + winner, Data: map[string]interface{}{"n": 2}}); !errors.Is(err, dbErrors.ErrDocumentExists) {
		t.Fatal("existing document-ID conflict contract changed", err)
	}
	if _, err = repo.Create(ctx, &model.Document{ProjectID: p, Collection: "items", DocID: "other", Path: "items/other", Data: map[string]interface{}{"n": 2}}); err != nil {
		t.Fatal(err)
	}
	if _, err = repo.Patch(ctx, p, "items/other", map[string]interface{}{"n": 1}, nil); !errors.As(err, &coded) || coded.Code != "UNIQUE_CONFLICT" {
		t.Fatal("patch unique error not typed", err)
	}
	if err = repo.SoftDelete(ctx, p, "items/"+winner, nil); err != nil {
		t.Fatal(err)
	}
	if _, err = repo.Create(ctx, &model.Document{ProjectID: p, Collection: "items", DocID: "replacement", Path: "items/replacement", Data: map[string]interface{}{"n": 1}}); err != nil {
		t.Fatal(err)
	}
	if _, err = repo.Restore(ctx, p, "items/"+winner); !errors.As(err, &coded) || coded.Code != "UNIQUE_CONFLICT" {
		t.Fatal("restore unique error not typed", err)
	}

}
func TestPROG14RevocationCleanupAndRecoveryRequiredResidual(t *testing.T) {
	for _, cancelCleanup := range []bool{false, true} {
		t.Run(fmt.Sprint(cancelCleanup), func(t *testing.T) {
			db, p, svc, _ := indexesPG(t)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			_, op := declareIndex(t, db, p, svc, &model.Index{Name: "numeric", Collection: "items", IndexType: model.IndexTypeSingleField, Fields: []model.IndexField{{Field: "n", Type: "number", Order: "asc"}}})
			calls := 0
			svc.SetPreparationAuthorizer(func(context.Context, uuid.UUID, uuid.UUID) error {
				calls++
				if calls == 4 {
					if cancelCleanup {
						cancel()
						return context.Canceled
					}
					return model.ErrIndexUnauthorized
				}
				return nil
			})
			err := svc.Prepare(ctx, p, op)
			if cancelCleanup {
				if !errors.Is(err, model.ErrIndexRecoveryRequired) {
					t.Fatal("cancelled cleanup residual not reported", err)
				}
			} else if err == nil || err.Error() != "INDEX_PREPARATION_UNAUTHORIZED" {
				t.Fatal("revocation not enforced between physical builds", err)
			}
			jobs, err := svc.Jobs(context.Background(), p, op)
			if err != nil {
				t.Fatal(err)
			}
			if cancelCleanup {
				if jobs[0].State != "recovery_required" || !physicalExists(t, db, jobs[0].PhysicalNames[0]) {
					t.Fatal("actual residual missing from recovery state")
				}
			} else {
				for _, name := range jobs[0].PhysicalNames {
					if physicalExists(t, db, name) {
						t.Fatal("revocation cleanup left unreported index")
					}
				}
			}
			if err = svc.Abort(context.Background(), p, op); err != nil {
				t.Fatal(err)
			}
			for _, name := range jobs[0].PhysicalNames {
				if physicalExists(t, db, name) {
					t.Fatal("recovery did not remove unactivated candidate")
				}
			}
		})
	}
}
func TestPROG14QuotaAndPresentPhysicalStatus(t *testing.T) {
	db, p, svc, _ := indexesPG(t)
	ctx := context.Background()
	id, op := declareIndex(t, db, p, svc, &model.Index{Name: "first", Collection: "items", IndexType: model.IndexTypeSingleField, Fields: []model.IndexField{{Field: "a", Type: "string", Order: "asc"}}})
	activateIndex(t, db, p, op, svc)
	verified, err := svc.Status(ctx, p, id)
	if err != nil || !verified.PhysicalVerified {
		t.Fatal("actual valid status missing", err)
	}
	var schema string
	if err = db.QueryRow(`SELECT current_schema()`).Scan(&schema); err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(`DROP INDEX ` + indexengine.QuoteIdentifier(schema) + "." + indexengine.QuoteIdentifier(verified.PhysicalNames[0])); err != nil {
		t.Fatal(err)
	}
	invalid, err := svc.Status(ctx, p, id)
	if err != nil || invalid.PhysicalVerified || invalid.State != "failed" {
		t.Fatal("status repeated stale readiness", err)
	}
	for i := 1; i < 50; i++ {
		declareIndex(t, db, p, svc, &model.Index{Name: fmt.Sprintf("index_%d", i), Collection: "items", IndexType: model.IndexTypeSingleField, Fields: []model.IndexField{{Field: fmt.Sprintf("field_%d", i), Type: "string", Order: "asc"}}})
	}
	zero := int64(0)
	err = indexTx(t, db, func(tx *sql.Tx) error {
		_, err := svc.EnqueueTx(ctx, tx, p, uuid.New(), &model.Index{Name: "over_quota", Collection: "items", IndexType: model.IndexTypeSingleField, Fields: []model.IndexField{{Field: "over", Type: "string", Order: "asc"}}}, &zero, "create")
		return err
	})
	if !errors.Is(err, model.ErrIndexQuota) {
		t.Fatal("logical index quota not enforced", err)
	}
}

func TestPROG14NativeTTLDeletesAuditHistoryUsageAndDurableOutboxAtomically(t *testing.T) {
	db, p, svc, svcs := indexesPG(t)
	ctx := context.Background()
	m := svcs.Collection.(service.ManagedCollectionService)
	provision(t, db, p, m, "items")
	native := svcs.Document.(service.TransactionalDocumentService)
	svc.SetTTLDeleter(native.DeleteExpiredTx)
	expiry := int64(0)
	id, op := declareIndex(t, db, p, svc, &model.Index{Name: "expiry", Collection: "items", IndexType: model.IndexTypeTTL, Fields: []model.IndexField{{Field: "expires", Type: "timestamp", Order: "asc"}}, ExpireAfterSeconds: &expiry, TTL: &model.IndexTTL{State: "paused", GraceSeconds: 86400}})
	activateIndex(t, db, p, op, svc)
	now := time.Now().UTC()
	past := now.Add(-72 * time.Hour).Format(time.RFC3339)
	seedIndexDocument(t, db, p, "items", "expired", fmt.Sprintf(`{"expires":%q,"user_id":"owner"}`, past))
	if _, err := db.Exec(`UPDATE db_documents SET updated_at=NOW()-INTERVAL '72 hours' WHERE project_id=$1`, p); err != nil {
		t.Fatal(err)
	}
	idx, err := svc.Get(ctx, p, id)
	if err != nil {
		t.Fatal(err)
	}
	if err = indexTx(t, db, func(tx *sql.Tx) error {
		return svc.UpdateTTLTx(ctx, tx, p, uuid.New(), id, idx.Revision, model.IndexTTL{State: "active", GraceSeconds: 86400, CatchUpThrough: &now})
	}); err != nil {
		t.Fatal(err)
	}
	// Failure in the final outbox write must undo document/history/audit/usage.
	if _, err = db.Exec(`ALTER TABLE db_document_realtime_outbox RENAME TO unavailable_outbox`); err != nil {
		t.Fatal(err)
	}
	if _, err = svc.RunTTLBatch(ctx, p, id, 100); err == nil {
		t.Fatal("missing durable outbox falsely succeeded")
	}
	if _, err = db.Exec(`ALTER TABLE unavailable_outbox RENAME TO db_document_realtime_outbox`); err != nil {
		t.Fatal(err)
	}
	var deleted bool
	var history, audit, usage int
	if err = db.QueryRow(`SELECT is_deleted FROM db_documents WHERE project_id=$1 AND doc_id='expired'`, p).Scan(&deleted); err != nil || deleted {
		t.Fatal("failed callback did not rollback document", err)
	}
	if err = db.QueryRow(`SELECT (SELECT count(*) FROM db_document_history WHERE project_id=$1),(SELECT count(*) FROM db_audit_logs WHERE project_id=$1 AND metadata->>'reason'='ttl'),COALESCE((SELECT sum(deletes) FROM db_usage_daily WHERE project_id=$1),0)`, p).Scan(&history, &audit, &usage); err != nil || history != 0 || audit != 0 || usage != 0 {
		t.Fatal("failed callback left partial evidence", err)
	}
	if n, err := svc.RunTTLBatch(ctx, p, id, 100); err != nil || n != 1 {
		t.Fatal("native TTL callback failed", n, err)
	}
	var outbox int
	if err = db.QueryRow(`SELECT (SELECT count(*) FROM db_document_history WHERE project_id=$1),(SELECT count(*) FROM db_audit_logs WHERE project_id=$1 AND metadata->>'reason'='ttl'),COALESCE((SELECT sum(deletes) FROM db_usage_daily WHERE project_id=$1),0),(SELECT count(*) FROM db_document_realtime_outbox WHERE project_id=$1)`, p).Scan(&history, &audit, &usage, &outbox); err != nil || history != 1 || audit != 1 || usage != 1 || outbox != 1 {
		t.Fatalf("native delete evidence %d/%d/%d/%d err=%v", history, audit, usage, outbox, err)
	}
	if n, err := svc.RunTTLBatch(ctx, p, id, 100); err != nil || n != 0 {
		t.Fatal("repeat tick duplicated delete", n, err)
	}
	if _, err = native.DrainRealtimeOutbox(ctx, 50, nil); err == nil {
		t.Fatal("missing publisher falsely acknowledged outbox")
	}
	// Simulate publish accepted but process/request cancelled before DB ack.
	dispatchCtx, cancel := context.WithCancel(ctx)
	var first uuid.UUID
	if n, err := native.DrainRealtimeOutbox(dispatchCtx, 50, func(_ context.Context, event *repository.DocumentRealtimeEvent) error {
		first = event.ID
		if event.ProjectID != p || event.Document.DocID != "expired" || !event.Document.IsDeleted || event.Document.Version != 2 {
			t.Fatal("wrong native outbox snapshot")
		}
		cancel()
		return nil
	}); err == nil || n != 0 {
		t.Fatal("cancelled ack falsely marked delivered", n, err)
	}
	if _, err = db.Exec(`UPDATE db_document_realtime_outbox SET lease_until=NOW()-INTERVAL '1 second' WHERE project_id=$1`, p); err != nil {
		t.Fatal(err)
	}
	if n, err := native.DrainRealtimeOutbox(ctx, 50, func(_ context.Context, event *repository.DocumentRealtimeEvent) error {
		if event.ID != first {
			t.Fatal("outbox retry lost stable event identity")
		}
		return nil
	}); err != nil || n != 1 {
		t.Fatal("outbox retry failed", n, err)
	}
	if n, err := native.DrainRealtimeOutbox(ctx, 50, func(context.Context, *repository.DocumentRealtimeEvent) error {
		t.Fatal("acknowledged event sent again")
		return nil
	}); err != nil || n != 0 {
		t.Fatal("outbox ack was not durable", n, err)
	}
}
func TestPROG14NativeTTLRechecksExpiryVersionGenerationProjectAndPause(t *testing.T) {
	db, p, svc, svcs := indexesPG(t)
	ctx := context.Background()
	m := svcs.Collection.(service.ManagedCollectionService)
	c := provision(t, db, p, m, "items")
	native := svcs.Document.(service.TransactionalDocumentService)
	svc.SetTTLDeleter(native.DeleteExpiredTx)
	expiry := int64(0)
	id, op := declareIndex(t, db, p, svc, &model.Index{Name: "expiry", Collection: "items", IndexType: model.IndexTypeTTL, Fields: []model.IndexField{{Field: "expires", Type: "timestamp", Order: "asc"}}, ExpireAfterSeconds: &expiry, TTL: &model.IndexTTL{State: "paused", GraceSeconds: 86400}})
	activateIndex(t, db, p, op, svc)
	now := time.Now().UTC()
	pastTime := now.Add(-72 * time.Hour).Truncate(time.Second)
	past := pastTime.Format(time.RFC3339)
	future := now.Add(72 * time.Hour).Format(time.RFC3339)
	seedIndexDocument(t, db, p, "items", "extended", fmt.Sprintf(`{"expires":%q}`, past))
	if _, err := db.Exec(`UPDATE db_documents SET updated_at=NOW()-INTERVAL '72 hours' WHERE project_id=$1`, p); err != nil {
		t.Fatal(err)
	}
	idx, err := svc.Get(ctx, p, id)
	if err != nil {
		t.Fatal(err)
	}
	if err = indexTx(t, db, func(tx *sql.Tx) error {
		return svc.UpdateTTLTx(ctx, tx, p, uuid.New(), id, idx.Revision, model.IndexTTL{State: "active", GraceSeconds: 86400, CatchUpThrough: &now})
	}); err != nil {
		t.Fatal(err)
	}
	idx, err = svc.Get(ctx, p, id)
	if err != nil {
		t.Fatal(err)
	}
	// Expiry extension committed after a job remembered the original expiry.
	if _, err = db.Exec(`UPDATE db_documents SET data=jsonb_set(data,'{expires}',to_jsonb($2::text)) WHERE project_id=$1 AND doc_id='extended'`, p, future); err != nil {
		t.Fatal(err)
	}
	if err = indexTx(t, db, func(tx *sql.Tx) error {
		return native.DeleteExpiredTx(ctx, tx, p, "items", "extended", 1, pastTime, id, idx.Revision, idx.Generation)
	}); !errors.Is(err, model.ErrIndexVersionConflict) {
		t.Fatal("stale expiry deleted extended document", err)
	}
	if err = indexTx(t, db, func(tx *sql.Tx) error {
		return native.DeleteExpiredTx(ctx, tx, p, "items", "extended", 1, pastTime, id, idx.Revision, idx.Generation+1)
	}); !errors.Is(err, model.ErrIndexVersionConflict) {
		t.Fatal("wrong physical generation accepted", err)
	}
	if err = indexTx(t, db, func(tx *sql.Tx) error {
		return native.DeleteExpiredTx(ctx, tx, p, "items", "extended", 2, pastTime, id, idx.Revision, idx.Generation)
	}); !errors.Is(err, model.ErrIndexVersionConflict) {
		t.Fatal("wrong document version accepted", err)
	}
	if _, err = db.Exec(`UPDATE projects SET status='paused' WHERE id=$1`, p); err != nil {
		t.Fatal(err)
	}
	if _, err = svc.RunTTLBatch(ctx, p, id, 100); !errors.Is(err, model.ErrIndexUnauthorized) {
		t.Fatal("paused project retained TTL execution authority", err)
	}
	if _, err = db.Exec(`UPDATE projects SET status='active' WHERE id=$1`, p); err != nil {
		t.Fatal(err)
	}
	// Collection deletion and scheduler pause share one graph transaction. Root
	// wires this helper into the normal management collection adapter.
	if err = indexTx(t, db, func(tx *sql.Tx) error {
		if err := repository.PauseCollectionTTLTx(ctx, tx, p, c.Path); err != nil {
			return err
		}
		_, err := m.SoftDeleteTx(ctx, tx, p, c.Path, c.ManagedRevision, c.Name, "test:owner")
		return err
	}); err != nil {
		t.Fatal(err)
	}
	paused, err := svc.Get(ctx, p, id)
	if err != nil || paused.TTL.State != "paused" {
		t.Fatal("collection delete did not fence installed schedule", err)
	}
	if _, err = svc.RunTTLBatch(ctx, p, id, 100); err == nil {
		t.Fatal("deleted collection executed TTL")
	}
	if err = indexTx(t, db, func(tx *sql.Tx) error {
		_, err := m.RestoreTx(ctx, tx, p, c.Path, c.ManagedRevision+1, "test:owner")
		return err
	}); err != nil {
		t.Fatal(err)
	}
	restored, err := svc.Get(ctx, p, id)
	if err != nil || restored.TTL.State != "paused" {
		t.Fatal("collection restore reactivated old destructive schedule", err)
	}
}

func TestPROG14StructuredMissingIndexUsesRealThresholdWithoutChangingLegacyGate(t *testing.T) {
	db, p, idx, svcs := indexesPG(t)
	ctx := context.Background()
	c := provision(t, db, p, svcs.Collection.(service.ManagedCollectionService), "large")
	if _, err := db.Exec(`INSERT INTO db_documents(project_id,collection,doc_id,path,data)SELECT $1,'large',i::text,'large/'||i::text,jsonb_build_object('n',i) FROM generate_series(1,1001)i;`, p); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE db_collections SET document_count=1001 WHERE project_id=$1 AND path='large'`, p); err != nil {
		t.Fatal(err)
	}
	request := &dto.QueryRequest{Collection: "large", Where: []dto.WhereClause{{Field: "n", Operator: ">", Value: 998}}, Limit: 100}
	_, err := svcs.Query.Execute(ctx, p, request)
	var coded *dbErrors.DatabaseError
	if !errors.As(err, &coded) || coded.Code != "INDEX_REQUIRED" || coded.StatusCode != 400 || coded.Message != dbErrors.NewIndexRequiredError("large", "n").Message {
		t.Fatal("real missing-index threshold contract changed", err)
	}
	spec := coded.Details["suggested_index"].(map[string]interface{})
	if spec["collection_id"] != c.ID.String() || coded.Details["supported"] != true || coded.Details["full_coverage"] != false || coded.Details["validation_required"] != true {
		t.Fatal("real threshold omitted qualified official suggestion")
	}
	// Legacy metadata readiness remains its historical threshold signal; it is
	// explicitly not physical proof and is never auto-converted to managed unique/TTL.
	legacy, err := idx.Create(ctx, p, &model.Index{Name: "legacy_n", Collection: "large", IndexType: model.IndexTypeSingleField, Fields: []model.IndexField{{Field: "n", Type: "number", Order: "asc"}}})
	if err != nil {
		t.Fatal(err)
	}
	if err = idx.Enable(ctx, p, legacy.ID); err != nil {
		t.Fatal(err)
	}
	result, err := svcs.Query.Execute(ctx, p, request)
	if err != nil || len(result.Documents) != 3 {
		t.Fatal("legacy catalog threshold compatibility changed", err)
	}
	metadata, err := idx.Get(ctx, p, legacy.ID)
	if err != nil || metadata.PhysicalVerified || metadata.ImplementationState != "legacy_definition" {
		t.Fatal("legacy catalog was falsely upgraded to physical proof", err)
	}
}
