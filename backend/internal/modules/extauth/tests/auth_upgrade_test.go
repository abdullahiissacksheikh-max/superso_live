package tests

import (
	"bytes"
	"context"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"testing"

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
	u, err := url.Parse(dsn)
	if err != nil || u.Host != "" || u.Query().Get("host") != "/tmp" || !strings.HasPrefix(u.Path, "/superso_auth_upgrade_test_") {
		t.Fatal("expected disposable local database")
	}
	if prod := os.Getenv("DATABASE_URL"); prod != "" && prod == dsn {
		t.Fatal("refusing production database")
	}
	db, err := database.Connect(dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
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
	restoredName := sourceName + "_restored"
	if out, err := exec.Command("createdb", "-h", "/tmp", restoredName).CombinedOutput(); err != nil {
		t.Fatalf("create restore DB: %v %s", err, out)
	}
	defer func() { _ = exec.Command("dropdb", "-h", "/tmp", restoredName).Run() }()
	var archive bytes.Buffer
	var dumpErrors bytes.Buffer
	dump := exec.Command("pg_dump", "-Fc", "-h", "/tmp", "-d", sourceName)
	dump.Stdout = &archive
	dump.Stderr = &dumpErrors
	if err := dump.Run(); err != nil {
		t.Fatalf("legacy backup: %v %s", err, dumpErrors.String())
	}
	restore := exec.Command("pg_restore", "-h", "/tmp", "-d", restoredName)
	restore.Stdin = bytes.NewReader(archive.Bytes())
	if out, err := restore.CombinedOutput(); err != nil {
		t.Fatalf("restore legacy backup: %v %s", err, out)
	}
	restoredURL := *u
	restoredURL.Path = "/" + restoredName
	restoredDB, err := database.Connect(restoredURL.String())
	if err != nil {
		t.Fatal(err)
	}
	defer restoredDB.Close()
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
