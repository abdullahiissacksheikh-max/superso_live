package managementcore

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"superso.io/core/internal/database"
	"superso.io/core/internal/management"
	dbErrors "superso.io/core/internal/modules/database/errors"
	"superso.io/core/internal/modules/database/model"
	"superso.io/core/internal/modules/database/service"
)

type nativeCreateEvent struct {
	Owner, Collection, DocID string
	Data                     map[string]interface{}
}
type nativeCreateNotifier struct{ events chan nativeCreateEvent }

func (n *nativeCreateNotifier) PublishDatabaseEvent(uuid.UUID, string, string, string, interface{}) {}
func (n *nativeCreateNotifier) PublishDatabaseDocEvent(_ uuid.UUID, _ string, col, doc string, _ interface{}, owner string, data map[string]interface{}) {
	n.events <- nativeCreateEvent{owner, col, doc, data}
}
func waitNativeCreateEffects(t *testing.T, db *database.DB, p uuid.UUID, expected int) {
	t.Helper()
	deadline := time.NewTimer(2 * time.Second)
	defer deadline.Stop()
	tick := time.NewTicker(5 * time.Millisecond)
	defer tick.Stop()
	for {
		var audit, history, writes int
		e := db.QueryRow(`SELECT (SELECT count(*) FROM db_audit_logs WHERE project_id=$1 AND operation='create' AND document_id IS NOT NULL),(SELECT count(*) FROM db_document_history WHERE project_id=$1 AND operation='create'),COALESCE((SELECT sum(writes) FROM db_usage_daily WHERE project_id=$1),0)`, p).Scan(&audit, &history, &writes)
		if e != nil {
			t.Fatal(e)
		}
		if audit == expected && history == expected && writes == expected {
			return
		}
		select {
		case <-tick.C:
		case <-deadline.C:
			t.Fatalf("native postcommit effects missing audit/history/writes %d/%d/%d expected%d", audit, history, writes, expected)
		}
	}
}
func TestPGImplicitDocumentAndMetadataFailureRollBackTogether(t *testing.T) {
	db, p, _, _, svcs, a := coreFixture(t)
	ctx := context.Background()
	record := legacyCollectionRecorder(t, management.New(db, a, nil))
	legacy := svcs.Collection.(service.LegacyCollectionMutationService)
	failure := errors.New("synthetic metadata persistence failure")
	legacy.SetMutationRecorder(func(ctx context.Context, tx *sql.Tx, p uuid.UUID, apply func() error) error {
		if e := record(ctx, tx, p, apply); e != nil {
			return e
		}
		return failure
	})
	events := &nativeCreateNotifier{make(chan nativeCreateEvent, 2)}
	svcs.Document.SetRealtimeNotifier(events)
	user := "fixture-user"
	doc, e := svcs.Document.Create(ctx, p, "atomic_first", "doc", map[string]interface{}{"value": 1}, &user)
	if !errors.Is(e, failure) || doc != nil {
		t.Fatalf("failed transaction returned document %+v %v", doc, e)
	}
	var documents, metadata, rules, audits int
	if e = db.QueryRow(`SELECT (SELECT count(*) FROM db_documents WHERE project_id=$1),(SELECT count(*) FROM db_collections WHERE project_id=$1 AND path='atomic_first'),(SELECT count(*) FROM db_rules WHERE project_id=$1 AND collection='atomic_first'),(SELECT count(*) FROM management_audit WHERE project_id=$1)`, p).Scan(&documents, &metadata, &rules, &audits); e != nil || documents != 0 || metadata != 0 || rules != 0 || audits != 0 {
		t.Fatalf("partial implicit commit %d/%d/%d/%d %v", documents, metadata, rules, audits, e)
	}
	select {
	case <-events.events:
		t.Fatal("rolled-back create published event")
	default:
	}
	legacy.SetMutationRecorder(record)
	created, e := svcs.Document.Create(ctx, p, "atomic_first", "doc", map[string]interface{}{"value": 1}, &user)
	if e != nil || created == nil {
		t.Fatal("atomic native creation failed", e)
	}
	var revision int
	if e = db.QueryRow(`SELECT revision FROM management_project_heads WHERE project_id=$1`, p).Scan(&revision); e != nil || revision != 1 {
		t.Fatalf("implicit metadata/default split revision %d %v", revision, e)
	}
	select {
	case event := <-events.events:
		if event.Owner != user || event.Collection != "atomic_first" || event.DocID != "doc" {
			t.Fatalf("ownership event changed %+v", event)
		}
	case <-time.After(time.Second):
		t.Fatal("committed create event missing")
	}
	waitNativeCreateEffects(t, db, p, 1)
	allowed, e := svcs.Rules.Allow(ctx, p, "atomic_first", "write", user, nil)
	if e != nil || !allowed {
		t.Fatal("runtime auth-only initializer changed", e)
	}
}
func TestPGImplicitNewResourceBusyDeniedAndExistingMetadataWriteAllowed(t *testing.T) {
	db, p, owner, _, svcs, a := coreFixture(t)
	ctx := context.Background()
	rules := svcs.Rules.(service.TransactionalRulesService)
	if e := idxTx(t, db, func(tx *sql.Tx) error {
		r, e := rules.SaveDraftTx(ctx, tx, p, nil, model.AuthRuleSet, nil, owner.String())
		if e != nil {
			return e
		}
		return rules.DeployRevisionTx(ctx, tx, p, nil, &r.HeadRevision, r.Version, owner.String())
	}); e != nil {
		t.Fatal(e)
	}
	if _, e := db.Exec(`INSERT INTO db_collections(project_id,path,name,parent_path)VALUES($1,'root/doc/posts','Keep display label','root/doc')`, p); e != nil {
		t.Fatal(e)
	}
	if _, e := db.Exec(`INSERT INTO management_project_heads(project_id,active_operation)VALUES($1,$2)`, p, uuid.New()); e != nil {
		t.Fatal(e)
	}
	svcs.Collection.(service.LegacyCollectionMutationService).SetMutationRecorder(legacyCollectionRecorder(t, management.New(db, a, nil)))
	user := "fixture-user"
	if doc, e := svcs.Document.Create(ctx, p, "busy_first", "doc", map[string]interface{}{}, &user); e == nil || doc != nil {
		t.Fatalf("busy implicit resource accepted %+v %v", doc, e)
	}
	var documents, metadata int
	if e := db.QueryRow(`SELECT (SELECT count(*) FROM db_documents WHERE project_id=$1 AND collection='busy_first'),(SELECT count(*) FROM db_collections WHERE project_id=$1 AND path='busy_first')`, p).Scan(&documents, &metadata); e != nil || documents != 0 || metadata != 0 {
		t.Fatal("busy left partial resource", documents, metadata, e)
	}
	if doc, e := svcs.Document.Create(ctx, p, "root/doc/posts", "allowed", map[string]interface{}{"value": 1}, &user); e != nil || doc == nil {
		t.Fatalf("ordinary existing collection write blocked by infrastructure operation %+v %v", doc, e)
	}
	c, e := svcs.Collection.Get(ctx, p, "root/doc/posts")
	if e != nil || c.Name != "Keep display label" || c.ParentPath == nil || *c.ParentPath != "root/doc" {
		t.Fatalf("document write mutated metadata %+v %v", c, e)
	}
	var revision int
	waitNativeCreateEffects(t, db, p, 1)
	if e = db.QueryRow(`SELECT revision FROM management_project_heads WHERE project_id=$1`, p).Scan(&revision); e != nil || revision != 0 {
		t.Fatal("ordinary data write invalidated plan", revision, e)
	}
}
func TestPGImplicitDefaultInitializationOnlyHitsBusyWhenItWrites(t *testing.T) {
	db, p, _, _, svcs, a := coreFixture(t)
	ctx := context.Background()
	svcs.Collection.(service.LegacyCollectionMutationService).SetMutationRecorder(legacyCollectionRecorder(t, management.New(db, a, nil)))
	if _, e := db.Exec(`INSERT INTO management_project_heads(project_id,active_operation)VALUES($1,$2)`, p, uuid.New()); e != nil {
		t.Fatal(e)
	}
	// Existing metadata without any governing live/default rule genuinely needs
	// initialization, so it must not change infrastructure while an op is active.
	if doc, e := svcs.Document.Create(ctx, p, "notes", "blocked", map[string]interface{}{}, nil); e == nil || doc != nil {
		t.Fatal("genuine default mutation bypassed busy gate", e)
	}
	if _, e := db.Exec(`UPDATE management_project_heads SET active_operation=NULL WHERE project_id=$1`, p); e != nil {
		t.Fatal(e)
	}
	if doc, e := svcs.Document.Create(ctx, p, "notes", "created", map[string]interface{}{}, nil); e != nil || doc == nil {
		t.Fatal("authoritative initialization failed", e)
	}
	// Now the exact same initializer is a no-op and must permit data-plane writes.
	if _, e := db.Exec(`UPDATE management_project_heads SET active_operation=$2 WHERE project_id=$1`, p, uuid.New()); e != nil {
		t.Fatal(e)
	}
	if doc, e := svcs.Document.Create(ctx, p, "notes", "after", map[string]interface{}{}, nil); e != nil || doc == nil {
		t.Fatal("no-op initializer blocked existing data", e)
	}
	waitNativeCreateEffects(t, db, p, 2)
}
func TestPGImplicitDuplicateDocumentRollsBackMetadataAndRules(t *testing.T) {
	db, p, _, _, svcs, a := coreFixture(t)
	ctx := context.Background()
	if _, e := db.Exec(`INSERT INTO db_documents(project_id,collection,doc_id,path,data)VALUES($1,'orphan','duplicate','orphan/duplicate','{"unchanged":true}')`, p); e != nil {
		t.Fatal(e)
	}
	svcs.Collection.(service.LegacyCollectionMutationService).SetMutationRecorder(legacyCollectionRecorder(t, management.New(db, a, nil)))
	if doc, e := svcs.Document.Create(ctx, p, "orphan", "duplicate", map[string]interface{}{"different": true}, nil); !errors.Is(e, dbErrors.ErrDocumentExists) || doc != nil {
		t.Fatalf("duplicate behavior changed %+v %v", doc, e)
	}
	var metadata, rules, documents int
	if e := db.QueryRow(`SELECT (SELECT count(*) FROM db_collections WHERE project_id=$1 AND path='orphan'),(SELECT count(*) FROM db_rules WHERE project_id=$1 AND collection='orphan'),(SELECT count(*) FROM db_documents WHERE project_id=$1 AND collection='orphan' AND data->>'unchanged'='true')`, p).Scan(&metadata, &rules, &documents); e != nil || metadata != 0 || rules != 0 || documents != 1 {
		t.Fatalf("duplicate failure mutated resource %d/%d/%d %v", metadata, rules, documents, e)
	}
}

func TestPGImplicitMetadataChangeInvalidatesEarlierInfrastructurePlan(t *testing.T) {
	db, p, owner, _, svcs, a := coreFixture(t)
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	coordinator := management.New(db, a, func(context.Context, management.Actor) error { return nil })
	svcs.Collection.(service.LegacyCollectionMutationService).SetMutationRecorder(legacyCollectionRecorder(t, coordinator))
	actor := management.Actor{ProjectID: p, ActorID: owner, GrantID: uuid.New(), Scopes: []string{"configuration.plan", "configuration.apply", "collections.write"}, ExpiresAt: time.Now().Add(time.Hour)}
	plan, e := coordinator.Plan(ctx, actor, management.PlanInput{BaseRevision: "0", Commands: []management.Command{{Method: "POST", Route: "/database/collections", Spec: []byte(`{"path":"planned"}`)}}}, "before-implicit-write")
	if e != nil {
		t.Fatal(e)
	}
	approval, e := coordinator.ConfirmOwner(ctx, owner, p, plan.ID, plan.Digest, "0", "owner")
	if e != nil {
		t.Fatal(e)
	}
	entered, release := make(chan struct{}), make(chan struct{})
	defer func() {
		select {
		case <-release:
		default:
			close(release)
		}
	}()
	rules := svcs.Rules.(service.TransactionalRulesService)
	svcs.Document.(service.TransactionalDocumentService).SetCollectionInitializer(func(ctx context.Context, tx *sql.Tx, p uuid.UUID, path string, around func(func() error) error) error {
		return rules.EnsureDefaultAroundTx(ctx, tx, p, path, "system:write-init", func(apply func() error) error {
			close(entered)
			select {
			case <-release:
				return around(apply)
			case <-ctx.Done():
				return ctx.Err()
			}
		})
	})
	documentDone := make(chan error, 1)
	go func() {
		_, e := svcs.Document.Create(ctx, p, "implicit_concurrent", "doc", map[string]interface{}{}, nil)
		documentDone <- e
	}()
	select {
	case <-entered:
	case <-ctx.Done():
		t.Fatal("implicit transaction did not enter")
	}
	applied := make(chan error, 1)
	go func() {
		_, e := coordinator.Apply(ctx, actor, plan.ID, approval.ID, uuid.New(), "0", "stale-apply")
		applied <- e
	}()
	close(release)
	if e = <-documentDone; e != nil {
		t.Fatal(e)
	}
	e = <-applied
	var f *management.Fault
	var pg *pgconn.PgError
	if !(errors.As(e, &f) && f.Code == "VERSION_CONFLICT") && !(errors.As(e, &pg) && pg.Code == "40001") {
		t.Fatalf("stale infrastructure claim did not abort %v", e)
	}
	if pg != nil {
		t.Log("raw serialization failure is safe rollback; coordinator typed API mapping remains a separate gate")
	}
	waitNativeCreateEffects(t, db, p, 1)
	var revision int
	var active uuid.NullUUID
	if e = db.QueryRow(`SELECT revision,active_operation FROM management_project_heads WHERE project_id=$1`, p).Scan(&revision, &active); e != nil || revision != 1 || active.Valid {
		t.Fatal(fmt.Sprintf("stale claim changed head %d %v %v", revision, active, e))
	}
}
