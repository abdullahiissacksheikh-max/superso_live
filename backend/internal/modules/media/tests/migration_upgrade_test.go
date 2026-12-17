package tests

// Upgrade-path test for migration 014: a database at migration 013 holding
// legacy and corrupt rows (the shapes the forensic audit found possible) is
// upgraded, and the result must satisfy every new invariant.

import (
	"context"
	"database/sql"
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
)

func TestMigration014UpgradePath(t *testing.T) {
	dsn := os.Getenv("MEDIA_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("MEDIA_TEST_DATABASE_URL not set")
	}
	u, err := mediaMigrationWorkspaceDSN(dsn)
	if err != nil {
		t.Fatal("expected disposable workspace media migration database")
	}
	if value := os.Getenv("DATABASE_URL"); value != "" && value == dsn {
		t.Fatal("refusing shared database configuration")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	root, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal("open migration fixture failed")
	}
	defer root.Close()
	mediaMigrationWorkspaceServer(t, root, strings.TrimPrefix(u.Path, "/"))
	dbName := "prog_qa_media_migration_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	childURL := *u
	childURL.Path = "/" + dbName
	if _, err := mediaMigrationWorkspaceDSN(childURL.String()); err != nil || dbName == strings.TrimPrefix(u.Path, "/") || len(dbName) > 63 {
		t.Fatal("invalid child fixture identity")
	}
	if _, err := root.ExecContext(ctx, "CREATE DATABASE "+dbName); err != nil {
		t.Fatal("create fresh migration fixture failed")
	}
	t.Logf("created owned media migration fixture %s", dbName)
	var childOID uint32
	var childOwner string
	// On failed identity observation retain the new database, never guess.
	if err := root.QueryRowContext(ctx, `SELECT oid,pg_get_userbyid(datdba) FROM pg_database WHERE datname=$1`, dbName).Scan(&childOID, &childOwner); err != nil || childOID == 0 || childOwner != "postgres" {
		t.Fatal("child fixture identity unavailable; retained")
	}
	defer func() {
		if t.Failed() {
			t.Logf("retained failed media migration fixture %s", dbName)
			return
		}
		cleanup, stop := context.WithTimeout(context.Background(), 20*time.Second)
		defer stop()
		var oid uint32
		var owner string
		var active int
		err := root.QueryRowContext(cleanup, `SELECT oid,pg_get_userbyid(datdba),(SELECT count(*) FROM pg_stat_activity WHERE datname=$1) FROM pg_database WHERE datname=$1`, dbName).Scan(&oid, &owner, &active)
		if err != nil || oid != childOID || owner != childOwner || active != 0 {
			t.Error("child fixture identity or connections changed; retained")
			return
		}
		if _, err = root.ExecContext(cleanup, "DROP DATABASE "+dbName); err != nil {
			t.Error("child fixture cleanup failed; retained")
			return
		}
		var count int
		if err = root.QueryRowContext(cleanup, `SELECT count(*) FROM pg_database WHERE datname=$1`, dbName).Scan(&count); err != nil || count != 0 {
			t.Error("child fixture absence not verified")
			return
		}
		t.Logf("removed owned media migration fixture %s", dbName)
	}()
	db, err := database.Connect(childURL.String())
	if err != nil {
		t.Fatal("connect child migration fixture failed; retained")
	}
	// LIFO: close all child connections before cleanup observes active count.
	defer db.Close()
	mediaMigrationWorkspaceServer(t, db.DB, dbName)

	// 1. Bring the database to the pre-014 schema.
	var before, m014 []migrations.Migration
	for _, m := range platformMigrations() {
		if m.Name == "media_014" {
			m014 = append(m014, m)
			continue
		}
		before = append(before, m)
	}
	if len(m014) != 1 {
		t.Fatal("media_014 not registered")
	}
	if err := migrations.NewRunner(db).Run(ctx, before); err != nil {
		t.Fatalf("pre-014 migrations: %v", err)
	}
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := db.ExecContext(ctx, q, args...); err != nil {
			t.Fatalf("seed %q: %v", q, err)
		}
	}

	// 2. Seed legacy data.
	admin, p1, p2 := uuid.New(), uuid.New(), uuid.New()
	exec(`INSERT INTO admins (id, username, email, password_hash, full_name) VALUES ($1,'up','up@example.test','x','Up')`, admin)
	exec(`INSERT INTO projects (id, developer_id, name, slug) VALUES ($1,$3,'P1','p1-up'), ($2,$3,'P2','p2-up')`, p1, p2, admin)
	user := uuid.New()
	s1, s2 := uuid.New(), uuid.New()
	exec(`INSERT INTO live_sessions (id, project_id, title, status, session_mode, created_by) VALUES ($1,$2,'S1','live','lecture',$3)`, s1, p1, admin)
	exec(`INSERT INTO live_sessions (id, project_id, title, status, created_by) VALUES ($1,$2,'S2','live',$3)`, s2, p1, admin)
	// Duplicate rows for the same (session, user); one with a wrong project_id
	// and a legacy participant_state; a stale `joined`.
	dupOld, dupNew, other := uuid.New(), uuid.New(), uuid.New()
	exec(`INSERT INTO live_participants (id, session_id, project_id, user_id, display_name, status, participant_state, joined_at)
		VALUES ($1,$4,$5,$6,'Old','left','requested_stage', NOW() - INTERVAL '1 hour'),
		       ($2,$4,$7,$6,'New','joined','screen_presenter', NOW()),
		       ($3,$8,$5,NULL,'Other','active','bogus', NOW())`,
		dupOld, dupNew, other, s1, p1, user, p2, s2)
	// Corrupt cross-session rows: a track and a waiting entry in S1 that
	// reference S2's participant; S1's host pointing at S2's participant.
	exec(`INSERT INTO live_tracks (session_id, project_id, participant_id, track_id, kind, source) VALUES ($1,$2,$3,'t','audio','mic')`, s1, p1, other)
	exec(`INSERT INTO live_tracks (session_id, project_id, participant_id, track_id, kind, source) VALUES ($1,$2,$3,'ok','video','camera')`, s1, p1, dupNew)
	exec(`INSERT INTO waiting_room_queue (session_id, project_id, participant_id, status) VALUES ($1,$2,$3,'waiting')`, s1, p1, other)
	exec(`UPDATE live_sessions SET host_participant_id = $1 WHERE id = $2`, other, s1)

	// 3. Upgrade.
	if err := migrations.NewRunner(db).Run(ctx, append(before, m014...)); err != nil {
		t.Fatalf("migration 014 failed on legacy data: %v", err)
	}

	// 4. Invariants.
	one := func(q string, args ...any) int {
		t.Helper()
		var n int
		if err := db.QueryRowContext(ctx, q, args...).Scan(&n); err != nil {
			t.Fatalf("%q: %v", q, err)
		}
		return n
	}
	if n := one(`SELECT COUNT(*) FROM live_participants WHERE session_id=$1 AND user_id=$2`, s1, user); n != 1 {
		t.Fatalf("duplicates not detached: %d rows for (session,user)", n)
	}
	if n := one(`SELECT COUNT(*) FROM live_participants WHERE id=$1 AND user_id IS NULL AND disconnect_reason='deduplicated_v040'`, dupOld); n != 1 {
		t.Fatal("older duplicate not detached with history kept")
	}
	if n := one(`SELECT COUNT(*) FROM live_participants WHERE id=$1 AND project_id=$2`, dupNew, p1); n != 1 {
		t.Fatal("project_id not backfilled from the session")
	}
	if n := one(`SELECT COUNT(*) FROM live_participants WHERE status='joined'`); n != 0 {
		t.Fatal("stale joined rows survived")
	}
	if n := one(`SELECT COUNT(*) FROM live_participants WHERE id=$1 AND participant_state='presenter'`, dupNew); n != 1 {
		t.Fatal("legacy participant_state not normalised")
	}
	if n := one(`SELECT COUNT(*) FROM live_participants WHERE id=$1 AND status='left' AND participant_state='viewer'`, other); n != 1 {
		t.Fatal("invalid status/state not normalised")
	}
	if n := one(`SELECT COUNT(*) FROM live_sessions WHERE id=$1 AND session_mode='conference' AND host_participant_id IS NULL`, s1); n != 1 {
		t.Fatal("invalid session_mode / cross-session host not repaired")
	}
	if n := one(`SELECT COUNT(*) FROM live_tracks WHERE session_id=$1`, s1); n != 1 {
		t.Fatal("cross-session track not removed (or valid track lost)")
	}
	if n := one(`SELECT COUNT(*) FROM live_tracks WHERE track_id='ok' AND source='camera'`); n != 1 {
		t.Fatal("valid track damaged")
	}
	if n := one(`SELECT COUNT(*) FROM waiting_room_queue WHERE session_id=$1`, s1); n != 0 {
		t.Fatal("cross-session waiting entry not removed")
	}
	for _, tbl := range []string{"session_invitations", "session_links"} {
		if n := one(`SELECT COUNT(*) FROM information_schema.tables WHERE table_name=$1`, tbl); n != 0 {
			t.Fatalf("%s not dropped", tbl)
		}
	}

	// 5. The new constraints now reject the corruption classes.
	mustFail := func(what, q string, args ...any) {
		t.Helper()
		if _, err := db.ExecContext(ctx, q, args...); err == nil {
			t.Fatalf("%s accepted after 014", what)
		}
	}
	mustFail("duplicate (session,user)", `INSERT INTO live_participants (session_id, project_id, user_id, display_name) VALUES ($1,$2,$3,'dup')`, s1, p1, user)
	mustFail("cross-project participant", `INSERT INTO live_participants (session_id, project_id, display_name) VALUES ($1,$2,'x')`, s1, p2)
	mustFail("cross-session track", `INSERT INTO live_tracks (session_id, project_id, participant_id, track_id, kind, source) VALUES ($1,$2,$3,'z','audio','microphone')`, s2, p1, dupNew)
	mustFail("invalid status", `UPDATE live_participants SET status='active' WHERE id=$1`, dupNew)
	mustFail("invalid session mode", `UPDATE live_sessions SET session_mode='lecture' WHERE id=$1`, s1)

	// 6. Re-running is a no-op (idempotent guards).
	if _, err := db.ExecContext(ctx, m014[0].SQL); err != nil {
		t.Fatalf("014 is not idempotent: %v", err)
	}
}

// Fresh allocation is the caller's duty; reject every other endpoint/identity.
func mediaMigrationWorkspaceDSN(raw string) (*url.URL, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("invalid fixture URL")
	}
	q, err := url.ParseQuery(u.RawQuery)
	if err != nil || u.Scheme != "postgres" || u.Host != "" || u.User != nil || u.Fragment != "" || !regexp.MustCompile(`^/prog_qa_media_migration_[0-9a-f]{32}$`).MatchString(u.Path) || q.Get("host") != "/Users/abdullahi/Desktop/superso_live/.run/p10/socket" || q.Get("port") != "55510" || q.Get("user") != "postgres" || q.Get("sslmode") != "disable" {
		return nil, fmt.Errorf("expected disposable workspace fixture")
	}
	for key, values := range q {
		if len(values) != 1 || (key != "host" && key != "port" && key != "user" && key != "sslmode") {
			return nil, fmt.Errorf("invalid fixture options")
		}
	}
	return u, nil
}
func mediaMigrationWorkspaceServer(t *testing.T, db *sql.DB, expected string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var name, user, port, sockets string
	var unix bool
	err := db.QueryRowContext(ctx, `SELECT current_database(),current_user,inet_server_addr() IS NULL,current_setting('port'),current_setting('unix_socket_directories')`).Scan(&name, &user, &unix, &port, &sockets)
	if err != nil || name != expected || user != "postgres" || !unix || port != "55510" || sockets != "/Users/abdullahi/Desktop/superso_live/.run/p10/socket" {
		t.Fatal("refusing unqualified migration fixture server")
	}
}
func TestMediaMigrationWorkspaceFixtureDSNGuard(t *testing.T) {
	valid := "postgres:///prog_qa_media_migration_" + strings.Repeat("a", 32) + "?host=%2FUsers%2Fabdullahi%2FDesktop%2Fsuperso_live%2F.run%2Fp10%2Fsocket&port=55510&user=postgres&sslmode=disable"
	if u, err := mediaMigrationWorkspaceDSN(valid); err != nil || u == nil {
		t.Fatal("qualified fixture rejected")
	}
	for _, raw := range []string{"", strings.Replace(valid, "postgres:///", "postgres://localhost/", 1), strings.Replace(valid, "postgres:///", "postgres://postgres@/", 1), strings.Replace(valid, "postgres:", "postgresql:", 1), strings.Replace(valid, "prog_qa_media_migration_", "unowned_", 1), strings.Replace(valid, strings.Repeat("a", 32), strings.Repeat("a", 31), 1), strings.Replace(valid, strings.Repeat("a", 32), strings.Repeat("A", 32), 1), strings.Replace(valid, "%2FUsers%2Fabdullahi%2FDesktop%2Fsuperso_live%2F.run%2Fp10%2Fsocket", "%2Ftmp", 1), strings.Replace(valid, "&port=55510", "", 1), strings.Replace(valid, "port=55510", "port=5432", 1), strings.Replace(valid, "user=postgres", "user=other", 1), strings.Replace(valid, "sslmode=disable", "sslmode=require", 1), valid + "&user=postgres", valid + "&host=%2Ftmp", valid + "&password=x", valid + "&service=x", valid + "&search_path=public", valid + "#fragment", valid + "&bad=%ZZ", valid + "&bad=x;y"} {
		if _, err := mediaMigrationWorkspaceDSN(raw); err == nil {
			t.Fatal("unsafe fixture accepted")
		}
	}
}
