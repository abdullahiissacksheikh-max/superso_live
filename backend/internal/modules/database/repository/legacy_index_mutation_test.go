package repository

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/google/uuid"
	"superso.io/core/internal/authz"
	"superso.io/core/internal/database"
	dbErrors "superso.io/core/internal/modules/database/errors"
	dbmigrations "superso.io/core/internal/modules/database/migrations"
	"superso.io/core/internal/modules/database/model"
)

func legacyIndexPG(t *testing.T) (*database.DB, uuid.UUID, *indexRepository) {
	t.Helper()
	db, p := legacyMetadataPG(t)
	applyRulesRevisionMigration(t, db)
	for _, m := range dbmigrations.All {
		if m.Name == "database_007_physical_indexes" {
			if _, err := db.Exec(m.SQL); err != nil {
				t.Fatal(err)
			}
		}
	}
	if _, err := db.Exec(`CREATE TABLE legacy_index_recordings(project_id uuid,actor text,action text,target text)`); err != nil {
		t.Fatal(err)
	}
	return db, p, NewIndexRepository(db).(*indexRepository)
}
func legacyIndexDefinition(p uuid.UUID) *model.Index {
	return &model.Index{ProjectID: p, Collection: "notes", Name: "by_value", IndexType: model.IndexTypeSingleField, Fields: []model.IndexField{{Field: "value", Order: "asc"}}, Status: model.IndexStatusBuilding}
}
func recordingIndexHook(t *testing.T, fail *bool) IndexMutationRecorder {
	return func(ctx context.Context, tx *sql.Tx, p uuid.UUID, apply func() error) error {
		details, ok := authz.MutationDetails(ctx)
		if !ok {
			t.Fatal("missing mutation context")
		}
		if _, err := uuid.Parse(details.Actor); err != nil {
			t.Fatal("actor is not authenticated UUID")
		}
		if err := apply(); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO legacy_index_recordings VALUES($1,$2,$3,$4)`, p, details.Actor, details.Action, details.Name); err != nil {
			return err
		}
		if *fail {
			return errors.New("fixture recorder failure")
		}
		return nil
	}
}
func TestLegacyIndexMutationsRecordAtomicallyAndSkipNoops(t *testing.T) {
	db, p, r := legacyIndexPG(t)
	actor := uuid.New()
	ctx := authz.WithMutationDetails(context.Background(), actor.String(), "forged action", "forged target")
	fail := false
	r.SetMutationRecorder(recordingIndexHook(t, &fail))
	idx, err := r.Create(ctx, legacyIndexDefinition(p))
	if err != nil {
		t.Fatal(err)
	}
	if idx.Revision != 1 || idx.ImplementationState != "legacy_definition" || idx.PhysicalVerified {
		t.Fatal("legacy create changed compatibility state")
	}
	if err = r.UpdateStatus(ctx, p, idx.ID, model.IndexStatusReady, nil); err != nil {
		t.Fatal(err)
	}
	idx, err = r.Rename(ctx, p, idx.ID, "by_value_new")
	if err != nil {
		t.Fatal(err)
	}
	if idx.Revision != 3 {
		t.Fatal("config changes did not increment resource revision")
	}
	before := idx.UpdatedAt
	if err = r.UpdateStatus(ctx, p, idx.ID, model.IndexStatusReady, nil); err != nil {
		t.Fatal(err)
	}
	idx, err = r.Rename(ctx, p, idx.ID, idx.Name)
	if err != nil {
		t.Fatal(err)
	}
	if idx.Revision != 3 || !idx.UpdatedAt.Equal(before) {
		t.Fatal("no-op changed resource revision/timestamp")
	}
	if err = r.IncrementQueryCount(ctx, idx.ID); err != nil {
		t.Fatal(err)
	}
	var count int
	if err = db.QueryRow(`SELECT count(*) FROM legacy_index_recordings`).Scan(&count); err != nil || count != 3 {
		t.Fatal("no-op/runtime counter entered recorder")
	}
	var attributed bool
	if err = db.QueryRow(`SELECT bool_and(project_id=$1 AND actor=$2 AND target=$3 AND action IN ('indexes.create','indexes.status','indexes.rename')) FROM legacy_index_recordings`, p, actor.String(), idx.ID.String()).Scan(&attributed); err != nil || !attributed {
		t.Fatal("recorder lost authoritative attribution")
	}
	// A recorder failure after its callback must roll back both domain and audit.
	fail = true
	if err = r.UpdateStatus(ctx, p, idx.ID, model.IndexStatusDisabled, nil); err == nil {
		t.Fatal("failed recorder committed status")
	}
	if _, err = r.Rename(ctx, p, idx.ID, "must_rollback"); err == nil {
		t.Fatal("failed recorder committed rename")
	}
	current, err := r.Get(ctx, p, idx.ID)
	if err != nil || current.Name != idx.Name || current.Revision != 3 {
		t.Fatal("recorder failure left domain changes")
	}
	if _, err = r.Create(ctx, legacyIndexDefinition(p)); err == nil {
		t.Fatal("failed recorder committed create")
	}
	if err = r.Delete(ctx, p, idx.ID); err == nil {
		t.Fatal("failed recorder committed delete")
	}
	if err = db.QueryRow(`SELECT count(*) FROM db_indexes`).Scan(&count); err != nil || count != 1 {
		t.Fatal("create/delete rollback lost catalog")
	}
	fail = false
	if err = r.Delete(ctx, p, idx.ID); err != nil {
		t.Fatal(err)
	}
	if err = db.QueryRow(`SELECT count(*) FROM legacy_index_recordings`).Scan(&count); err != nil || count != 4 {
		t.Fatal("rollback changed audit count or delete was not recorded")
	}
}
func TestLegacyIndexMutationsRemainProjectScoped(t *testing.T) {
	db, p, r := legacyIndexPG(t)
	ctx := context.Background()
	idx, err := r.Create(ctx, legacyIndexDefinition(p))
	if err != nil {
		t.Fatal(err)
	}
	calls := 0
	r.SetMutationRecorder(func(context.Context, *sql.Tx, uuid.UUID, func() error) error {
		calls++
		return errors.New("unexpected foreign hook")
	})
	foreign := uuid.New()
	if err = r.UpdateStatus(ctx, foreign, idx.ID, model.IndexStatusReady, nil); !errors.Is(err, dbErrors.ErrIndexNotFound) {
		t.Fatal("foreign status accepted")
	}
	if _, err = r.Rename(ctx, foreign, idx.ID, "foreign"); !errors.Is(err, dbErrors.ErrIndexNotFound) {
		t.Fatal("foreign rename accepted")
	}
	if err = r.Delete(ctx, foreign, idx.ID); !errors.Is(err, dbErrors.ErrIndexNotFound) {
		t.Fatal("foreign delete accepted")
	}
	current, err := r.Get(ctx, p, idx.ID)
	if err != nil || current.Name != idx.Name || current.Revision != 1 || calls != 0 {
		t.Fatal("foreign operation changed catalog or invoked recorder")
	}
	var count int
	if err = db.QueryRow(`SELECT count(*) FROM legacy_index_recordings`).Scan(&count); err != nil || count != 0 {
		t.Fatal("foreign audit written")
	}
}
func TestLegacyIndexManagedLifecycleCannotBeBypassed(t *testing.T) {
	db, p, r := legacyIndexPG(t)
	ctx := context.Background()
	idx, err := r.Create(ctx, legacyIndexDefinition(p))
	if err != nil {
		t.Fatal(err)
	}
	// Synthetic managed catalog identity only: no physical DDL/readiness proof.
	if _, err = db.Exec(`UPDATE db_indexes SET implementation_state='managed',state='ready',status='ready',physical_verified=true,physical_names='["fixture_physical"]' WHERE id=$1`, idx.ID); err != nil {
		t.Fatal(err)
	}
	calls := 0
	r.SetMutationRecorder(func(ctx context.Context, tx *sql.Tx, p uuid.UUID, apply func() error) error { calls++; return apply() })
	require409 := func(err error) {
		t.Helper()
		var de *dbErrors.DatabaseError
		if !errors.As(err, &de) || de.StatusCode != 409 || de.Code != "INDEX_MANAGEMENT_REQUIRED" {
			t.Fatalf("missing lifecycle conflict: %v", err)
		}
	}
	require409(r.UpdateStatus(ctx, p, idx.ID, model.IndexStatusDisabled, nil))
	require409(r.UpdateStatus(ctx, p, idx.ID, model.IndexStatusReady, nil))
	require409(r.Delete(ctx, p, idx.ID))
	if calls != 0 {
		t.Fatal("rejected lifecycle bypass entered recorder")
	}
	renamed, err := r.Rename(ctx, p, idx.ID, "safe_metadata_name")
	if err != nil || renamed.Revision != 2 || calls != 1 || !renamed.PhysicalVerified || len(renamed.PhysicalNames) != 1 {
		t.Fatal("ready managed rename changed physical state")
	}
	unchanged, err := r.Rename(ctx, p, idx.ID, renamed.Name)
	if err != nil || unchanged.Revision != renamed.Revision || calls != 1 {
		t.Fatal("managed no-op rename changed revision or audit")
	}
	op := uuid.New()
	if _, err = db.Exec(`INSERT INTO db_index_jobs(id,project_id,operation_id,index_id,action,source_revision,generation,definition) VALUES($1,$2,$3,$4,'rebuild',2,0,'{}')`, uuid.New(), p, op, idx.ID); err != nil {
		t.Fatal(err)
	}
	_, err = r.Rename(ctx, p, idx.ID, "busy_rename")
	require409(err)
	if calls != 1 {
		t.Fatal("busy rename entered recorder")
	}
	if _, err = db.Exec(`UPDATE db_index_jobs SET state='completed'`); err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(`UPDATE db_indexes SET state='failed',status='error',physical_verified=false WHERE id=$1`, idx.ID); err != nil {
		t.Fatal(err)
	}
	_, err = r.Rename(ctx, p, idx.ID, "failed_rename")
	require409(err)
}
