package management

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/google/uuid"
)

func TestPostgresExternalMutationRecordsAtomicHistory(t *testing.T) {
	db, project, owner := coordinatorFixture(t)
	s := New(db, &probeAdapter{}, nil)
	ctx := context.Background()
	apply := func(event string, callback func(*sql.Tx) error) error {
		tx, err := db.BeginTx(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback()
		if err = s.RecordExternalMutationTx(ctx, tx, project, owner.String(), event, func() error { return callback(tx) }); err != nil {
			return err
		}
		return tx.Commit()
	}
	if err := apply("dashboard.rules.draft", func(tx *sql.Tx) error {
		_, err := tx.Exec(`INSERT INTO probe(project_id,command) VALUES($1,'dashboard')`, project)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	var revision, count int
	if err := db.QueryRow(`SELECT revision FROM management_project_heads WHERE project_id=$1`, project).Scan(&revision); err != nil || revision != 1 {
		t.Fatalf("head %d: %v", revision, err)
	}
	var actor uuid.UUID
	var event string
	if err := db.QueryRow(`SELECT actor_id,event FROM management_audit WHERE project_id=$1 AND before_revision=0 AND after_revision=1 AND grant_id IS NULL`, project).Scan(&actor, &event); err != nil || actor != owner || event != "dashboard.rules.draft" {
		t.Fatalf("attribution %s %s: %v", actor, event, err)
	}
	for rev, expected := range []int{0, 1} {
		if err := db.QueryRow(`SELECT (configuration->>'count')::int FROM management_snapshots WHERE project_id=$1 AND revision=$2`, project, rev).Scan(&count); err != nil || count != expected {
			t.Fatalf("snapshot %d: %d %v", rev, count, err)
		}
	}
	failed := errors.New("synthetic resource failure")
	if err := apply("dashboard.rules.deploy", func(tx *sql.Tx) error {
		if _, err := tx.Exec(`INSERT INTO probe(project_id,command) VALUES($1,'rolled-back')`, project); err != nil {
			return err
		}
		return failed
	}); !errors.Is(err, failed) {
		t.Fatalf("lost resource failure: %v", err)
	}
	if err := db.QueryRow(`SELECT count(*) FROM probe WHERE project_id=$1`, project).Scan(&count); err != nil || count != 1 {
		t.Fatalf("partial write committed: %d %v", count, err)
	}
	if err := db.QueryRow(`SELECT count(*) FROM management_audit WHERE project_id=$1`, project).Scan(&count); err != nil || count != 1 {
		t.Fatalf("failed audit committed: %d %v", count, err)
	}
	if err := db.QueryRow(`SELECT count(*) FROM management_snapshots WHERE project_id=$1`, project).Scan(&count); err != nil || count != 2 {
		t.Fatalf("failed snapshot committed: %d %v", count, err)
	}
	if err := apply("system.collection.ensure", func(*sql.Tx) error { return nil }); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT revision FROM management_project_heads WHERE project_id=$1`, project).Scan(&revision); err != nil || revision != 1 {
		t.Fatalf("no-op invalidated plan head %d %v", revision, err)
	}
	if err := db.QueryRow(`SELECT count(*) FROM management_audit WHERE project_id=$1`, project).Scan(&count); err != nil || count != 1 {
		t.Fatalf("no-op fabricated mutation audit %d %v", count, err)
	}
	if err := db.QueryRow(`SELECT count(*) FROM management_snapshots WHERE project_id=$1`, project).Scan(&count); err != nil || count != 2 {
		t.Fatalf("no-op fabricated revision %d %v", count, err)
	}
	if _, err := db.Exec(`UPDATE management_project_heads SET active_operation=$1 WHERE project_id=$2`, uuid.New(), project); err != nil {
		t.Fatal(err)
	}
	called := false
	if err := apply("dashboard.rules.delete", func(*sql.Tx) error { called = true; return nil }); safeError(err) != "PROJECT_BUSY" || called {
		t.Fatalf("busy write reached module: %v, called=%v", err, called)
	}
}
