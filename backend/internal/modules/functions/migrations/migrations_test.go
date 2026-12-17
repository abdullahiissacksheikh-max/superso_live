package migrations

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5/pgconn"
	"net/url"
	"os"
	"os/user"
	"path/filepath"
	"strings"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	"testing"

	"superso.io/core/internal/database"
	coremigrations "superso.io/core/internal/migrations"
	adminmigrations "superso.io/core/internal/modules/admin/migrations"
	projectmigrations "superso.io/core/internal/modules/project/migrations"
)

func TestCanonicalSchemaParity(t *testing.T) {
	root := filepath.Join("..", "..", "..", "..", "..", "SUPERSO_FUNCTIONS_RESEARCH")
	var tables []struct {
		Name    string   `json:"name"`
		Columns []string `json:"columns"`
	}
	var constraints []struct {
		ID         string `json:"id"`
		Table      string `json:"table"`
		Kind       string `json:"kind"`
		Expression string `json:"expression"`
	}
	read := func(name string, v any) {
		t.Helper()
		b, e := os.ReadFile(filepath.Join(root, name))
		if e != nil {
			t.Fatal(e)
		}
		if e = json.Unmarshal(b, v); e != nil {
			t.Fatal(e)
		}
	}
	read("schema.proposed.json", &tables)
	read("DATABASE_CONSTRAINT_INVENTORY.json", &constraints)
	if len(tables) != 31 || len(constraints) != 290 {
		t.Fatalf("blueprint inventory changed: tables=%d constraints=%d; reconcile migration", len(tables), len(constraints))
	}
	for _, table := range tables {
		want := "CREATE TABLE " + table.Name + " (\n  " + strings.Join(table.Columns, ",\n  ") + "\n);"
		if !strings.Contains(schema, want) {
			t.Errorf("canonical columns drift: %s", table.Name)
		}
	}
	for _, c := range constraints {
		name := "functions_" + strings.ToLower(c.ID)
		want := fmt.Sprintf("ALTER TABLE %s ADD CONSTRAINT %s %s;", c.Table, name, c.Expression)
		if c.Kind == "INDEX" {
			want = fmt.Sprintf("CREATE INDEX %s ON %s %s;", name, c.Table, c.Expression[5:])
		}
		if !strings.Contains(schema, want) {
			t.Errorf("canonical constraint drift: %s", c.ID)
		}
	}
	if strings.Contains(schema, "BEGIN;") || strings.Contains(schema, "COMMIT;") {
		t.Fatal("native runner owns transactions")
	}
}

func TestDisposableFreshUpgradeConstraintsAndRestore(t *testing.T) {
	db, socket := testutil.New(t)
	ctx := context.Background()
	runner := coremigrations.NewRunner(db)
	// Native parent migrations reproduce the existing platform dependency order.
	base := append(append([]coremigrations.Migration{}, adminmigrations.All...), projectmigrations.All...)
	if err := runner.Run(ctx, base); err != nil {
		t.Fatal(err)
	}
	var developer, project, otherProject, runtime, function string
	scan := func(query string, args ...any) string {
		t.Helper()
		var id string
		if err := db.QueryRowContext(ctx, query, args...).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	developer = scan(`INSERT INTO admins (email,password_hash,full_name,username) VALUES ('functions-private@example.invalid','fixture-hash','Fixture','functions-fixture') RETURNING id`)
	project = scan(`INSERT INTO projects(developer_id,name,slug) VALUES($1,'Functions fixture','functions-fixture') RETURNING id`, developer)
	otherProject = scan(`INSERT INTO projects(developer_id,name,slug) VALUES($1,'Other fixture','other-fixture') RETURNING id`, developer)
	if err := runner.Run(ctx, All); err != nil {
		t.Fatal(err)
	}
	if err := runner.Run(ctx, All); err != nil {
		t.Fatalf("ledger idempotence: %v", err)
	}
	var n int
	var extensions int
	if err := db.QueryRow(`SELECT count(*) FILTER(WHERE tablename NOT IN ('functions_analytics_events','functions_analytics_coverage')),count(*) FILTER(WHERE tablename IN ('functions_analytics_events','functions_analytics_coverage')) FROM pg_tables WHERE schemaname='public' AND tablename LIKE 'functions_%'`).Scan(&n, &extensions); err != nil || n != 31 || extensions != 2 {
		t.Fatalf("canonical tables=%d analytics extensions=%d error=%v", n, extensions, err)
	}
	if err := db.QueryRow(`SELECT (SELECT count(*) FROM pg_constraint WHERE conname ~ '^functions_c[0-9]+$')+(SELECT count(*) FROM pg_indexes WHERE schemaname='public' AND indexname ~ '^functions_c[0-9]+$' AND indexdef NOT LIKE '% UNIQUE %')`).Scan(&n); err != nil || n != 290 {
		t.Fatalf("constraints/indexes=%d error=%v", n, err)
	}
	runtime = scan(`INSERT INTO functions_runtimes(runtime_key,language,toolchain_version,image_digest,adapter_digest,os,arch,protocol,capabilities,status,family) VALUES('js-fixture','javascript','fixture',repeat('0',64),repeat('1',64),'linux','arm64','superso.functions/1','{}','disabled','node') RETURNING id`)
	function = scan(`INSERT INTO functions_functions(project_id,environment,name,runtime_id,state) VALUES($1,'development','fixture',$2,'draft') RETURNING id`, project, runtime)

	otherFunction := scan(`INSERT INTO functions_functions(project_id,environment,name,runtime_id,state) VALUES($1,'development','other',$2,'draft') RETURNING id`, otherProject, runtime)
	object := scan(`INSERT INTO functions_objects(project_id,environment,kind,storage_key,sha256,size_bytes,state) VALUES($1,'development','source','fixture-source',repeat('2',64),1,'verified') RETURNING id`, project)
	otherObject := scan(`INSERT INTO functions_objects(project_id,environment,kind,storage_key,sha256,size_bytes,state) VALUES($1,'development','source','other-source',repeat('2',64),1,'verified') RETURNING id`, otherProject)
	source := scan(`INSERT INTO functions_sources(project_id,environment,function_id,object_id,manifest,state) VALUES($1,'development',$2,$3,'{}','validated') RETURNING id`, project, function, object)
	build := scan(`INSERT INTO functions_builds(project_id,environment,function_id,source_id,runtime_id,state,deadline_at) VALUES($1,'development',$2,$3,$4,'succeeded',now()+interval '1 hour') RETURNING id`, project, function, source, runtime)
	version := scan(`INSERT INTO functions_versions(project_id,environment,function_id,build_id,runtime_id,object_id,number,manifest) VALUES($1,'development',$2,$3,$4,$5,1,'{}') RETURNING id`, project, function, build, runtime, object)
	configuration := scan(`INSERT INTO functions_configurations(project_id,environment,function_id,revision,environment_variables,limits,invocation_policy,content_hash) VALUES($1,'development',$2,1,'{}','{}','{}',repeat('3',64)) RETURNING id`, project, function)
	deployment := scan(`INSERT INTO functions_deployments(project_id,environment,function_id,version_id,configuration_id,state) VALUES($1,'development',$2,$3,$4,'ready') RETURNING id`, project, function, version, configuration)

	rejects := []struct {
		name, query      string
		args             []any
		code, constraint string
	}{
		{"cross-project source function", `INSERT INTO functions_sources(project_id,environment,function_id,object_id,manifest,state) VALUES($1,'development',$2,$3,'{}','quarantined')`, []any{otherProject, function, otherObject}, "23503", "functions_c031"},
		{"cross-project source object", `INSERT INTO functions_sources(project_id,environment,function_id,object_id,manifest,state) VALUES($1,'development',$2,$3,'{}','quarantined')`, []any{project, function, otherObject}, "23503", "functions_c032"},
		{"invalid project environment", `INSERT INTO functions_functions(project_id,environment,name,runtime_id,state) VALUES($1,'staging','bad',$2,'draft')`, []any{project, runtime}, "23514", "functions_c008"},
		{"enabled state mismatch", `UPDATE functions_functions SET state='enabled' WHERE id=$1`, []any{function}, "23514", "functions_c017"},
		{"negative generation", `UPDATE functions_functions SET generation=-1 WHERE id=$1`, []any{function}, "23514", "functions_c015"},
		{"cross-project active deployment", `UPDATE functions_functions SET active_deployment_id=$2 WHERE id=$1`, []any{otherFunction, deployment}, "23503", "functions_c012"},
		{"parent deletion restrict", `DELETE FROM projects WHERE id=$1`, []any{project}, "23503", ""},
		{"quota bounds", `INSERT INTO functions_quotas(project_id,environment,revision,max_concurrency,max_queue,max_storage_bytes,policy) VALUES($1,'development',1,5,10,1048576,'{}')`, []any{project}, "23514", "functions_c205"},
	}
	for _, tc := range rejects {
		t.Run(tc.name, func(t *testing.T) {
			_, err := db.ExecContext(ctx, tc.query, tc.args...)
			var pg *pgconn.PgError
			if !errors.As(err, &pg) || pg.Code != tc.code || (tc.constraint != "" && pg.ConstraintName != tc.constraint) {
				t.Fatalf("expected SQLSTATE %s constraint %s; got %v", tc.code, tc.constraint, err)
			}
		})
	}
	// Restore the actual dump into another database owned by the private cluster.
	dump := filepath.Join(t.TempDir(), "backup.sql")
	for _, step := range []struct {
		name string
		args []string
	}{
		{"pg_dump", []string{"-h", socket, "-d", "postgres", "-f", dump}},
		{"createdb", []string{"-h", socket, "functions_restore"}},
		{"psql", []string{"-h", socket, "-d", "functions_restore", "-v", "ON_ERROR_STOP=1", "-f", dump}},
	} {
		if out, err := testutil.Command(step.name, step.args...).CombinedOutput(); err != nil {
			t.Fatalf("restore %s: %v: %s", step.name, err, out)
		}
	}
	account, err := user.Current()
	if err != nil {
		t.Fatal(err)
	}
	restored, err := database.Connect("postgresql:///functions_restore?" + url.Values{"host": {socket}, "port": {"5432"}, "sslmode": {"disable"}, "user": {account.Username}, "password": {"functions-disposable-trust-fixture"}}.Encode())
	if err != nil {
		t.Fatal(err)
	}
	defer restored.Close()
	if err = restored.QueryRow(`SELECT count(*) FROM functions_functions WHERE id=$1`, function).Scan(&n); err != nil || n != 1 {
		t.Fatalf("restore row=%d error=%v", n, err)
	}
	if err = coremigrations.NewRunner(restored).Run(ctx, All); err != nil {
		t.Fatal(err)
	}
	if err = restored.QueryRow(`SELECT count(*) FROM projects WHERE id=$1`, otherProject).Scan(&n); err != nil || n != 1 {
		t.Fatalf("existing platform project preservation: rows=%d error=%v", n, err)
	}
}
