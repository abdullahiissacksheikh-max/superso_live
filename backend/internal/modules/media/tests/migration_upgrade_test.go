package tests

// Upgrade-path test for migration 014: a database at migration 013 holding
// legacy and corrupt rows (the shapes the forensic audit found possible) is
// upgraded, and the result must satisfy every new invariant.

import (
	"context"
	"database/sql"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
	"superso.io/core/internal/migrations"
)

func TestMigration014UpgradePath(t *testing.T) {
	dsn := os.Getenv("MEDIA_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("MEDIA_TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	root, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	dbName := "media_upgrade_" + strings.ReplaceAll(uuid.NewString()[:8], "-", "")
	if _, err := root.ExecContext(ctx, "CREATE DATABASE "+dbName); err != nil {
		t.Fatalf("create database: %v", err)
	}
	defer func() { _, _ = root.ExecContext(ctx, "DROP DATABASE IF EXISTS "+dbName+" WITH (FORCE)") }()
	u, _ := url.Parse(dsn)
	u.Path = "/" + dbName
	db, err := database.Connect(u.String())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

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
