package repository

import (
	"context"
	"database/sql"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
	dbErrors "superso.io/core/internal/modules/database/errors"
	dbmigrations "superso.io/core/internal/modules/database/migrations"
	"superso.io/core/internal/modules/database/model"
)

// These tests qualify preservation primitives, not a public adoption operation.
func legacyMetadataPG(t *testing.T) (*database.DB, uuid.UUID) {
	t.Helper()
	raw := os.Getenv("PROG13_COLLECTIONS_TEST_DSN")
	if raw == "" {
		t.Skip("explicit workspace PROG13_COLLECTIONS_TEST_DSN required")
	}
	u, err := url.Parse(raw)
	socket := filepath.Join("/Users/abdullahi/Desktop/superso_live", ".run/p10/socket")
	if err != nil || u.Scheme != "postgres" || u.Host != "" || u.User != nil || u.Path != "/prog13_collections" || u.Query().Get("host") != socket || u.Query().Get("port") != "55510" || u.Query().Get("user") != "postgres" {
		t.Fatal("refusing nonfixture legacy metadata database")
	}
	for key := range u.Query() {
		if key != "host" && key != "port" && key != "user" && key != "sslmode" {
			t.Fatal("refusing unexpected fixture option")
		}
	}
	admin, err := database.Connect(raw)
	if err != nil {
		t.Fatal("fixture unavailable")
	}
	schema := "legacy_metadata_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if _, err = admin.Exec("CREATE SCHEMA " + schema); err != nil {
		admin.Close()
		t.Fatal(err)
	}
	t.Cleanup(func() { admin.Exec("DROP SCHEMA " + schema + " CASCADE"); admin.Close() })
	q := u.Query()
	q.Set("search_path", schema)
	u.RawQuery = q.Encode()
	db, err := database.Connect(u.String())
	if err != nil {
		t.Fatal("fixture schema unavailable")
	}
	t.Cleanup(func() { db.Close() })
	if _, err = db.Exec(`CREATE TABLE projects(id uuid PRIMARY KEY)`); err != nil {
		t.Fatal(err)
	}
	p := uuid.New()
	if _, err = db.Exec(`INSERT INTO projects(id)VALUES($1)`, p); err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(dbmigrations.All[0].SQL); err != nil {
		t.Fatal(err)
	}
	return db, p
}

func legacyRuleSnapshot(t *testing.T, db *database.DB) string {
	t.Helper()
	var out string
	// Whole-row JSON includes IDs, actor attribution, revision counters and timestamps.
	err := db.QueryRow(`SELECT jsonb_build_object(
 'heads',(SELECT coalesce(jsonb_agg(to_jsonb(r) ORDER BY project_id,scope_key),'[]'::jsonb) FROM db_rules r),
 'revisions',(SELECT coalesce(jsonb_agg(to_jsonb(r) ORDER BY project_id,scope_key,revision),'[]'::jsonb) FROM db_rule_revisions r),
 'events',(SELECT coalesce(jsonb_agg(to_jsonb(r) ORDER BY id),'[]'::jsonb) FROM db_rule_events r))::text`).Scan(&out)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestPROG13LegacyOrphanMigrationsPreserveLiveAndDraft(t *testing.T) {
	db, p := legacyMetadataPG(t)
	livePath, draftPath := "notes", "users/u1/posts"
	seedRule(t, db, p, &livePath, `{"read":"auth","write":false}`, true)
	seedRule(t, db, p, &draftPath, `{"read":true,"write":true}`, false)
	applyRulesRevisionMigration(t, db)
	rules := NewRulesRepository(db).(TransactionalRulesRepository)
	live, err := rules.GetLive(context.Background(), p, &livePath)
	if err != nil || !live.IsDeployed || live.Rules.Read != "auth" {
		t.Fatal("migration changed legacy live authorization")
	}
	draft, err := rules.GetLive(context.Background(), p, &draftPath)
	if err != nil || draft.IsDeployed || draft.Rules.Read != false {
		t.Fatal("migration activated draft-only orphan")
	}
	var metadata, revisions, events int
	if err = db.QueryRow(`SELECT (SELECT count(*) FROM db_collections),(SELECT count(*) FROM db_rule_revisions),(SELECT count(*) FROM db_rule_events)`).Scan(&metadata, &revisions, &events); err != nil {
		t.Fatal(err)
	}
	if metadata != 0 || revisions != 2 || events != 2 {
		t.Fatal("migration invented collection metadata or lost orphan history")
	}
}

func TestPROG13LegacyMetadataMaterializationPreservesRuleGraph(t *testing.T) {
	db, p := legacyMetadataPG(t)
	path, parent := "users/u1/posts", "users/u1"
	seedRule(t, db, p, &path, `{"read":"auth","write":false}`, true)
	applyRulesRevisionMigration(t, db)
	ctx := context.Background()
	rules := NewRulesRepository(db).(TransactionalRulesRepository)
	// A later permissive draft must remain separate from the older live rule.
	expected := int64(1)
	if err := rules.InProjectTx(ctx, p, func(tx *sql.Tx) error {
		_, e := rules.UpsertTx(ctx, tx, p, &path, model.PublicRuleSet, &expected, "fixture:owner")
		return e
	}); err != nil {
		t.Fatal(err)
	}
	before := legacyRuleSnapshot(t, db)
	repo := NewCollectionRepository(db).(LegacyCollectionRepository)
	var id uuid.UUID
	if err := repo.InProjectTx(ctx, p, func(tx *sql.Tx) error {
		c, e := repo.UpsertTx(ctx, tx, p, path, "posts", &parent)
		if e != nil {
			return e
		}
		id = c.ID
		managed, created, e := repo.(ManagedCollectionRepository).ProvisionTx(ctx, tx, p, path, "posts", &parent, &c.ManagedRevision)
		if e == nil && (created || managed.ID != id || managed.IsManaged) {
			t.Fatal("matching existing metadata was replaced or silently reclassified")
		}
		return e
	}); err != nil {
		t.Fatal(err)
	}
	if legacyRuleSnapshot(t, db) != before {
		t.Fatal("metadata materialization changed rule head/live/history/events")
	}
	live, err := rules.GetLive(ctx, p, &path)
	if err != nil || live.Rules.Read != "auth" {
		t.Fatal("metadata materialization changed live authorization")
	}
	// Repeated canonical upserts preserve the existing identity and rule graph.
	c, err := repo.Upsert(ctx, p, path, "posts", &parent)
	if err != nil || c.ID != id || legacyRuleSnapshot(t, db) != before {
		t.Fatal("repeat materialization changed identity or rules")
	}
	foreign := uuid.New()
	if _, err = db.Exec(`INSERT INTO projects(id)VALUES($1)`, foreign); err != nil {
		t.Fatal(err)
	}
	if _, err = repo.Upsert(ctx, foreign, path, "posts", &parent); err != nil {
		t.Fatal(err)
	}
	if legacyRuleSnapshot(t, db) != before {
		t.Fatal("foreign-project metadata changed orphan rule graph")
	}
	sentinel := errors.New("fixture rollback")
	rolledBack := "rollback_notes"
	err = repo.InProjectTx(ctx, p, func(tx *sql.Tx) error {
		if _, e := repo.UpsertTx(ctx, tx, p, rolledBack, rolledBack, nil); e != nil {
			return e
		}
		return sentinel
	})
	if !errors.Is(err, sentinel) {
		t.Fatal("unexpected rollback result")
	}
	if _, err = repo.Get(ctx, p, rolledBack); !errors.Is(err, dbErrors.ErrCollectionNotFound) {
		t.Fatal("rolled-back metadata survived")
	}
	if legacyRuleSnapshot(t, db) != before {
		t.Fatal("rollback changed retained rule graph")
	}
}

func TestPROG13LegacyMetadataMaterializationRefusesTombstoneAncestor(t *testing.T) {
	db, p := legacyMetadataPG(t)
	path := "root/doc/children"
	seedRule(t, db, p, &path, `{"read":"auth","write":false}`, true)
	applyRulesRevisionMigration(t, db)
	ctx := context.Background()
	repo := NewCollectionRepository(db).(LegacyCollectionRepository)
	root, err := repo.Upsert(ctx, p, "root", "root", nil)
	if err != nil {
		t.Fatal(err)
	}
	if err = repo.InProjectTx(ctx, p, func(tx *sql.Tx) error {
		_, e := repo.(ManagedCollectionRepository).MarkTombstoneTx(ctx, tx, p, "root", root.ManagedRevision, "root")
		return e
	}); err != nil {
		t.Fatal(err)
	}
	before := legacyRuleSnapshot(t, db)
	parent := "root/doc"
	err = repo.InProjectTx(ctx, p, func(tx *sql.Tx) error { _, e := repo.UpsertTx(ctx, tx, p, path, "children", &parent); return e })
	if !errors.Is(err, dbErrors.ErrCollectionNotFound) {
		t.Fatalf("tombstone ancestor was bypassed: %v", err)
	}
	var exists bool
	if err = db.QueryRow(`SELECT EXISTS(SELECT 1 FROM db_collections WHERE project_id=$1 AND path=$2)`, p, path).Scan(&exists); err != nil || exists {
		t.Fatal("refused materialization left metadata")
	}
	if legacyRuleSnapshot(t, db) != before {
		t.Fatal("refused materialization changed rule graph")
	}
}
