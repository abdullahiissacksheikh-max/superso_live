package repository

import (
	"context"
	"database/sql"
	"errors"
	"reflect"
	"testing"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/database/model"
)

// Legacy rows held only the most recent content revision. A migrated head
// starts at one, even when its first recoverable content revision is higher.
func TestLegacyRuleUpgradePreservesNoninitialRevision(t *testing.T) {
	db, project := legacyMetadataPG(t)
	other, path := uuid.New(), "legacy_notes"
	if _, err := db.Exec("INSERT INTO projects(id) VALUES($1)", other); err != nil {
		t.Fatal(err)
	}
	_, err := db.Exec(`INSERT INTO db_rules(project_id,collection,rules,version,is_deployed)
		VALUES ($1,$3,'{"read":"auth","write":false}',17,true),
		       ($2,$3,'{"read":false,"write":false}',16,true)`, project, other, path)
	if err != nil {
		t.Fatal(err)
	}
	applyRulesRevisionMigration(t, db)

	ctx := context.Background()
	repo := NewRulesRepository(db).(TransactionalRulesRepository)
	checkLive := func(p uuid.UUID, head int64, draft, live int, want model.RuleSet) {
		t.Helper()
		got, err := repo.GetLive(ctx, p, &path)
		if err != nil {
			t.Fatal(err)
		}
		if !got.IsDeployed || got.HeadRevision != head || got.Version != draft ||
			got.LiveRevision == nil || *got.LiveRevision != live || !reflect.DeepEqual(got.Rules, want) {
			t.Fatalf("incorrect migrated rule at head %d (draft %d, live %d): %+v", head, draft, live, got)
		}
	}
	tx := func(f func(*sql.Tx) error) error { return repo.InProjectTx(ctx, project, f) }
	legacy := model.RuleSet{Read: "auth", Write: false}
	checkLive(project, 1, 17, 17, legacy)
	checkLive(other, 1, 16, 16, model.DefaultRuleSet)

	expected := int64(1)
	before := legacyRuleSnapshot(t, db)
	err = tx(func(dbtx *sql.Tx) error {
		_, err := repo.RollbackTx(ctx, dbtx, project, &path, 16, &expected, "fixture-owner")
		return err
	})
	if !errors.Is(err, model.ErrRuleNotFound) || legacyRuleSnapshot(t, db) != before {
		t.Fatal("rollback into unrecorded pre-migration history did not fail atomically", err)
	}
	if err := tx(func(dbtx *sql.Tx) error {
		_, err := repo.UpsertTx(ctx, dbtx, project, &path, model.PublicRuleSet, &expected, "fixture-owner")
		return err
	}); err != nil {
		t.Fatal(err)
	}
	checkLive(project, 2, 18, 17, legacy)

	expected = 2
	if err := tx(func(dbtx *sql.Tx) error {
		return repo.DeployTx(ctx, dbtx, project, &path, &expected, 18, "fixture-owner")
	}); err != nil {
		t.Fatal(err)
	}
	checkLive(project, 3, 18, 18, model.PublicRuleSet)
	expected = 3
	if err := tx(func(dbtx *sql.Tx) error {
		_, err := repo.RollbackTx(ctx, dbtx, project, &path, 17, &expected, "fixture-owner")
		return err
	}); err != nil {
		t.Fatal(err)
	}
	checkLive(project, 4, 19, 18, model.PublicRuleSet)
	expected = 4
	if err := tx(func(dbtx *sql.Tx) error {
		return repo.DeployTx(ctx, dbtx, project, &path, &expected, 19, "fixture-owner")
	}); err != nil {
		t.Fatal(err)
	}
	checkLive(project, 5, 19, 19, legacy)
	checkLive(other, 1, 16, 16, model.DefaultRuleSet)
	if err := tx(func(dbtx *sql.Tx) error {
		items, err := repo.HistoryTx(ctx, dbtx, project, &path, 0, 100)
		if err != nil {
			return err
		}
		if len(items) != 3 {
			t.Fatalf("history contains %d revisions, want 3", len(items))
		}
		for i, source := range []string{"rollback", "save", "migration"} {
			if items[i].Revision != 19-i || items[i].Source != source {
				t.Errorf("history[%d] = (%d, %q)", i, items[i].Revision, items[i].Source)
			}
		}
		if !reflect.DeepEqual(items[0].Rules, legacy) || !reflect.DeepEqual(items[2].Rules, legacy) {
			t.Fatal("rollback or migration changed legacy expression")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}
