package repository

import (
	"context"
	"net/url"
	"os"
	"strings"
	"testing"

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
	u, err := url.Parse(dsn)
	if err != nil || u.Host != "" || u.Query().Get("host") != "/tmp" || !strings.HasPrefix(u.Path, "/superso_identity_test_") {
		t.Fatal("expected disposable local database")
	}
	db, err := database.Connect(dsn)
	if err != nil {
		t.Fatal(err)
	}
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
