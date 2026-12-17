package service_test

import (
	"context"
	"database/sql"
	"errors"
	"net/url"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"superso.io/core/internal/authz"
	"superso.io/core/internal/database"
	dbErrors "superso.io/core/internal/modules/database/errors"
	"superso.io/core/internal/modules/database/model"
	"superso.io/core/internal/modules/database/repository"
	"superso.io/core/internal/modules/database/service"
)

func adoptionPG(t *testing.T) (*database.DB, uuid.UUID, *service.DatabaseServices) {
	t.Helper()
	raw := os.Getenv("PROG13_COLLECTIONS_TEST_DSN")
	if raw == "" {
		t.Skip("explicit workspace PROG13_COLLECTIONS_TEST_DSN required")
	}
	u, e := url.Parse(raw)
	if e != nil || u.Scheme != "postgres" || u.Host != "" || u.User != nil || u.Path != "/prog13_collections" || u.Query().Get("host") != "/Users/abdullahi/Desktop/superso_live/.run/p10/socket" || u.Query().Get("port") != "55510" || u.Query().Get("user") != "postgres" {
		t.Fatal("refusing nonfixture collection adoption database")
	}
	for key := range u.Query() {
		if key != "host" && key != "port" && key != "user" && key != "sslmode" {
			t.Fatal("unexpected fixture option")
		}
	}
	return collectionPG(t)
}
func adoptionHead(t *testing.T, db *database.DB, p uuid.UUID, path string) int64 {
	t.Helper()
	var head int64
	if e := db.QueryRow(`SELECT head_revision FROM db_rules WHERE project_id=$1 AND scope_key=$2`, p, path).Scan(&head); e != nil {
		t.Fatal(e)
	}
	return head
}
func adoptionGraph(t *testing.T, db *database.DB) string {
	t.Helper()
	var value string
	e := db.QueryRow(`SELECT jsonb_build_object(
 'heads',(SELECT coalesce(jsonb_agg(to_jsonb(x) ORDER BY project_id,scope_key),'[]'::jsonb) FROM db_rules x),
 'revisions',(SELECT coalesce(jsonb_agg(to_jsonb(x) ORDER BY project_id,scope_key,revision),'[]'::jsonb) FROM db_rule_revisions x),
 'events',(SELECT coalesce(jsonb_agg(to_jsonb(x) ORDER BY id),'[]'::jsonb) FROM db_rule_events x),
 'documents',(SELECT coalesce(jsonb_agg(to_jsonb(x) ORDER BY id),'[]'::jsonb) FROM db_documents x),
 'history',(SELECT coalesce(jsonb_agg(to_jsonb(x) ORDER BY id),'[]'::jsonb) FROM db_document_history x),
 'policies',(SELECT coalesce(jsonb_agg(to_jsonb(x) ORDER BY project_id,name),'[]'::jsonb) FROM project_policies x))::text`).Scan(&value)
	if e != nil {
		t.Fatal(e)
	}
	return value
}
func orphanDraft(t *testing.T, db *database.DB, p uuid.UUID, svcs *service.DatabaseServices, path string, deployed bool) int64 {
	t.Helper()
	rules := svcs.Rules.(service.TransactionalRulesService)
	actor := uuid.NewString()
	if e := collectionTx(t, db, func(tx *sql.Tx) error {
		zero := int64(0)
		draft, e := rules.SaveDraftTx(context.Background(), tx, p, &path, model.AuthRuleSet, &zero, actor)
		if e != nil {
			return e
		}
		if deployed {
			return rules.DeployRevisionTx(context.Background(), tx, p, &path, &draft.HeadRevision, draft.Version, actor)
		}
		return nil
	}); e != nil {
		t.Fatal(e)
	}
	return adoptionHead(t, db, p, path)
}
func TestCollectionAdoptionPreservesLiveDraftDataAndHistory(t *testing.T) {
	db, p, svcs := adoptionPG(t)
	ctx := context.Background()
	path := "users/u1/posts"
	head := orphanDraft(t, db, p, svcs, path, true)
	rules := svcs.Rules.(service.TransactionalRulesService)
	if e := collectionTx(t, db, func(tx *sql.Tx) error {
		_, e := rules.SaveDraftTx(ctx, tx, p, &path, model.PublicRuleSet, &head, uuid.NewString())
		return e
	}); e != nil {
		t.Fatal(e)
	}
	head = adoptionHead(t, db, p, path)
	seedRetainedDocument(t, db, p, path)
	if _, e := db.Exec(`UPDATE db_documents SET created_by='fixture-owner',updated_by='fixture-editor',size_bytes=41 WHERE project_id=$1`, p); e != nil {
		t.Fatal(e)
	}
	if _, e := db.Exec(`INSERT INTO db_documents(project_id,collection,doc_id,path,data,size_bytes,is_deleted)VALUES($1,$2,'deleted_fixture',$3,'{}',99,true)`, p, path, path+"/deleted_fixture"); e != nil {
		t.Fatal(e)
	}
	before := adoptionGraph(t, db)
	zero := int64(0)
	actor := uuid.NewString()
	var collection *model.Collection
	adopter := svcs.Collection.(service.LegacyRuleCollectionAdoptionService)
	if e := collectionTx(t, db, func(tx *sql.Tx) error {
		var e error
		collection, e = adopter.AdoptLegacyRuleCollectionTx(ctx, tx, p, path, "", nil, &zero, head, actor)
		return e
	}); e != nil {
		t.Fatal(e)
	}
	if collection.ID != repository.ManagedCollectionID(p, path) || !collection.IsManaged || collection.Name != "posts" || collection.ParentPath == nil || *collection.ParentPath != "users/u1" || collection.ManagedRevision != 1 {
		t.Fatal("adoption did not create canonical managed metadata")
	}
	if collection.DocumentCount != 1 || collection.SizeBytes != 41 {
		t.Fatal("adoption counters do not reflect retained active documents")
	}
	if adoptionGraph(t, db) != before {
		t.Fatal("adoption rewrote existing authorization/data/history")
	}
	if allow, e := svcs.Rules.Evaluate(ctx, p, path, "read", nil); e != nil || allow {
		t.Fatal("public draft silently became live")
	}
	uid := "fixture-user"
	if allow, e := svcs.Rules.Evaluate(ctx, p, path, "read", &uid); e != nil || !allow {
		t.Fatal("existing authenticated live rule changed")
	}
	var audit bool
	if e := db.QueryRow(`SELECT actor_id=$3 AND actor_type='system' AND metadata->>'action'='adopt_legacy_rule' AND metadata->>'managed'='true' FROM db_audit_logs WHERE project_id=$1 AND collection=$2 AND operation='create'`, p, path, actor).Scan(&audit); e != nil || !audit {
		t.Fatal("missing same-Tx adoption audit")
	}
}
func TestCollectionAdoptionUndeployedRuleRemainsDenyAndRollbackAtomic(t *testing.T) {
	db, p, svcs := adoptionPG(t)
	ctx := context.Background()
	path := "draft_only"
	head := orphanDraft(t, db, p, svcs, path, false)
	before := adoptionGraph(t, db)
	zero := int64(0)
	adopter := svcs.Collection.(service.LegacyRuleCollectionAdoptionService)
	rollback := errors.New("fixture rollback")
	e := collectionTx(t, db, func(tx *sql.Tx) error {
		if _, e := adopter.AdoptLegacyRuleCollectionTx(ctx, tx, p, path, "", nil, &zero, head, uuid.NewString()); e != nil {
			return e
		}
		return rollback
	})
	if !errors.Is(e, rollback) {
		t.Fatal(e)
	}
	var count int
	if e = db.QueryRow(`SELECT (SELECT count(*) FROM db_collections)+(SELECT count(*) FROM db_audit_logs)`).Scan(&count); e != nil || count != 0 || adoptionGraph(t, db) != before {
		t.Fatal("rollback retained metadata/audit or changed existing graph")
	}
	if e = collectionTx(t, db, func(tx *sql.Tx) error {
		_, e := adopter.AdoptLegacyRuleCollectionTx(ctx, tx, p, path, "", nil, &zero, head, uuid.NewString())
		return e
	}); e != nil {
		t.Fatal(e)
	}
	uid := "fixture-user"
	if allow, e := svcs.Rules.Evaluate(ctx, p, path, "read", &uid); e != nil || allow {
		t.Fatal("undeployed legacy row became live")
	}
	if adoptionGraph(t, db) != before {
		t.Fatal("draft-only adoption changed existing graph")
	}
}
func TestCollectionAdoptionRejectsStaleMissingDeletedAndForeignHeads(t *testing.T) {
	db, p, svcs := adoptionPG(t)
	ctx := context.Background()
	path := "notes"
	head := orphanDraft(t, db, p, svcs, path, true)
	zero, one := int64(0), int64(1)
	foreign := uuid.New()
	if _, e := db.Exec(`INSERT INTO projects(id)VALUES($1)`, foreign); e != nil {
		t.Fatal(e)
	}
	adopter := svcs.Collection.(service.LegacyRuleCollectionAdoptionService)
	before := adoptionGraph(t, db)
	for _, tc := range []struct {
		name     string
		p        uuid.UUID
		path     string
		expected *int64
		head     int64
		actor    string
		want     error
	}{
		{"nil_collection_cas", p, path, nil, head, uuid.NewString(), model.ErrCollectionVersionConflict},
		{"nonzero_collection_cas", p, path, &one, head, uuid.NewString(), model.ErrCollectionVersionConflict},
		{"zero_rule_cas", p, path, &zero, 0, uuid.NewString(), model.ErrRuleVersionConflict},
		{"stale_rule_cas", p, path, &zero, head - 1, uuid.NewString(), model.ErrRuleVersionConflict},
		{"foreign_scope", foreign, path, &zero, head, uuid.NewString(), model.ErrRuleVersionConflict},
		{"missing_scope", p, "missing", &zero, head, uuid.NewString(), model.ErrRuleVersionConflict},
		{"invalid_actor", p, path, &zero, head, "body-forged-nonuuid", dbErrors.ErrAccessDenied},
		{"invalid_path", p, "users/{id}/notes", &zero, head, uuid.NewString(), dbErrors.ErrCollectionPathInvalid},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := collectionTx(t, db, func(tx *sql.Tx) error {
				_, e := adopter.AdoptLegacyRuleCollectionTx(ctx, tx, tc.p, tc.path, "", nil, tc.expected, tc.head, tc.actor)
				return e
			})
			if !errors.Is(e, tc.want) {
				t.Fatalf("wrong rejection %v", e)
			}
		})
	}
	if adoptionGraph(t, db) != before {
		t.Fatal("rejected adoption changed graph")
	}
	var exists bool
	if e := db.QueryRow(`SELECT EXISTS(SELECT 1 FROM db_collections)`).Scan(&exists); e != nil || exists {
		t.Fatal("rejected adoption left metadata")
	}
	if _, e := db.Exec(`UPDATE db_rules SET is_deleted=true WHERE project_id=$1 AND collection=$2`, p, path); e != nil {
		t.Fatal(e)
	}
	e := collectionTx(t, db, func(tx *sql.Tx) error {
		_, e := adopter.AdoptLegacyRuleCollectionTx(ctx, tx, p, path, "", nil, &zero, head, uuid.NewString())
		return e
	})
	if !errors.Is(e, model.ErrRuleVersionConflict) {
		t.Fatal("deleted head adopted")
	}
}

func TestCollectionAdoptionRefusesMetadataParentAndTombstoneConflicts(t *testing.T) {
	db, p, svcs := adoptionPG(t)
	ctx := context.Background()
	path := "root/doc/children"
	head := orphanDraft(t, db, p, svcs, path, true)
	zero := int64(0)
	adopter := svcs.Collection.(service.LegacyRuleCollectionAdoptionService)
	badParent := "root" // Canonical parent is the full document path root/doc.
	e := collectionTx(t, db, func(tx *sql.Tx) error {
		_, e := adopter.AdoptLegacyRuleCollectionTx(ctx, tx, p, path, "", &badParent, &zero, head, uuid.NewString())
		return e
	})
	if !errors.Is(e, model.ErrCollectionDependency) {
		t.Fatal("incorrect parent accepted")
	}
	repo := repository.NewCollectionRepository(db)
	if _, e = repo.Upsert(ctx, p, path, "existing-custom-name", nil); e != nil {
		t.Fatal(e)
	}
	before := adoptionGraph(t, db)
	e = collectionTx(t, db, func(tx *sql.Tx) error {
		_, e := adopter.AdoptLegacyRuleCollectionTx(ctx, tx, p, path, "", nil, &zero, head, uuid.NewString())
		return e
	})
	if !errors.Is(e, model.ErrCollectionVersionConflict) {
		t.Fatal("existing metadata silently adopted/replaced")
	}
	existing, e := repo.Get(ctx, p, path)
	if e != nil || existing.Name != "existing-custom-name" || existing.IsManaged {
		t.Fatal("metadata conflict changed existing identity")
	}
	if adoptionGraph(t, db) != before {
		t.Fatal("metadata conflict changed rules/data")
	}
	tombstonePath := "root/doc/other"
	orphanHead := orphanDraft(t, db, p, svcs, tombstonePath, true)
	root, e := repo.Upsert(ctx, p, "root", "root", nil)
	if e != nil {
		t.Fatal(e)
	}
	if e = collectionTx(t, db, func(tx *sql.Tx) error {
		_, e := repo.(repository.ManagedCollectionRepository).MarkTombstoneTx(ctx, tx, p, "root", root.ManagedRevision, "root")
		return e
	}); e != nil {
		t.Fatal(e)
	}
	before = adoptionGraph(t, db)
	e = collectionTx(t, db, func(tx *sql.Tx) error {
		_, e := adopter.AdoptLegacyRuleCollectionTx(ctx, tx, p, tombstonePath, "", nil, &zero, orphanHead, uuid.NewString())
		return e
	})
	if !errors.Is(e, dbErrors.ErrCollectionNotFound) {
		t.Fatal("tombstone ancestor bypassed")
	}
	if adoptionGraph(t, db) != before {
		t.Fatal("tombstone refusal changed rules/data")
	}
}
func TestCollectionAdoptionAuditFailureRollsBackAndMalformedRuleFailsClosed(t *testing.T) {
	db, p, svcs := adoptionPG(t)
	ctx := context.Background()
	path := "notes"
	head := orphanDraft(t, db, p, svcs, path, true)
	zero := int64(0)
	adopter := svcs.Collection.(service.LegacyRuleCollectionAdoptionService)
	before := adoptionGraph(t, db)
	var fence int64
	if e := db.QueryRow(`SELECT version FROM db_collection_project_fences WHERE project_id=$1`, p).Scan(&fence); e != nil {
		t.Fatal(e)
	}
	if _, e := db.Exec(`CREATE FUNCTION reject_adoption_audit() RETURNS TRIGGER LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'synthetic_audit_failure'; END $$;CREATE TRIGGER reject_adoption_audit BEFORE INSERT ON db_audit_logs FOR EACH ROW EXECUTE FUNCTION reject_adoption_audit()`); e != nil {
		t.Fatal(e)
	}
	e := collectionTx(t, db, func(tx *sql.Tx) error {
		_, e := adopter.AdoptLegacyRuleCollectionTx(ctx, tx, p, path, "", nil, &zero, head, uuid.NewString())
		return e
	})
	if e == nil {
		t.Fatal("audit failure committed adoption")
	}
	var residue bool
	var afterFence int64
	if e = db.QueryRow(`SELECT EXISTS(SELECT 1 FROM db_collections) OR EXISTS(SELECT 1 FROM db_audit_logs)`).Scan(&residue); e != nil || residue {
		t.Fatal("failed audit left metadata/audit")
	}
	if e = db.QueryRow(`SELECT version FROM db_collection_project_fences WHERE project_id=$1`, p).Scan(&afterFence); e != nil || afterFence != fence || adoptionGraph(t, db) != before {
		t.Fatal("failed audit advanced fence or changed preserved graph")
	}
	if _, e = db.Exec(`DROP TRIGGER reject_adoption_audit ON db_audit_logs;UPDATE db_rules SET rules='{"read":"unsupported_expression_fixture","write":false}'`); e != nil {
		t.Fatal(e)
	}
	before = adoptionGraph(t, db)
	e = collectionTx(t, db, func(tx *sql.Tx) error {
		_, e := adopter.AdoptLegacyRuleCollectionTx(ctx, tx, p, path, "", nil, &zero, head, uuid.NewString())
		return e
	})
	if e == nil || adoptionGraph(t, db) != before {
		t.Fatal("malformed legacy expression was repaired or adopted")
	}
}

func TestCollectionAdoptionPreservesSupportedOwnerFieldExpression(t *testing.T) {
	db, p, svcs := adoptionPG(t)
	ctx := context.Background()
	path := "owned_notes"
	actor := uuid.NewString()
	zero := int64(0)
	rules := svcs.Rules.(service.TransactionalRulesService)
	preserved := model.RuleSet{Read: map[string]interface{}{"owner_field": "owner_id"}, Write: false, List: false}
	if e := collectionTx(t, db, func(tx *sql.Tx) error {
		draft, e := rules.SaveDraftTx(ctx, tx, p, &path, preserved, &zero, actor)
		if e != nil {
			return e
		}
		return rules.DeployRevisionTx(ctx, tx, p, &path, &draft.HeadRevision, draft.Version, actor)
	}); e != nil {
		t.Fatal(e)
	}
	head := adoptionHead(t, db, p, path)
	before := adoptionGraph(t, db)
	resource := &authz.Resource{CreatedBy: "original-creator", Data: map[string]interface{}{"owner_id": "actual-owner"}}
	for _, uid := range []string{"actual-owner", "other-user"} {
		allowed, e := svcs.Rules.Allow(ctx, p, path, "read", uid, resource)
		if e != nil || allowed != (uid == "actual-owner") {
			t.Fatal("invalid ownership precondition")
		}
	}
	if e := collectionTx(t, db, func(tx *sql.Tx) error {
		_, e := svcs.Collection.(service.LegacyRuleCollectionAdoptionService).AdoptLegacyRuleCollectionTx(ctx, tx, p, path, "", nil, &zero, head, actor)
		return e
	}); e != nil {
		t.Fatal(e)
	}
	for _, uid := range []string{"actual-owner", "other-user"} {
		allowed, e := svcs.Rules.Allow(ctx, p, path, "read", uid, resource)
		if e != nil || allowed != (uid == "actual-owner") {
			t.Fatal("adoption changed ownership decision")
		}
	}
	if adoptionGraph(t, db) != before {
		t.Fatal("adoption changed stored ownership expressions")
	}
}

func TestCollectionAdoptionRejectsStalePinnedRuleHeadSnapshot(t *testing.T) {
	db, p, svcs := adoptionPG(t)
	ctx := context.Background()
	path := "notes"
	head := orphanDraft(t, db, p, svcs, path, true)
	zero := int64(0)
	old, e := db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead})
	if e != nil {
		t.Fatal(e)
	}
	defer old.Rollback()
	var pinned int64
	if e = old.QueryRow(`SELECT head_revision FROM db_rules WHERE project_id=$1 AND scope_key=$2`, p, path).Scan(&pinned); e != nil || pinned != head {
		t.Fatal("failed to pin resource head")
	}
	// Sequential fixture update, not an auth/session/preflight timing scenario.
	if e = collectionTx(t, db, func(tx *sql.Tx) error {
		_, e := svcs.Rules.(service.TransactionalRulesService).SaveDraftTx(ctx, tx, p, &path, model.PublicRuleSet, &head, uuid.NewString())
		return e
	}); e != nil {
		t.Fatal(e)
	}
	before := adoptionGraph(t, db)
	_, e = svcs.Collection.(service.LegacyRuleCollectionAdoptionService).AdoptLegacyRuleCollectionTx(ctx, old, p, path, "", nil, &zero, pinned, uuid.NewString())
	var serialization *pgconn.PgError
	if !errors.As(e, &serialization) || serialization.Code != "40001" {
		t.Fatalf("stale pinned head accepted: %v", e)
	}
	old.Rollback()
	var residue bool
	if e = db.QueryRow(`SELECT EXISTS(SELECT 1 FROM db_collections) OR EXISTS(SELECT 1 FROM db_audit_logs)`).Scan(&residue); e != nil || residue || adoptionGraph(t, db) != before {
		t.Fatal("stale adoption left effects")
	}
}
