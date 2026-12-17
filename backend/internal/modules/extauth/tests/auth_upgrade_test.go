package tests

import (
	"bytes"
	"context"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
	"superso.io/core/internal/migrations"
)

// This fixture starts from the entire pre-vNext platform schema, unlike the
// fresh-install fixture. It verifies that 015-018 preserve existing identities
// and leave old OTP rows on the legacy shared policy.
func TestAuthVNextUpgradeFromPre015Postgres(t *testing.T) {
	dsn := os.Getenv("AUTH_UPGRADE_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("AUTH_UPGRADE_TEST_DATABASE_URL disposable local database required")
	}
	u, err := authUpgradeWorkspaceDSN(dsn)
	if err != nil {
		t.Fatal("expected disposable local database")
	}
	if prod := os.Getenv("DATABASE_URL"); prod != "" && prod == dsn {
		t.Fatal("refusing production database")
	}
	db, err := database.Connect(dsn)
	if err != nil {
		t.Fatal(err)
	}
	authUpgradeWorkspaceServer(t, db, strings.TrimPrefix(u.Path, "/"))
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	var legacy, upgrade []migrations.Migration
	for _, m := range platformMigrations() {
		if strings.HasPrefix(m.Name, "auth_") && m.Name >= "auth_015" {
			upgrade = append(upgrade, m)
		} else {
			legacy = append(legacy, m)
		}
	}
	if len(upgrade) < 4 {
		t.Fatalf("expected at least 4 vNext migrations, got %d", len(upgrade))
	}
	if err := migrations.NewRunner(db).Run(ctx, legacy); err != nil {
		t.Fatalf("legacy platform migration: %v", err)
	}
	adminID, projectID, userID := uuid.New(), uuid.New(), uuid.New()
	if _, err := db.ExecContext(ctx, `INSERT INTO admins(id,username,email,password_hash,full_name) VALUES($1,$2,$3,'x','Upgrade Admin')`, adminID, "upgrade_"+adminID.String()[:8], "upgrade_"+adminID.String()[:8]+"@example.test"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO projects(id,developer_id,name,slug) VALUES($1,$2,'Upgrade Project',$3)`, projectID, adminID, "upgrade-"+projectID.String()[:8]); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO auth_users(id,project_id,email,phone,verified,phone_verified,provider,full_name) VALUES($1,$2,'legacy@example.test','+252615000001',TRUE,TRUE,'email','Legacy User')`, userID, projectID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO auth_otp_policy(project_id,max_per_day) VALUES($1,7)`, projectID); err != nil {
		t.Fatal(err)
	}
	// Rehearse a local backup/restore before upgrading. Keep the original DB
	// on the pre-015 schema so a failed forward migration cannot modify it.
	sourceName := strings.TrimPrefix(u.Path, "/")
	// A separate canonical nonce remains <=63 bytes. Appending _restored to
	// the source's full-length name would be truncated by PostgreSQL.
	restoredName := "superso_auth_upgrade_test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	restoredURL := *u
	restoredURL.Path = "/" + restoredName
	if _, err = authUpgradeWorkspaceDSN(restoredURL.String()); err != nil || len(restoredName) > 63 || restoredName == sourceName {
		t.Fatal("invalid owned restore fixture name")
	}
	const artifactRoot = "/Users/abdullahi/Desktop/superso_live/.run/qa-skipped"
	if err = os.MkdirAll(artifactRoot, 0700); err != nil {
		t.Fatal("owned CLI artifact root unavailable")
	}
	cliDir, err := os.MkdirTemp(artifactRoot, "auth-upgrade-")
	if err != nil {
		t.Fatal("owned CLI artifact directory unavailable")
	}
	t.Cleanup(func() {
		if err := os.RemoveAll(cliDir); err != nil {
			t.Error("owned empty CLI artifact directory cleanup failed")
		}
	})
	endpoint := []string{"-w", "-h", u.Query().Get("host"), "-p", u.Query().Get("port"), "-U", u.Query().Get("user")}
	createArgs := append(append([]string{}, endpoint...), "--maintenance-db=postgres", "--template=template0", restoredName)
	if err := authUpgradeFixtureCommand(t, ctx, cliDir, "createdb", createArgs...).Run(); err != nil {
		t.Fatalf("create owned restore fixture failed: %v", err)
	}
	t.Logf("created owned restore fixture %s", restoredName)
	// Register cleanup only after successful creation; never drop an existing
	// name on create failure. No force/terminate-backend cleanup is used.
	defer func() {
		cleanupCtx, stop := context.WithTimeout(context.Background(), 20*time.Second)
		defer stop()
		dropArgs := append(append([]string{}, endpoint...), "--maintenance-db=postgres", restoredName)
		if err := authUpgradeFixtureCommand(t, cleanupCtx, cliDir, "dropdb", dropArgs...).Run(); err != nil {
			t.Errorf("owned restore fixture retained after cleanup failure: %s", restoredName)
		}
	}()
	var archive bytes.Buffer
	var dumpErrors bytes.Buffer
	dumpArgs := append(append([]string{}, endpoint...), "-Fc", "-d", sourceName)
	dump := authUpgradeFixtureCommand(t, ctx, cliDir, "pg_dump", dumpArgs...)
	dump.Stdout = &archive
	dump.Stderr = &dumpErrors
	if err := dump.Run(); err != nil {
		t.Fatalf("owned legacy backup failed: %v", err)
	}
	restoreArgs := append(append([]string{}, endpoint...), "-d", restoredName)
	restore := authUpgradeFixtureCommand(t, ctx, cliDir, "pg_restore", restoreArgs...)
	restore.Stdin = bytes.NewReader(archive.Bytes())
	if err := restore.Run(); err != nil {
		t.Fatalf("owned legacy restore failed: %v", err)
	}
	restoredDB, err := database.Connect(restoredURL.String())
	if err != nil {
		t.Fatal(err)
	}
	defer restoredDB.Close()
	authUpgradeWorkspaceServer(t, restoredDB, restoredName)
	if err := migrations.NewRunner(restoredDB).Run(ctx, upgrade); err != nil {
		t.Fatalf("vNext upgrade: %v", err)
	}
	var id uuid.UUID
	var email, phone, role, metadata string
	var verified, phoneVerified bool
	if err := restoredDB.QueryRowContext(ctx, `SELECT id,email,phone,role,metadata::text,verified,phone_verified FROM auth_users WHERE id=$1`, userID).Scan(&id, &email, &phone, &role, &metadata, &verified, &phoneVerified); err != nil {
		t.Fatal(err)
	}
	if id != userID || email != "legacy@example.test" || phone != "+252615000001" || role != "user" || metadata != "{}" || !verified || !phoneVerified {
		t.Fatalf("legacy user changed: id=%s email=%s phone=%s role=%s metadata=%s verified=%v phone_verified=%v", id, email, phone, role, metadata, verified, phoneVerified)
	}
	var emailPolicy []byte
	var maxDay int
	if err := restoredDB.QueryRowContext(ctx, `SELECT email_policy,max_per_day FROM auth_otp_policy WHERE project_id=$1`, projectID).Scan(&emailPolicy, &maxDay); err != nil {
		t.Fatal(err)
	}
	if len(emailPolicy) != 0 || maxDay != 7 {
		t.Fatalf("legacy OTP policy changed: email=%s max_day=%d", emailPolicy, maxDay)
	}
	// An existing installation can safely rerun the migration runner.
	if err := migrations.NewRunner(restoredDB).Run(ctx, upgrade); err != nil {
		t.Fatalf("idempotent runner: %v", err)
	}
}

// Test-only fixture boundary: never accept TCP, credentials, aliases, query
// overrides or a reused mission database. Allocation freshness is owned by the
// caller's create-without-reuse harness; the original prefix is retained.
func authUpgradeWorkspaceDSN(raw string) (*url.URL, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("invalid workspace fixture URL")
	}
	q, err := url.ParseQuery(u.RawQuery)
	if err != nil || u.Scheme != "postgres" || u.Host != "" || u.User != nil || u.Fragment != "" || !regexp.MustCompile(`^/superso_auth_upgrade_test_[0-9a-f]{32}$`).MatchString(u.Path) || q.Get("host") != "/Users/abdullahi/Desktop/superso_live/.run/p10/socket" || q.Get("port") != "55510" || q.Get("user") != "postgres" || q.Get("sslmode") != "disable" {
		return nil, fmt.Errorf("expected disposable workspace fixture")
	}
	for key, values := range q {
		if len(values) != 1 || (key != "host" && key != "port" && key != "user" && key != "sslmode") {
			return nil, fmt.Errorf("invalid workspace fixture options")
		}
	}
	return u, nil
}
func authUpgradeWorkspaceServer(t *testing.T, db *database.DB, expected string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var name, user, port, sockets string
	var unix bool
	err := db.QueryRowContext(ctx, `SELECT current_database(),current_user,inet_server_addr() IS NULL,current_setting('port'),current_setting('unix_socket_directories')`).Scan(&name, &user, &unix, &port, &sockets)
	if err != nil || name != expected || user != "postgres" || !unix || port != "55510" || sockets != "/Users/abdullahi/Desktop/superso_live/.run/p10/socket" {
		db.Close()
		t.Fatal("refusing unqualified workspace fixture server")
	}
}
func TestAuthUpgradeWorkspaceFixtureDSNGuard(t *testing.T) {
	valid := "postgres:///superso_auth_upgrade_test_" + strings.Repeat("a", 32) + "?host=%2FUsers%2Fabdullahi%2FDesktop%2Fsuperso_live%2F.run%2Fp10%2Fsocket&port=55510&user=postgres&sslmode=disable"
	if u, err := authUpgradeWorkspaceDSN(valid); err != nil || u == nil {
		t.Fatal("owned workspace fixture rejected")
	}
	for _, raw := range []string{
		"",
		strings.Replace(valid, "postgres:///", "postgres://localhost/", 1),
		strings.Replace(valid, "postgres:///", "postgres://postgres@/", 1),
		strings.Replace(valid, "postgres:", "postgresql:", 1),
		strings.Replace(valid, "%2FUsers%2Fabdullahi%2FDesktop%2Fsuperso_live%2F.run%2Fp10%2Fsocket", "%2Ftmp", 1),
		strings.Replace(valid, "superso_auth_upgrade_test_", "not_owned_", 1),
		strings.Replace(valid, strings.Repeat("a", 32), strings.Repeat("a", 31), 1),
		strings.Replace(valid, strings.Repeat("a", 32), strings.Repeat("A", 32), 1),
		strings.Replace(valid, "&port=55510", "", 1),
		strings.Replace(valid, "port=55510", "port=5432", 1),
		strings.Replace(valid, "user=postgres", "user=other", 1),
		strings.Replace(valid, "sslmode=disable", "sslmode=require", 1),
		valid + "&host=%2Ftmp",
		valid + "&user=postgres",
		valid + "&search_path=public",
		valid + "#fragment",
		valid + "&bad=%ZZ",
		valid + "&bad=x;y",
	} {
		if _, err := authUpgradeWorkspaceDSN(raw); err == nil {
			t.Fatal("unsafe fixture URL accepted")
		}
	}
}

// PG16 tools are already installed/qualified; only these fixed executable names
// are permitted. No inherited password, service, endpoint or prompt fallback.
func authUpgradeFixtureCommand(t *testing.T, ctx context.Context, directory, program string, args ...string) *exec.Cmd {
	t.Helper()
	switch program {
	case "createdb", "dropdb", "pg_dump", "pg_restore":
	default:
		t.Fatal("unapproved fixture CLI program")
	}
	cmd := exec.CommandContext(ctx, "/opt/homebrew/opt/postgresql@16/bin/"+program, args...)
	cmd.Env = []string{"PATH=/opt/homebrew/opt/postgresql@16/bin:/usr/bin:/bin", "TMPDIR=" + directory, "PGPASSFILE=" + filepath.Join(directory, "no-password-file"), "PGSERVICEFILE=" + filepath.Join(directory, "no-service-file"), "PGSYSCONFDIR=" + directory, "PGSSLMODE=disable"}
	return cmd
}
func TestAuthUpgradeFixtureCLIEnvironment(t *testing.T) {
	directory := "/Users/abdullahi/Desktop/superso_live/.run/qa-skipped/synthetic-command-only"
	for _, program := range []string{"createdb", "dropdb", "pg_dump", "pg_restore"} {
		cmd := authUpgradeFixtureCommand(t, context.Background(), directory, program, "-w", "-h", "/Users/abdullahi/Desktop/superso_live/.run/p10/socket", "-p", "55510", "-U", "postgres")
		if cmd.Path != "/opt/homebrew/opt/postgresql@16/bin/"+program || len(cmd.Env) != 6 || len(cmd.Args) != 8 {
			t.Fatal("fixture CLI shape changed")
		}
		for _, v := range cmd.Env {
			if strings.HasPrefix(v, "PGPASSWORD=") || strings.HasPrefix(v, "PGSERVICE=") || strings.HasPrefix(v, "PGHOST=") || strings.HasPrefix(v, "DATABASE_URL=") {
				t.Fatal("fixture CLI inherited connection authority")
			}
		}
		if cmd.Env[2] != "PGPASSFILE="+filepath.Join(directory, "no-password-file") || cmd.Env[3] != "PGSERVICEFILE="+filepath.Join(directory, "no-service-file") {
			t.Fatal("fixture CLI password/service fallback enabled")
		}
	}
}
