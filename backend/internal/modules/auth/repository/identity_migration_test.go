package repository

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
	"superso.io/core/internal/migrations"
	authMigrations "superso.io/core/internal/modules/auth/migrations"
)

func TestIdentityMigrationRejectsDuplicatesAndScopesUniqueness(t *testing.T) {
	dsn := os.Getenv("AUTH_IDENTITY_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("AUTH_IDENTITY_TEST_DATABASE_URL disposable local database required")
	}
	u, err := authIdentityWorkspaceDSN(dsn)
	if err != nil {
		t.Fatal("expected disposable local database")
	}
	db, err := database.Connect(dsn)
	if err != nil {
		t.Fatal(err)
	}
	authIdentityWorkspaceServer(t, db, strings.TrimPrefix(u.Path, "/"))
	defer db.Close()
	ctx := context.Background()
	if _, err := db.ExecContext(ctx, `CREATE TABLE projects(id UUID PRIMARY KEY); CREATE TABLE admins(id UUID PRIMARY KEY)`); err != nil {
		t.Fatal(err)
	}
	// auth_002 adds public_id, which the repository lookups below select.
	if err := migrations.NewRunner(db).Run(ctx, authMigrations.All[:2]); err != nil {
		t.Fatal(err)
	}
	a, b, u1, u2 := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	if _, err := db.ExecContext(ctx, `INSERT INTO projects(id) VALUES($1),($2)`, a, b); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO auth_users(id,project_id,email,phone) VALUES($1,$2,'Case@Example.test','+252615000001'),($3,$2,'case@example.test','+252615000002')`, u1, a, u2); err != nil {
		t.Fatal(err)
	}
	if err := migrations.NewRunner(db).Run(ctx, []migrations.Migration{authMigrations.All[16]}); err == nil {
		t.Fatal("migration accepted duplicate active email")
	}
	var found int
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM information_schema.columns WHERE table_name='auth_users' AND column_name='metadata'`).Scan(&found); err != nil || found != 0 {
		t.Fatalf("failed migration was not atomic: %d %v", found, err)
	}
	if _, err := db.ExecContext(ctx, `UPDATE auth_users SET email='different@example.test' WHERE id=$1`, u2); err != nil {
		t.Fatal(err)
	}
	if err := migrations.NewRunner(db).Run(ctx, []migrations.Migration{authMigrations.All[16]}); err != nil {
		t.Fatal(err)
	}
	// The additive upgrade preserves pre-existing identity and verification
	// state while supplying neutral role/metadata defaults.
	var keptID uuid.UUID
	var keptEmail, role, metadata string
	var verified bool
	if err := db.QueryRowContext(ctx, `SELECT id,email,role,metadata::text,verified FROM auth_users WHERE id=$1`, u1).Scan(&keptID, &keptEmail, &role, &metadata, &verified); err != nil {
		t.Fatal(err)
	}
	if keptID != u1 || keptEmail != "Case@Example.test" || role != "user" || metadata != "{}" || verified {
		t.Fatalf("legacy identity changed during upgrade: id=%s email=%s role=%s metadata=%s verified=%v", keptID, keptEmail, role, metadata, verified)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO auth_users(project_id,email,phone) VALUES($1,'CASE@example.test','+252615000003')`, a); err == nil {
		t.Fatal("duplicate email in same project accepted")
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO auth_users(project_id,email,phone) VALUES($1,'case@example.test','+252615000001')`, b); err != nil {
		t.Fatalf("cross-project identity should be independent: %v", err)
	}
	if _, err := db.ExecContext(ctx, `UPDATE auth_users SET email='CASE@example.test' WHERE id=$1`, u2); err == nil {
		t.Fatal("concurrent-safe unique update missing")
	}
	// An existing formatted international number must not silently collide
	// with a canonical identity when the additive phone index is installed.
	var collision uuid.UUID = uuid.New()
	if _, err := db.ExecContext(ctx, `INSERT INTO auth_users(id,project_id,email,phone) VALUES($1,$2,'formatted@example.test','+252 (61) 500-0001')`, collision, a); err != nil {
		t.Fatal(err)
	}
	phoneMigration := authMigrations.All[18]
	if err := migrations.NewRunner(db).Run(ctx, []migrations.Migration{phoneMigration}); err == nil {
		t.Fatal("phone migration accepted same-project canonical collision")
	}
	if _, err := db.ExecContext(ctx, `DELETE FROM auth_users WHERE id=$1`, collision); err != nil {
		t.Fatal(err)
	}
	if err := migrations.NewRunner(db).Run(ctx, []migrations.Migration{phoneMigration}); err != nil {
		t.Fatal(err)
	}
	var keptPhone string
	if err := db.QueryRowContext(ctx, `SELECT phone FROM auth_users WHERE id=$1`, u1).Scan(&keptPhone); err != nil || keptPhone != "+252615000001" {
		t.Fatalf("migration altered existing canonical phone: %q %v", keptPhone, err)
	}
	// Rows that predate auth_002 have a NULL public_id and must still resolve.
	if _, err := NewUserRepository(db).FindByPhone(ctx, "+252 (61) 500-0001", a); err != nil {
		t.Fatalf("formatted lookup did not resolve legacy identity: %v", err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO auth_users(project_id,email,phone) VALUES($1,'new@example.test','+252 61 500 0001')`, a); err == nil {
		t.Fatal("new formatted duplicate accepted after migration")
	}
	c := uuid.New()
	if _, err := db.ExecContext(ctx, `INSERT INTO projects(id) VALUES($1)`, c); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO auth_users(project_id,email,phone) VALUES($1,'cross-project@example.test','+252 61 500 0001')`, c); err != nil {
		t.Fatalf("cross-project formatted phone rejected: %v", err)
	}
}

// Test-only fixture boundary: never accept TCP, credentials, aliases, query
// overrides or a reused mission database. Allocation freshness is owned by the
// caller's create-without-reuse harness; the original prefix is retained.
func authIdentityWorkspaceDSN(raw string) (*url.URL, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("invalid workspace fixture URL")
	}
	q, err := url.ParseQuery(u.RawQuery)
	if err != nil || u.Scheme != "postgres" || u.Host != "" || u.User != nil || u.Fragment != "" || !regexp.MustCompile(`^/superso_identity_test_[0-9a-f]{32}$`).MatchString(u.Path) || q.Get("host") != "/Users/abdullahi/Desktop/superso_live/.run/p10/socket" || q.Get("port") != "55510" || q.Get("user") != "postgres" || q.Get("sslmode") != "disable" {
		return nil, fmt.Errorf("expected disposable workspace fixture")
	}
	for key, values := range q {
		if len(values) != 1 || (key != "host" && key != "port" && key != "user" && key != "sslmode") {
			return nil, fmt.Errorf("invalid workspace fixture options")
		}
	}
	return u, nil
}
func authIdentityWorkspaceServer(t *testing.T, db *database.DB, expected string) {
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
func TestAuthIdentityWorkspaceFixtureDSNGuard(t *testing.T) {
	valid := "postgres:///superso_identity_test_" + strings.Repeat("a", 32) + "?host=%2FUsers%2Fabdullahi%2FDesktop%2Fsuperso_live%2F.run%2Fp10%2Fsocket&port=55510&user=postgres&sslmode=disable"
	if u, err := authIdentityWorkspaceDSN(valid); err != nil || u == nil {
		t.Fatal("owned workspace fixture rejected")
	}
	for _, raw := range []string{
		"",
		strings.Replace(valid, "postgres:///", "postgres://localhost/", 1),
		strings.Replace(valid, "postgres:///", "postgres://postgres@/", 1),
		strings.Replace(valid, "postgres:", "postgresql:", 1),
		strings.Replace(valid, "%2FUsers%2Fabdullahi%2FDesktop%2Fsuperso_live%2F.run%2Fp10%2Fsocket", "%2Ftmp", 1),
		strings.Replace(valid, "superso_identity_test_", "not_owned_", 1),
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
		if _, err := authIdentityWorkspaceDSN(raw); err == nil {
			t.Fatal("unsafe fixture URL accepted")
		}
	}
}
