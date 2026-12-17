package repository

import (
	"context"
	"database/sql"
	"errors"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
	"superso.io/core/internal/modules/database/indexengine"
	dbmigrations "superso.io/core/internal/modules/database/migrations"
	"superso.io/core/internal/modules/database/model"
)

func ddlCancellationPG(t *testing.T) (*database.DB, uuid.UUID, *indexRepository) {
	t.Helper()
	raw := os.Getenv("PROG14_INDEXES_TEST_DSN")
	if raw == "" {
		t.Skip("explicit workspace PROG14_INDEXES_TEST_DSN required")
	}
	u, e := url.Parse(raw)
	if e != nil || u.Scheme != "postgres" || u.Host != "" || u.User != nil || u.Path != "/prog14_indexes" || u.Query().Get("host") != "/Users/abdullahi/Desktop/superso_live/.run/p10/socket" || u.Query().Get("port") != "55510" || u.Query().Get("user") != "postgres" {
		t.Fatal("refusing nonfixture physical cancellation database")
	}
	for key := range u.Query() {
		if key != "host" && key != "port" && key != "user" && key != "sslmode" {
			t.Fatal("unexpected fixture option")
		}
	}
	admin, e := database.Connect(raw)
	if e != nil {
		t.Fatal("workspace fixture unavailable")
	}
	schema := "ddl_cancel_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if _, e = admin.Exec(`CREATE SCHEMA ` + schema); e != nil {
		admin.Close()
		t.Fatal(e)
	}
	q := u.Query()
	q.Set("search_path", schema)
	u.RawQuery = q.Encode()
	db, e := database.Connect(u.String())
	if e != nil {
		admin.Exec(`DROP SCHEMA ` + schema + ` CASCADE`)
		admin.Close()
		t.Fatal("fixture schema unavailable")
	}
	t.Cleanup(func() { db.Close(); admin.Exec(`DROP SCHEMA ` + schema + ` CASCADE`); admin.Close() })
	if _, e = db.Exec(`CREATE TABLE projects(id UUID PRIMARY KEY,status TEXT NOT NULL DEFAULT 'active')`); e != nil {
		t.Fatal(e)
	}
	p := uuid.New()
	if _, e = db.Exec(`INSERT INTO projects(id)VALUES($1)`, p); e != nil {
		t.Fatal(e)
	}
	for _, m := range dbmigrations.All {
		if _, e = db.Exec(m.SQL); e != nil {
			t.Fatal(e)
		}
	}
	if _, e = NewCollectionRepository(db).Upsert(context.Background(), p, "items", "items", nil); e != nil {
		t.Fatal(e)
	}
	if _, e = db.Exec(`INSERT INTO db_documents(project_id,collection,doc_id,path,data)VALUES($1,'items','one','items/one','{"title":"value"}')`, p); e != nil {
		t.Fatal(e)
	}
	if _, e = db.Exec(`CREATE INDEX fixture_unrelated_document_index ON db_documents(doc_id)`); e != nil {
		t.Fatal(e)
	}
	return db, p, NewIndexRepository(db).(*indexRepository)
}

// These cases cancel actual native PostgreSQL DDL under ordinary table locks.
// No account, role, policy, grant or runtime preflight is changed or probed.
func TestPROG14NativeDDLCancellationRetainsSafeIntentAndAbortCleansBoundArtifact(t *testing.T) {
	for _, partialCatalog := range []bool{false, true} {
		name := "before_catalog_relation_lock"
		lockSQL := `LOCK TABLE db_documents IN SHARE ROW EXCLUSIVE MODE`
		if partialCatalog {
			name = "invalid_catalog_waiting_for_writer"
			lockSQL = `LOCK TABLE db_documents IN ROW EXCLUSIVE MODE`
		}
		t.Run(name, func(t *testing.T) {
			db, p, r := ddlCancellationPG(t)
			ctx, stop := context.WithTimeout(context.Background(), 12*time.Second)
			defer stop()
			idx := &model.Index{ID: uuid.New(), ProjectID: p, Collection: "items", Name: "title", IndexType: model.IndexTypeSingleField, Fields: []model.IndexField{{Field: "title", Type: "string", Order: "asc"}}}
			op := uuid.New()
			zero := int64(0)
			if e := r.inIndexTx(ctx, p, func(tx *sql.Tx) error { _, e := r.EnqueueTx(ctx, tx, p, op, idx, &zero, "create"); return e }); e != nil {
				t.Fatal(e)
			}
			blocker, e := db.BeginTx(ctx, nil)
			if e != nil {
				t.Fatal(e)
			}
			if _, e = blocker.ExecContext(ctx, lockSQL); e != nil {
				blocker.Rollback()
				t.Fatal(e)
			}
			buildCtx, cancelBuild := context.WithCancel(ctx)
			exited := make(chan struct{})
			done := make(chan error, 1)
			t.Cleanup(func() {
				cancelBuild()
				blocker.Rollback()
				select {
				case <-exited:
				case <-time.After(3 * time.Second):
					t.Error("native DDL worker cleanup did not finish")
				}
			})
			go func() {
				defer close(exited)
				done <- r.Prepare(buildCtx, p, op, func(context.Context, uuid.UUID, uuid.UUID) error { return nil })
			}()
			expectedName := indexengine.PhysicalNames(idx.ID, 1, 1)[0]
			// Observe the actual CREATE INDEX CONCURRENTLY statement, not a synthetic
			// callback. Waiting for a writer leaves a real invalid catalog artifact.
			poll := time.NewTicker(10 * time.Millisecond)
			defer poll.Stop()
			waitDeadline := time.NewTimer(3 * time.Second)
			defer waitDeadline.Stop()
			observed := false
			for !observed {
				var waiting, exists, usable bool
				e = db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM pg_stat_activity a WHERE a.datname=current_database() AND a.wait_event_type='Lock' AND a.query LIKE 'CREATE INDEX CONCURRENTLY %' AND position($1 in a.query)>0),EXISTS(SELECT 1 FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace WHERE n.nspname=current_schema() AND c.relname=$1),EXISTS(SELECT 1 FROM pg_index i JOIN pg_class c ON c.oid=i.indexrelid JOIN pg_namespace n ON n.oid=c.relnamespace WHERE n.nspname=current_schema() AND c.relname=$1 AND i.indisvalid AND i.indisready)`, expectedName).Scan(&waiting, &exists, &usable)
				if e != nil {
					t.Fatal(e)
				}
				if waiting && exists == partialCatalog {
					if usable {
						t.Fatal("blocked incomplete artifact falsely usable")
					}
					observed = true
					break
				}
				select {
				case <-poll.C:
				case <-waitDeadline.C:
					t.Fatal("native CIC did not reach designated lock/catalog phase")
				case <-exited:
					t.Fatal("native build exited before cancellation")
				}
			}
			cancelBuild()
			select {
			case e = <-done:
				if !errors.Is(e, model.ErrIndexRecoveryRequired) {
					t.Fatalf("cancelled DDL lost explicit cleanup obligation: %v", e)
				}
			case <-time.After(3 * time.Second):
				t.Fatal("native CIC ignored cancellation")
			}
			jobs, e := r.Jobs(ctx, p, op)
			if e != nil || len(jobs) != 1 {
				t.Fatal("missing durable job", e)
			}
			job := jobs[0]
			if job.State != "recovery_required" || job.LeaseID != nil || job.LeaseUntil != nil || len(job.PhysicalNames) != 1 || job.PhysicalNames[0] != expectedName {
				t.Fatalf("unsafe failed job bookkeeping %+v", job)
			}
			failed, e := r.Get(ctx, p, idx.ID)
			if e != nil || failed.Generation != 0 || failed.PhysicalVerified || failed.State == "ready" {
				t.Fatal("cancelled build falsely activated/verified", e)
			}
			if e = r.inIndexTx(ctx, p, func(tx *sql.Tx) error {
				return r.ActivateTx(ctx, tx, p, op, func(context.Context, uuid.UUID, uuid.UUID) error { return nil })
			}); e == nil {
				t.Fatal("cancelled candidate activated")
			}
			var exists, usable bool
			if e = db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace WHERE n.nspname=current_schema() AND c.relname=$1),EXISTS(SELECT 1 FROM pg_index i JOIN pg_class c ON c.oid=i.indexrelid JOIN pg_namespace n ON n.oid=c.relnamespace WHERE n.nspname=current_schema() AND c.relname=$1 AND i.indisvalid AND i.indisready)`, expectedName).Scan(&exists, &usable); e != nil || exists != partialCatalog || usable {
				t.Fatal("unexpected cancelled artifact usability", e)
			}
			if e = blocker.Rollback(); e != nil {
				t.Fatal(e)
			}
			if e = r.Abort(ctx, p, op); e != nil {
				t.Fatal(e)
			}
			if e = db.QueryRowContext(ctx, `SELECT to_regclass(quote_ident(current_schema())||'.'||quote_ident($1)) IS NOT NULL`, expectedName).Scan(&exists); e != nil || exists {
				t.Fatal("Abort retained cancelled server artifact", e)
			}
			if e = db.QueryRowContext(ctx, `SELECT to_regclass(quote_ident(current_schema())||'.fixture_unrelated_document_index') IS NOT NULL`).Scan(&exists); e != nil || !exists {
				t.Fatal("Abort removed unrelated artifact", e)
			}
			jobs, e = r.Jobs(ctx, p, op)
			if e != nil || jobs[0].State != "cancelled" {
				t.Fatal("Abort did not settle logical candidate", e)
			}
			failed, e = r.Get(ctx, p, idx.ID)
			if e != nil || failed.State != "cancelled" || failed.PhysicalVerified || failed.Generation != 0 {
				t.Fatal("Abort falsely promoted residual catalog", e)
			}
		})
	}
}
