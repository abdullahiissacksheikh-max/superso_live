package repository_test

import (
	"context"
	"database/sql"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"
	_ "github.com/jackc/pgx/v5/stdlib"
	"superso.io/core/internal/database"
	dbErrors "superso.io/core/internal/modules/database/errors"
	dbMigrations "superso.io/core/internal/modules/database/migrations"
	"superso.io/core/internal/modules/database/repository"
	"superso.io/core/internal/modules/database/service"
)

// Only a dedicated workspace-local Unix-socket fixture is accepted. These
// tests never fall back to DATABASE_URL or a shared Development/Staging DB.
func qualifiedCollectionDatabase(t *testing.T, key, databaseName string) *database.DB {
	t.Helper()
	raw := os.Getenv(key)
	if raw == "" {
		t.Skip(key + " not set: qualified workspace PostgreSQL fixture not run")
	}
	u, e := url.Parse(raw)
	root, rootErr := filepath.Abs("../../../../..")
	if e != nil || rootErr != nil || u.Scheme != "postgres" || u.Host != "" || u.User != nil || u.Path != "/"+databaseName || filepath.Clean(u.Query().Get("host")) != filepath.Join(root, ".run", "p10", "socket") || u.Query().Get("port") != "55510" || u.Query().Get("user") != "postgres" {
		t.Fatal("refusing non-designated workspace collection fixture")
	}
	master, e := sql.Open("pgx", raw)
	if e != nil {
		t.Fatal("fixture connection unavailable")
	}
	if e = master.Ping(); e != nil {
		master.Close()
		t.Fatal("fixture database unavailable")
	}
	schema := "collection_fixture_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if _, e = master.Exec("CREATE SCHEMA " + schema); e != nil {
		t.Fatal(e)
	}
	q := u.Query()
	q.Set("search_path", schema)
	u.RawQuery = q.Encode()
	conn, e := sql.Open("pgx", u.String())
	if e != nil {
		t.Fatal(e)
	}
	conn.SetMaxOpenConns(1)
	db := &database.DB{DB: conn}
	t.Cleanup(func() { db.Close(); master.Exec("DROP SCHEMA " + schema + " CASCADE"); master.Close() })
	if _, e = db.Exec(`CREATE TABLE projects(id uuid PRIMARY KEY,developer_id uuid,status text DEFAULT 'active');CREATE TABLE project_policies(project_id uuid,name text,expression jsonb)`); e != nil {
		t.Fatal(e)
	}
	for _, m := range dbMigrations.All {
		if _, e = db.Exec(m.SQL); e != nil {
			t.Fatalf("%s: %v", m.Name, e)
		}
	}
	return db
}
func prog10Database(t *testing.T) *database.DB {
	return qualifiedCollectionDatabase(t, "PROG10_TEST_DATABASE_URL", "prog10_security")
}

func TestPROG10IndexStatusRejectsKnownForeignUUID(t *testing.T) {
	db := prog10Database(t)
	ctx := context.Background()
	owner, foreign, indexID := uuid.New(), uuid.New(), uuid.New()
	if _, err := db.ExecContext(ctx, `INSERT INTO projects(id)VALUES($1),($2)`, owner, foreign); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO db_indexes(id,project_id,collection,name,index_type,fields,status)VALUES($1,$2,'items','legacy','single_field','[{"field":"name","type":"string","order":"asc"}]','disabled')`, indexID, owner); err != nil {
		t.Fatal(err)
	}
	svc := service.NewIndexService(repository.NewIndexRepository(db))
	for _, op := range []struct {
		name string
		f    func(context.Context, uuid.UUID, uuid.UUID) error
	}{
		{"enable", svc.Enable}, {"disable", svc.Disable},
	} {
		t.Run(op.name, func(t *testing.T) {
			if err := op.f(ctx, foreign, indexID); !errors.Is(err, dbErrors.ErrIndexNotFound) {
				t.Fatalf("known foreign UUID: want INDEX_NOT_FOUND, got %v", err)
			}
			var status string
			if err := db.QueryRowContext(ctx, `SELECT status FROM db_indexes WHERE id=$1`, indexID).Scan(&status); err != nil {
				t.Fatal(err)
			}
			if status != "disabled" {
				t.Fatalf("foreign request mutated status to %q", status)
			}
		})
	}
	if err := svc.Enable(ctx, owner, indexID); err != nil {
		t.Fatal(err)
	}
	var status string
	if err := db.QueryRowContext(ctx, `SELECT status FROM db_indexes WHERE id=$1`, indexID).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "ready" {
		t.Fatalf("owner enable failed: %q", status)
	}
	if err := svc.Disable(ctx, owner, indexID); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRowContext(ctx, `SELECT status FROM db_indexes WHERE id=$1`, indexID).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "disabled" {
		t.Fatalf("owner disable failed: %q", status)
	}
	if err := svc.Enable(ctx, owner, uuid.New()); !errors.Is(err, dbErrors.ErrIndexNotFound) {
		t.Fatalf("missing UUID: want INDEX_NOT_FOUND, got %v", err)
	}
}
func TestPROG10CollectionDeletionUsesLiteralPrefix(t *testing.T) {
	db := prog10Database(t)
	ctx := context.Background()
	project, other := uuid.New(), uuid.New()
	if _, err := db.ExecContext(ctx, `INSERT INTO projects(id)VALUES($1),($2)`, project, other); err != nil {
		t.Fatal(err)
	}
	for _, p := range []struct {
		project uuid.UUID
		path    string
	}{
		{project, "a_b"}, {project, "a_b/doc/children"}, {project, "axb"}, {project, "axb/doc/children"}, {project, "a_b_extra"}, {other, "a_b"}, {other, "a_b/doc/children"},
	} {
		if _, err := db.ExecContext(ctx, `INSERT INTO db_collections(project_id,path,name) VALUES($1,$2,$2)`, p.project, p.path); err != nil {
			t.Fatal(err)
		}
	}
	if err := repository.NewCollectionRepository(db).Delete(ctx, project, "a_b"); err != nil {
		t.Fatal(err)
	}
	rows, err := db.QueryContext(ctx, `SELECT project_id,path,is_deleted FROM db_collections`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var pid uuid.UUID
		var path string
		var deleted bool
		if err := rows.Scan(&pid, &path, &deleted); err != nil {
			t.Fatal(err)
		}
		want := pid == project && (path == "a_b" || strings.HasPrefix(path, "a_b/"))
		if deleted != want {
			t.Errorf("project=%s path=%q deleted=%t want %t", pid, path, deleted, want)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
}
