package repository_test

import (
	"context"
	"database/sql"
	"fmt"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/database"
	"superso.io/core/internal/middleware"
	"superso.io/core/internal/migrations"
	adminMigrations "superso.io/core/internal/modules/admin/migrations"
	"superso.io/core/internal/modules/database/handler"
	"superso.io/core/internal/modules/database/repository"
	"superso.io/core/internal/modules/database/service"
	"superso.io/core/internal/testsupport"
	"superso.io/core/pkg/auth"
)

// Always start an isolated local PostgreSQL cluster: never use DATABASE_URL or
// any existing project. A missing PostgreSQL install produces an explicit skip.
func isolatedPostgres(t *testing.T) *database.DB {
	t.Helper()
	initdb, err := exec.LookPath("initdb")
	if err != nil {
		t.Skip("initdb unavailable: real PostgreSQL integration not run")
	}
	pgctl, err := exec.LookPath("pg_ctl")
	if err != nil {
		t.Skip("pg_ctl unavailable: real PostgreSQL integration not run")
	}
	// Unix socket paths must stay below PostgreSQL's 108-byte limit.
	dir, err := os.MkdirTemp("/tmp", "superso-purge-pg-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	data := filepath.Join(dir, "data")
	if out, err := exec.Command(initdb, "-D", data, "-A", "trust", "-U", "postgres", "--no-locale").CombinedOutput(); err != nil {
		t.Fatalf("isolated initdb: %v: %s", err, out)
	}
	if out, err := exec.Command(pgctl, "-D", data, "-l", filepath.Join(dir, "postgres.log"), "-o", "-F -h '' -k "+dir, "-w", "start").CombinedOutput(); err != nil {
		t.Fatalf("isolated pg_ctl: %v: %s", err, out)
	}
	t.Cleanup(func() { exec.Command(pgctl, "-D", data, "-m", "immediate", "-w", "stop").Run() })
	db, err := sql.Open("pgx", "host="+dir+" user=postgres dbname=postgres sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return &database.DB{DB: db}
}

func TestCollectionPurgeOwnedPostgres(t *testing.T) {
	db := isolatedPostgres(t)
	if err := migrations.NewRunner(db).Run(context.Background(), adminMigrations.All); err != nil {
		t.Fatal(err)
	}
	testsupport.ConfigureDashboardAuth(db)
	execSQL := func(query string, args ...interface{}) {
		t.Helper()
		if _, err := db.Exec(query, args...); err != nil {
			t.Fatal(err)
		}
	}
	execSQL(`CREATE TABLE projects (id uuid PRIMARY KEY, developer_id uuid NOT NULL)`)
	schema, err := os.ReadFile("../migrations/001_database_core.sql")
	if err != nil {
		t.Fatal(err)
	}
	execSQL(string(schema))
	owner, stranger, project, otherProject := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	execSQL(`INSERT INTO admins(id,username,email,password_hash,full_name) VALUES($1,'owner','owner@example.test','fixture','Owner'),($2,'stranger','stranger@example.test','fixture','Stranger')`, owner, stranger)
	execSQL(`INSERT INTO projects VALUES ($1, $2), ($3, $4)`, project, owner, otherProject, stranger)
	seed := func() {
		execSQL(`TRUNCATE db_document_history, db_documents, db_collections, db_audit_logs CASCADE`)
		// 701 direct documents exceeds MaxBatchSize=500. Nested rows include
		// inactive data and a grandchild; prefix siblings and another project
		// must survive, including underscore lookalikes.
		execSQL(`INSERT INTO db_collections (project_id,path,name) VALUES ($1,'test_items','test_items'), ($1,'test_items/a/child','child'), ($1,'test_items/a/child/b/grandchild','grandchild'), ($1,'testXitems','testXitems'), ($1,'test_items2','test_items2'), ($2,'test_items','test_items')`, project, otherProject)
		execSQL(`INSERT INTO db_documents (project_id,collection,doc_id,path,data) SELECT $1, 'test_items', n::text, 'test_items/' || n, '{"disposable":true}'::jsonb FROM generate_series(1,701) n`, project)
		execSQL(`INSERT INTO db_documents (project_id,collection,doc_id,path,is_deleted) VALUES ($1,'test_items/a/child','a','test_items/a/child/a',false), ($1,'test_items/a/child/b/grandchild','a','test_items/a/child/b/grandchild/a',true), ($1,'testXitems','a','testXitems/a',false), ($1,'test_items2','a','test_items2/a',false), ($2,'test_items','a','test_items/a',false)`, project, otherProject)
		execSQL(`INSERT INTO db_document_history (project_id,document_id,document_path,version,operation,data) SELECT project_id,id,path,1,'create',data FROM db_documents`)
	}
	count := func(table string) int {
		t.Helper()
		var n int
		if err := db.QueryRow("SELECT count(*) FROM " + table).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	repo := repository.NewCollectionRepository(db)
	svc := service.NewCollectionService(repo, nil, nil, nil)
	app := fiber.New()
	// Exercise real JWT verification, handler parsing, service, and repository.
	app.Delete("/projects/:projectId/database/collections/*", middleware.JWTProtected("disposable-integration-signing-key"), handler.NewCollectionHandler(svc).DeleteCollection)
	request := func(actor uuid.UUID, body string) int {
		t.Helper()
		req := httptest.NewRequest("DELETE", fmt.Sprintf("/projects/%s/database/collections/test_items", project), strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		if actor != uuid.Nil {
			token, err := auth.GenerateToken(actor, "test@example.invalid", "developer", "disposable-integration-signing-key")
			if err != nil {
				t.Fatal(err)
			}
			req.Header.Set("Authorization", "Bearer "+token)
		}
		res, err := app.Test(req, 10000)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		return res.StatusCode
	}
	t.Run("exact confirmation and ownership reject without mutation", func(t *testing.T) {
		seed()
		for _, tc := range []struct {
			actor  uuid.UUID
			body   string
			status int
		}{
			{uuid.Nil, `{"confirmation_name":"test_items"}`, 401},
			{stranger, `{"confirmation_name":"test_items"}`, 403},
			{owner, `{}`, 400}, {owner, `{"confirmation_name":"TEST_ITEMS"}`, 400},
			{owner, `{"confirmation_name":"test_items "}`, 400}, {owner, `invalid`, 400},
		} {
			if got := request(tc.actor, tc.body); got != tc.status {
				t.Fatalf("status=%d want %d", got, tc.status)
			}
			if count("db_documents") != 706 || count("db_collections") != 6 || count("db_audit_logs") != 0 {
				t.Fatal("rejected request changed data")
			}
		}
	})
	t.Run("all batches descendants history isolated prefixes and audit", func(t *testing.T) {
		seed()
		if got := request(owner, `{"confirmation_name":"test_items"}`); got != 200 {
			t.Fatalf("status=%d", got)
		}
		if count("db_documents") != 3 || count("db_document_history") != 3 || count("db_collections") != 3 {
			t.Fatal("recursive bulk delete incomplete or sibling/project damaged")
		}
		var affected int
		var actor string
		if err := db.QueryRow(`SELECT docs_affected, actor_id FROM db_audit_logs WHERE project_id=$1 AND collection='test_items' AND operation='delete'`, project).Scan(&affected, &actor); err != nil {
			t.Fatal(err)
		}
		if affected != 703 || actor != owner.String() {
			t.Fatal("incorrect audit metadata")
		}
		if got := request(owner, `{"confirmation_name":"test_items"}`); got != 404 {
			t.Fatalf("repeat status=%d", got)
		}
	})
	t.Run("audit failure rolls back every deletion", func(t *testing.T) {
		seed()
		execSQL(`ALTER TABLE db_audit_logs ADD CONSTRAINT reject_test_audit CHECK (collection <> 'test_items')`)
		defer execSQL(`ALTER TABLE db_audit_logs DROP CONSTRAINT reject_test_audit`)
		if got := request(owner, `{"confirmation_name":"test_items"}`); got != 500 {
			t.Fatalf("status=%d", got)
		}
		if count("db_documents") != 706 || count("db_document_history") != 706 || count("db_collections") != 6 {
			t.Fatal("partial delete committed despite error")
		}
	})
	t.Run("service rejects malformed paths before deletion", func(t *testing.T) {
		if err := svc.PurgeOwned(context.Background(), project, owner, "test_items/", "test_items"); err == nil {
			t.Fatal("invalid path accepted")
		}
	})
}
