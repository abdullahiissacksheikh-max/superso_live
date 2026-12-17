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
	dbmigrations "superso.io/core/internal/modules/database/migrations"
	"superso.io/core/internal/modules/database/model"
)

func rulesPG(t *testing.T) (*database.DB, uuid.UUID) {
	t.Helper()
	raw := os.Getenv("PROG13_RULES_TEST_DSN")
	if raw == "" {
		t.Skip("explicit workspace PostgreSQL PROG13_RULES_TEST_DSN required")
	}
	u, e := url.Parse(raw)
	if e != nil || u.Host != "" || u.Path != "/prog13_rules" || u.Query().Get("user") != "postgres" || !filepath.IsAbs(u.Query().Get("host")) || !strings.Contains(u.Query().Get("host"), "/superso_live/.run/") {
		t.Fatal("refusing nonfixture rules database")
	}
	admin, e := database.Connect(raw)
	if e != nil {
		t.Fatal("fixture unavailable")
	}
	schema := "rules_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if _, e = admin.Exec("CREATE SCHEMA " + schema); e != nil {
		t.Fatal(e)
	}
	q := u.Query()
	q.Set("search_path", schema)
	u.RawQuery = q.Encode()
	db, e := database.Connect(u.String())
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { db.Close(); admin.Exec("DROP SCHEMA " + schema + " CASCADE"); admin.Close() })
	if _, e = db.Exec("CREATE TABLE projects(id UUID PRIMARY KEY)"); e != nil {
		t.Fatal(e)
	}
	project := uuid.New()
	if _, e = db.Exec("INSERT INTO projects(id)VALUES($1)", project); e != nil {
		t.Fatal(e)
	}
	if _, e = db.Exec(dbmigrations.All[0].SQL); e != nil {
		t.Fatal(e)
	}
	return db, project
}
func rulesRevisionSQL(t *testing.T) string {
	t.Helper()
	for _, m := range dbmigrations.All {
		if m.Name == "database_005_rule_revisions" {
			return m.SQL
		}
	}
	t.Fatal("rule revision migration missing")
	return ""
}
func applyRulesRevisionMigration(t *testing.T, db *database.DB) {
	t.Helper()
	tx, e := db.Begin()
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback()
	if _, e = tx.Exec(rulesRevisionSQL(t)); e != nil {
		t.Fatal(e)
	}
	if e = tx.Commit(); e != nil {
		t.Fatal(e)
	}
	// Current repository deployment also invalidates the shared state generation.
	// Preserve the isolated 005 migration assertions, then qualify its 006 port.
	for _, m := range dbmigrations.All {
		if m.Name == "database_006_managed_collections" {
			if _, e = db.Exec(m.SQL); e != nil {
				t.Fatal(e)
			}
		}
	}
}
func seedRule(t *testing.T, db *database.DB, p uuid.UUID, c *string, raw string, deployed bool) {
	t.Helper()
	if _, e := db.Exec("INSERT INTO db_rules(id,project_id,collection,rules,version,is_deployed)VALUES($1,$2,$3,$4,1,$5)", uuid.New(), p, c, raw, deployed); e != nil {
		t.Fatal(e)
	}
}
func TestProg13DraftContinuityCASHistoryAndRollback(t *testing.T) {
	db, p := rulesPG(t)
	c := "notes"
	seedRule(t, db, p, &c, `{"read":"auth","write":"auth"}`, true)
	draft := "draft_only"
	seedRule(t, db, p, &draft, `{"read":true,"write":true}`, false)
	applyRulesRevisionMigration(t, db)
	r := NewRulesRepository(db).(TransactionalRulesRepository)
	ctx := context.Background()
	live, e := r.GetLive(ctx, p, &c)
	if e != nil || !live.IsDeployed || live.Rules.Read != "auth" {
		t.Fatal("deployed migration changed live")
	}
	undeployed, e := r.GetLive(ctx, p, &draft)
	if e != nil || undeployed.IsDeployed || undeployed.Rules.Read != false {
		t.Fatal("undeployed history silently activated")
	}
	expected := int64(1)
	var saved *model.Rules
	e = r.InProjectTx(ctx, p, func(tx *sql.Tx) error {
		var e error
		saved, e = r.UpsertTx(ctx, tx, p, &c, model.PublicRuleSet, &expected, "owner-fixture")
		return e
	})
	if e != nil {
		t.Fatal(e)
	}
	live, e = r.GetLive(ctx, p, &c)
	if e != nil || !live.IsDeployed || live.Rules.Read != "auth" || saved.Version != 2 || saved.HeadRevision != 2 {
		t.Fatal("saving draft changed live")
	}
	e = r.InProjectTx(ctx, p, func(tx *sql.Tx) error {
		_, e := r.UpsertTx(ctx, tx, p, &c, model.DefaultRuleSet, &expected, "owner-fixture")
		return e
	})
	if !errors.Is(e, model.ErrRuleVersionConflict) {
		t.Fatal("stale head accepted")
	}
	expected = 2
	e = r.InProjectTx(ctx, p, func(tx *sql.Tx) error { return r.DeployTx(ctx, tx, p, &c, &expected, 2, "owner-fixture") })
	if e != nil {
		t.Fatal(e)
	}
	live, e = r.GetLive(ctx, p, &c)
	if e != nil || live.Rules.Read != true {
		t.Fatal("deploy failed")
	}
	expected = 3
	e = r.InProjectTx(ctx, p, func(tx *sql.Tx) error {
		v, e := r.RollbackTx(ctx, tx, p, &c, 1, &expected, "owner-fixture")
		if e == nil && (v.Version != 3 || v.HeadRevision != 4) {
			t.Fatal("rollback did not append revision")
		}
		return e
	})
	if e != nil {
		t.Fatal(e)
	}
	live, e = r.GetLive(ctx, p, &c)
	if e != nil || live.Rules.Read != true {
		t.Fatal("rollback draft changed live without deploy")
	}
	var history []model.RuleRevision
	e = r.InProjectTx(ctx, p, func(tx *sql.Tx) error { var e error; history, e = r.HistoryTx(ctx, tx, p, &c, 0, 100); return e })
	if e != nil || len(history) != 3 || history[0].Source != "rollback" {
		t.Fatal("history missing or rewritten")
	}
	foreign, e := r.GetLive(ctx, uuid.New(), &c)
	if e != nil || foreign.Version != 0 || foreign.Rules.Read != false {
		t.Fatal("cross-project rules disclosed")
	}
	if _, e = db.Exec("UPDATE db_rule_revisions SET actor_id='tampered'"); e == nil {
		t.Fatal("immutable history changed")
	}
	if e = r.InProjectTx(ctx, p, func(tx *sql.Tx) error { return r.DeleteTx(ctx, tx, p, "", nil, "owner-fixture") }); !errors.Is(e, model.ErrDefaultRuleRequired) {
		t.Fatal("default deletion accepted")
	}
}
func TestProg13AmbiguousDefaultMigrationRollsBackWithoutDataLoss(t *testing.T) {
	db, p := rulesPG(t)
	seedRule(t, db, p, nil, `{"read":false,"write":false}`, true)
	seedRule(t, db, p, nil, `{"read":true,"write":true}`, true)
	tx, e := db.Begin()
	if e != nil {
		t.Fatal(e)
	}
	_, e = tx.Exec(rulesRevisionSQL(t))
	if e == nil {
		tx.Rollback()
		t.Fatal("ambiguous default silently selected")
	}
	if !strings.Contains(e.Error(), "DATABASE_RULE_SCOPE_AMBIGUOUS") {
		t.Fatalf("unexpected migration failure %v", e)
	}
	tx.Rollback()
	var count int
	if e = db.QueryRow("SELECT count(*)FROM db_rules WHERE project_id=$1", p).Scan(&count); e != nil || count != 2 {
		t.Fatal("historical default data changed")
	}
	var exists bool
	if e = db.QueryRow("SELECT EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema=current_schema() AND table_name='db_rules' AND column_name='scope_key')").Scan(&exists); e != nil || exists {
		t.Fatal("failed migration partially committed")
	}
}
