package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/user"
	"runtime"
	"strings"
	"testing"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
	coremigrations "superso.io/core/internal/migrations"
	adminmigrations "superso.io/core/internal/modules/admin/migrations"
	apikeymigrations "superso.io/core/internal/modules/apikey/migrations"
	functionsmigrations "superso.io/core/internal/modules/functions/migrations"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	"superso.io/core/internal/modules/functions/observer"
	projectmigrations "superso.io/core/internal/modules/project/migrations"
)

// TestFactsAgainstMigratedSchema runs every observer fact query, as a role
// holding EXACTLY observer.ReadColumns, against the real migrated schema.
// A missing column, a wrong join or an insufficient grant fails here.
// It SKIPS (never passes) without Linux testutil or OBSERVER_PG_ADMIN_DSN.
func TestFactsAgainstMigratedSchema(t *testing.T) {
	ctx := context.Background()
	adminDSN := os.Getenv("OBSERVER_PG_ADMIN_DSN")
	if adminDSN == "" {
		if runtime.GOOS != "linux" {
			t.Skip("SKIP, NOT A PASS: needs Linux testutil or OBSERVER_PG_ADMIN_DSN (disposable superuser DSN)")
		}
		adminDSN = testutilAdminDSN(t)
	}
	server, e := sql.Open("pgx", adminDSN)
	if e != nil {
		t.Fatal(e)
	}
	defer server.Close()
	suffix := strings.ReplaceAll(uuid.NewString()[:8], "-", "")
	dbname, role, leak, physRole := "obs_facts_"+suffix, "obs_facts_ro_"+suffix, "obs_facts_leak_"+suffix, "obs_facts_ph_"+suffix
	if _, e := server.ExecContext(ctx, `CREATE DATABASE `+dbname); e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() {
		server.ExecContext(ctx, `DROP DATABASE IF EXISTS `+dbname+` WITH (FORCE)`)
		server.ExecContext(ctx, `DROP ROLE IF EXISTS `+role)
		server.ExecContext(ctx, `DROP ROLE IF EXISTS `+leak)
		server.ExecContext(ctx, `DROP ROLE IF EXISTS `+physRole)
	})
	u, _ := url.Parse(adminDSN)
	u.Path = "/" + dbname
	raw, e := sql.Open("pgx", u.String())
	if e != nil {
		t.Fatal(e)
	}
	defer raw.Close()
	db := &database.DB{DB: raw}
	for _, all := range [][]coremigrations.Migration{adminmigrations.All, projectmigrations.All, apikeymigrations.All, functionsmigrations.All} {
		if e := coremigrations.NewRunner(db).Run(ctx, all); e != nil {
			t.Fatal("migrate:", e)
		}
	}
	exec := func(q string) {
		if _, e := raw.ExecContext(ctx, q); e != nil {
			t.Fatal(q, e)
		}
	}
	exec(`REVOKE CREATE ON SCHEMA public FROM PUBLIC`)
	exec(`REVOKE ALL ON ALL TABLES IN SCHEMA public FROM PUBLIC`)
	exec(`CREATE VIEW pg_stat_like AS SELECT 1 AS n`) // postgres-owned view in public, as live
	exec(`REVOKE CONNECT ON DATABASE ` + dbname + ` FROM PUBLIC`)
	other := "obs_other_" + suffix
	if _, e := server.ExecContext(ctx, `CREATE DATABASE `+other); e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { server.ExecContext(ctx, `DROP DATABASE IF EXISTS `+other+` WITH (FORCE)`) })
	if _, e := server.ExecContext(ctx, `REVOKE CONNECT ON DATABASE `+other+` FROM PUBLIC`); e != nil {
		t.Fatal(e)
	}
	apply := func(stmts []string) {
		tx, e := raw.BeginTx(ctx, nil) // one transaction, as the psql wrapper does
		if e != nil {
			t.Fatal(e)
		}
		for _, s := range stmts {
			if _, e := tx.ExecContext(ctx, s); e != nil {
				tx.Rollback()
				t.Fatal(s, e)
			}
		}
		if e := tx.Commit(); e != nil {
			t.Fatal(e)
		}
	}
	var rollbacks [][]string
	for _, rr := range [][2]string{{role, "policy"}, {leak, "policy"}, {physRole, "physical"}} {
		r := rr[0]
		setup, rb, e := observer.RoleScript(r, dbname, "staging", rr[1]) // the same generated SQL the package runs, as postgres
		if e != nil {
			t.Fatal(e)
		}
		apply(setup)
		rollbacks = append(rollbacks, rb)
	}
	if script, _ := observer.PSQLScript([]string{"SELECT 1"}, role, ""); !strings.Contains(script, "\\set ON_ERROR_STOP on\nBEGIN;") {
		t.Fatal("psql wrapper is not one ON_ERROR_STOP transaction")
	}
	exec(`GRANT SELECT(key_hash) ON api_keys TO ` + leak)
	open := func(r string) *sql.DB {
		ru := *u
		q := ru.Query()
		q.Set("user", r)
		ru.RawQuery = q.Encode()
		ru.User = nil
		d, e := sql.Open("pgx", ru.String())
		if e != nil {
			t.Fatal(e)
		}
		return d
	}
	ro := open(role)
	if e := observer.CheckReadOnlyRole(ctx, ro, "staging", "policy"); e != nil {
		t.Fatal("allowlist role refused on the migrated schema:", e)
	}
	exec(`CREATE VIEW stats_like AS SELECT 1 AS n`) // like pg_stat_statements with its default PUBLIC grant
	exec(`GRANT SELECT ON stats_like TO PUBLIC`)
	if observer.CheckReadOnlyRole(ctx, ro, "staging", "policy") == nil {
		t.Fatal("PUBLIC-readable view outside the allowlist accepted")
	}
	exec(`REVOKE SELECT ON stats_like FROM PUBLIC`)
	if e := observer.CheckReadOnlyRole(ctx, ro, "staging", "policy"); e != nil {
		t.Fatal("role refused after revoking PUBLIC SELECT:", e)
	}
	// Stage gate: the staging role holds the configuration columns, so the
	// SAME role must be refused as a production observer.
	if observer.CheckReadOnlyRole(ctx, ro, "production", "policy") == nil {
		t.Fatal("role with staging configuration columns accepted for production")
	}
	// C2: the configuration columns belong to the POLICY role only; a staging
	// PHYSICAL observer holding them is refused, and each role is refused in
	// the other's place.
	if observer.CheckReadOnlyRole(ctx, ro, "staging", "physical") == nil {
		t.Fatal("staging physical role holding configuration columns accepted")
	}
	ph := open(physRole)
	defer ph.Close()
	if e := observer.CheckReadOnlyRole(ctx, ph, "staging", "physical"); e != nil {
		t.Fatal("physical allowlist role refused:", e)
	}
	if observer.CheckReadOnlyRole(ctx, ph, "staging", "policy") == nil {
		t.Fatal("physical role (jobs, reservations) accepted as policy")
	}
	l := open(leak)
	if observer.CheckReadOnlyRole(ctx, l, "staging", "policy") == nil {
		t.Fatal("role that can read api_keys.key_hash accepted")
	}
	// The role cannot connect to another stage's database.
	ou := *u
	ou.Path = "/" + other
	oq := ou.Query()
	oq.Set("user", role)
	ou.RawQuery = oq.Encode()
	ou.User = nil
	if od, e := sql.Open("pgx", ou.String()); e == nil {
		if od.PingContext(ctx) == nil {
			t.Fatal("observer role connected to another stage's database")
		}
		od.Close()
	}
	defer func() { // rollback removes grants and the role
		ro.Close()
		l.Close()
		for _, rb := range rollbacks {
			apply(rb)
		}
		var n int
		raw.QueryRowContext(ctx, `SELECT count(*) FROM pg_roles WHERE rolname IN ($1,$2)`, role, leak).Scan(&n)
		if n != 0 {
			t.Fatal("rollback left roles behind")
		}
	}()
	f, fp := facts{ro}, facts{ph} // policy and physical observers
	id := uuid.New()
	noRows := func(name string, e error) {
		if !errors.Is(e, sql.ErrNoRows) {
			t.Fatalf("%s: want no rows (query valid, grants sufficient), got %v", name, e)
		}
	}
	for _, g := range []facts{fp, f} { // facts both roles use
		_, e := g.WorkerActive(ctx, id, "execution", strings.Repeat("a", 64))
		noRows("WorkerActive", e)
		_, e = g.RuntimeQualified(ctx, "python-v1")
		noRows("RuntimeQualified", e)
		_, e = g.ProjectOwner(ctx, id)
		noRows("ProjectOwner", e)
		_, e = g.ActiveExecution(ctx, id, "development", id, id)
		noRows("ActiveExecution", e)
		_, e = g.WorkerCapabilities(ctx, id)
		noRows("WorkerCapabilities", e)
		_, e = g.ApplicationKeyActive(ctx, id, id)
		noRows("ApplicationKeyActive", e)
		_, e = g.Version(ctx, id, "development", id, id)
		noRows("Version", e)
		_, e = g.PreparingProfiles(ctx, id, "development", id, id, id)
		noRows("PreparingProfiles", e)
		_, e = g.FunctionLive(ctx, id, "development", id)
		noRows("FunctionLive", e)
	}
	_, e = f.WorkerActive(ctx, id, "execution", strings.Repeat("a", 64))
	noRows("WorkerActive", e)
	_, e = f.RuntimeQualified(ctx, "python-v1")
	noRows("RuntimeQualified", e)
	_, e = f.ProjectOwner(ctx, id)
	noRows("ProjectOwner", e)
	_, e = f.ActiveExecution(ctx, id, "development", id, id)
	noRows("ActiveExecution", e)
	_, e = f.WorkerCapabilities(ctx, id)
	noRows("WorkerCapabilities", e)
	_, e = f.ApplicationKeyActive(ctx, id, id)
	noRows("ApplicationKeyActive", e)
	_, e = f.ArtifactSigningKey(ctx, id)
	noRows("ArtifactSigningKey", e)
	if ok, e := f.ObjectRecorded(ctx, id, "development", "source", strings.Repeat("a", 64), 1); e != nil || ok {
		t.Fatal("ObjectRecorded query invalid or grants insufficient:", e != nil)
	}
	_, e = f.Version(ctx, id, "development", id, id)
	noRows("Version", e)
	_, e = f.PreparingProfiles(ctx, id, "development", id, id, id)
	noRows("PreparingProfiles", e)
	_, e = fp.Build(ctx, id, "development", id, id, id)
	noRows("Build", e)
	_, e = fp.OpenLease(ctx, id)
	noRows("OpenLease", e)
	if _, e = f.OpenLease(ctx, id); e == nil {
		t.Fatal("policy role can read physical recovery lease columns")
	}

	// B1 with real rows: the observer's Build fact must refuse exactly what
	// the worker engine (state.go, build_profile.go) refuses.
	var project, function, runtimeID, build, job, source, object uuid.UUID
	seed := func() {
		e := raw.QueryRowContext(ctx, `WITH a AS (INSERT INTO admins(username,email,password_hash,full_name) VALUES ('obs_'||substr(md5(random()::text),1,8),md5(random()::text)||'@x.invalid','x','Observer Fixture') RETURNING id),
 rt AS (INSERT INTO functions_runtimes(runtime_key,language,toolchain_version,image_digest,adapter_digest,os,arch,protocol,capabilities,status,family)
   SELECT 'python-'||substr(md5(random()::text),1,6),'python','python3.12',repeat('c',64),repeat('d',64),'linux','amd64','superso.functions/1','[]','qualified','python' RETURNING id),
 p AS (INSERT INTO projects(developer_id,name,slug) SELECT id,'Observer fixture','obs-'||substr(md5(random()::text),1,8) FROM a RETURNING id),
 f AS (INSERT INTO functions_functions(project_id,environment,name,runtime_id,state) SELECT p.id,'development','fn',rt.id,'draft' FROM p,rt RETURNING id,project_id,runtime_id),
 o AS (INSERT INTO functions_objects(project_id,environment,kind,storage_key,sha256,size_bytes,state) SELECT id,'development','source','obs-src-'||md5(random()::text),repeat('a',64),2,'verified' FROM p RETURNING id),
 s AS (INSERT INTO functions_sources(project_id,environment,function_id,object_id,manifest,state) SELECT f.project_id,'development',f.id,o.id,'{}','validated' FROM f,o RETURNING id,project_id,function_id),
 b AS (INSERT INTO functions_builds(project_id,environment,function_id,source_id,runtime_id,state,deadline_at) SELECT s.project_id,'development',s.function_id,s.id,f.runtime_id,'queued',date_trunc('milliseconds',clock_timestamp())+interval '4 minutes' FROM s,f RETURNING id,project_id,function_id,deadline_at),
 j AS (INSERT INTO functions_jobs(project_id,environment,kind,function_id,build_id,state,available_at,deadline_at) SELECT project_id,'development','build',function_id,id,'queued',clock_timestamp(),deadline_at FROM b RETURNING id),
 r AS (INSERT INTO functions_reservations(project_id,environment,build_id,kind,budget,expires_at) SELECT project_id,'development',id,'build','{"schema":"superso.functions.build-reservation/3","offline_profile":{"key_id":"k1","payload":"e30=","signature":"AA=="}}',deadline_at FROM b RETURNING id)
 SELECT p.id,f.id,f.runtime_id,b.id,j.id,s.id,o.id FROM p,f,b,j,s,o,r`).Scan(&project, &function, &runtimeID, &build, &job, &source, &object)
		if e != nil {
			t.Fatal("seed build chain:", e)
		}
	}
	seed()
	// P6: OpenLease (purpose recover / recover-unmetered) on a real expired
	// lease, as the physical role, with DB-clock currency and deadline grace.
	{
		var worker, lease uuid.UUID
		if e := raw.QueryRowContext(ctx, `INSERT INTO functions_workers(pool,certificate_fingerprint,capabilities) VALUES('build',repeat('9',64),'{}') RETURNING id`).Scan(&worker); e != nil {
			t.Fatal("seed worker:", e)
		}
		if e := raw.QueryRowContext(ctx, `INSERT INTO functions_job_leases(project_id,environment,job_id,worker_id,generation,kind,claim_request_id,lease_token_hash,lease_expires_at,leased_at,state)
 VALUES($1,'development',$2,$3,1,'build',gen_random_uuid(),repeat('0',64),clock_timestamp()-interval '1 minute',clock_timestamp()-interval '2 minutes','running') RETURNING id`, project, job, worker).Scan(&lease); e != nil {
			t.Fatal("seed lease:", e)
		}
		if _, e := raw.ExecContext(ctx, `UPDATE functions_jobs SET state='running',worker_id=$2,lease_id=$3,generation=1,lease_expires_at=clock_timestamp()-interval '1 minute',attempt_count=1 WHERE id=$1`, job, worker, lease); e != nil {
			t.Fatal("seed leased job:", e)
		}
		lt, e := fp.OpenLease(ctx, lease)
		if e != nil || lt.JobID != job || lt.WorkerID != worker || lt.ProjectID != project || lt.FunctionID != function || lt.Kind != "build" || lt.LeaseState != "running" || lt.JobState != "running" || lt.Generation != 1 || !lt.Current || !lt.Expired || lt.PastDeadline {
			t.Fatalf("OpenLease on a live expired lease: %+v %v", lt, e)
		}
		if _, e := raw.ExecContext(ctx, `UPDATE functions_jobs SET deadline_at=clock_timestamp()-interval '3 minutes' WHERE id=$1`, job); e != nil {
			t.Fatal(e)
		}
		if lt, e = fp.OpenLease(ctx, lease); e != nil || !lt.PastDeadline {
			t.Fatal("deadline grace not observed", e)
		}
		// Restore the queued build for the B1 checks below.
		if _, e := raw.ExecContext(ctx, `UPDATE functions_jobs SET state='queued',worker_id=NULL,lease_id=NULL,generation=0,lease_expires_at=NULL,attempt_count=0,deadline_at=(SELECT deadline_at FROM functions_builds WHERE id=$2) WHERE id=$1`, job, build); e != nil {
			t.Fatal("restore job:", e)
		}
	}
	truth, e := fp.Build(ctx, project, "development", function, build, job)
	if e != nil || truth.SourceID != source || truth.SourceObjectID != object || truth.RuntimeID != runtimeID || len(truth.Offline) == 0 {
		t.Fatal("valid build chain not read:", e != nil)
	}
	cases := []struct {
		name, sql string
		arg       func() uuid.UUID
	}{
		{"unvalidated source", `UPDATE functions_sources SET state='quarantined' WHERE id=$1`, func() uuid.UUID { return source }},
		{"unverified object", `UPDATE functions_objects SET state='quarantined' WHERE id=$1`, func() uuid.UUID { return object }},
		{"wrong object kind", `UPDATE functions_objects SET kind='artifact' WHERE id=$1`, func() uuid.UUID { return object }},
		{"settled reservation", `UPDATE functions_reservations SET settled_at=clock_timestamp() WHERE build_id=$1`, func() uuid.UUID { return build }},
		{"reservation expiry", `UPDATE functions_reservations SET expires_at=expires_at+interval '1 second' WHERE build_id=$1`, func() uuid.UUID { return build }},
		{"build deadline drift", `UPDATE functions_builds SET deadline_at=deadline_at+interval '1 second' WHERE id=$1`, func() uuid.UUID { return build }},
	}
	// Condition 3 on the real schema: a canary configuration VALUE is only
	// digested; it never appears in returned values or errors, read through
	// the observer role's real (staging) grants.
	canary := "CANARY-ENV-" + suffix
	var cfgID uuid.UUID
	if e := raw.QueryRowContext(ctx, `INSERT INTO functions_configurations(project_id,environment,function_id,revision,environment_variables,limits,invocation_policy,content_hash)
 VALUES($1,'development',$2,1,jsonb_build_object('SECRET_LOOKING',$3::text),'{"memory_mib":256,"cpu_millis":500,"deadline_seconds":30,"tmp_mib":64}','{}',repeat('7',64)) RETURNING id`,
		project, function, canary).Scan(&cfgID); e != nil {
		t.Fatal("seed configuration:", e)
	}
	hash, res, snap, e := f.Configuration(ctx, project, "development", function, cfgID)
	if e != nil || hash != strings.Repeat("7", 64) || res.MemoryMiB != 256 || len(snap) != 64 {
		t.Fatal("observer could not read the staging configuration digest with its grants:", e != nil)
	}
	if strings.Contains(hash+snap, canary) || strings.Contains(fmt.Sprint(res), canary) {
		t.Fatal("configuration value returned")
	}
	if _, e := raw.ExecContext(ctx, `UPDATE functions_configurations SET limits=jsonb_build_object('bogus',$2::text) WHERE id=$1`, cfgID, canary); e != nil {
		t.Fatal(e)
	}
	if _, _, _, e := f.Configuration(ctx, project, "development", function, cfgID); e == nil || strings.Contains(e.Error(), canary) {
		t.Fatal("invalid configuration accepted, or its value leaked into the error")
	}
	for _, c := range cases {
		seed()
		res, e := raw.ExecContext(ctx, c.sql, c.arg())
		if e != nil {
			t.Fatalf("%s: fixture update failed: %v", c.name, e) // never counted as a refusal
		}
		if n, _ := res.RowsAffected(); n != 1 {
			t.Fatalf("%s: fixture update touched %d rows", c.name, n)
		}
		if _, e := fp.Build(ctx, project, "development", function, build, job); !errors.Is(e, sql.ErrNoRows) {
			t.Fatalf("Build accepted despite %s (err=%v)", c.name, e)
		}
	}
}

// testutilAdminDSN starts the repo's disposable cluster (Linux) and returns a
// superuser DSN for it. testutil.New returns the SOCKET DIRECTORY, not a DSN
// (T1); the DSN is built exactly as testutil builds its own.
func testutilAdminDSN(t *testing.T) string {
	_, socket := testutil.New(t)
	account, e := user.Current()
	if e != nil {
		t.Fatal(e)
	}
	return "postgresql:///postgres?" + url.Values{"host": {socket}, "port": {"5432"}, "sslmode": {"disable"}, "user": {account.Username}}.Encode()
}
