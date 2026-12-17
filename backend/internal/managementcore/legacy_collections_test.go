package managementcore

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/authz"
	"superso.io/core/internal/management"
	dbErrors "superso.io/core/internal/modules/database/errors"
	"superso.io/core/internal/modules/database/model"
	"superso.io/core/internal/modules/database/repository"
	"superso.io/core/internal/modules/database/service"
)

func legacyCollectionRecorder(t *testing.T, coordinator *management.Service) repository.CollectionMutationRecorder {
	return func(ctx context.Context, tx *sql.Tx, p uuid.UUID, apply func() error) error {
		details, ok := authz.MutationDetails(ctx)
		if !ok || details.Action == "" {
			return errors.New("missing explicit collection attribution")
		}
		prefix := "dashboard."
		if details.Actor == "" {
			prefix = "system."
		}
		return coordinator.RecordExternalMutationTx(ctx, tx, p, details.Actor, prefix+details.Action, apply)
	}
}
func TestPGLegacyCollectionMetadataAndDefaultsAreOneRevisionAndAtomic(t *testing.T) {
	db, p, owner, _, svcs, a := coreFixture(t)
	coordinator := management.New(db, a, nil)
	record := legacyCollectionRecorder(t, coordinator)
	legacy := svcs.Collection.(service.LegacyCollectionMutationService)
	legacy.SetMutationRecorder(record)
	ctx := authz.WithMutationDetails(context.Background(), owner.String(), "ignored-client-action", "")
	c, e := svcs.Collection.Create(ctx, p, "legacy", "legacy", nil)
	if e != nil {
		t.Fatal(e)
	}
	if c.IsManaged {
		t.Fatal("legacy creation silently became managed")
	}
	allowed, e := svcs.Rules.Allow(ctx, p, "legacy", "write", "signed-in-user", nil)
	if e != nil || !allowed {
		t.Fatalf("runtime auth-only default changed %v %v", allowed, e)
	}
	var head, audit int
	if e = db.QueryRow(`SELECT revision FROM management_project_heads WHERE project_id=$1`, p).Scan(&head); e != nil || head != 1 {
		t.Fatalf("metadata/default split revision %d %v", head, e)
	}
	if e = db.QueryRow(`SELECT count(*) FROM management_audit WHERE project_id=$1 AND event='dashboard.collections.upsert' AND actor_id=$2`, p, owner).Scan(&audit); e != nil || audit != 1 {
		t.Fatal("missing actor/action", audit, e)
	}
	again, e := svcs.Collection.Create(ctx, p, "legacy", "legacy", nil)
	if e != nil || again.ID != c.ID {
		t.Fatal("identical call changed identity", e)
	}
	if e = svcs.Collection.RefreshCounts(ctx, p, "legacy"); e != nil {
		t.Fatal(e)
	}
	if e = db.QueryRow(`SELECT revision FROM management_project_heads WHERE project_id=$1`, p).Scan(&head); e != nil || head != 1 {
		t.Fatalf("no-op/counts invalidated plan %d %v", head, e)
	}
	sentinel := errors.New("synthetic recorder storage failure")
	legacy.SetMutationRecorder(func(ctx context.Context, tx *sql.Tx, p uuid.UUID, apply func() error) error {
		if e := record(ctx, tx, p, apply); e != nil {
			return e
		}
		return sentinel
	})
	if _, e = svcs.Collection.Create(ctx, p, "rollback", "rollback", nil); !errors.Is(e, sentinel) {
		t.Fatalf("failed recorder accepted %v", e)
	}
	var collections, rules int
	if e = db.QueryRow(`SELECT (SELECT count(*) FROM db_collections WHERE project_id=$1 AND path='rollback'),(SELECT count(*) FROM db_rules WHERE project_id=$1 AND collection='rollback')`, p).Scan(&collections, &rules); e != nil || collections != 0 || rules != 0 {
		t.Fatal("partial metadata/default committed", collections, rules, e)
	}
	legacy.SetMutationRecorder(record)
	if _, e = db.Exec(`UPDATE management_project_heads SET active_operation=$1 WHERE project_id=$2`, uuid.New(), p); e != nil {
		t.Fatal(e)
	}
	if _, e = svcs.Collection.Create(ctx, p, "blocked", "blocked", nil); e == nil {
		t.Fatal("busy create committed")
	}
	if e = svcs.Collection.Delete(ctx, p, "legacy"); e == nil {
		t.Fatal("busy delete committed")
	}
	if e = svcs.Collection.PurgeOwned(ctx, p, owner, "legacy", "legacy"); e == nil {
		t.Fatal("busy purge committed")
	}
	var exists bool
	if e = db.QueryRow(`SELECT EXISTS(SELECT 1 FROM db_collections WHERE project_id=$1 AND path='blocked')`, p).Scan(&exists); e != nil || exists {
		t.Fatal("busy create left metadata", e)
	}
}
func TestPGLegacyCollectionRepositoryDefaultsAndPurgeDependencies(t *testing.T) {
	db, p, owner, _, svcs, a := coreFixture(t)
	ctx := context.Background()
	coordinator := management.New(db, a, nil)
	record := legacyCollectionRecorder(t, coordinator)
	svcs.Collection.(service.LegacyCollectionMutationService).SetMutationRecorder(record)
	// A deployed project default remains authoritative for new legacy collections.
	rules := svcs.Rules.(service.TransactionalRulesService)
	if e := idxTx(t, db, func(tx *sql.Tx) error {
		r, e := rules.SaveDraftTx(ctx, tx, p, nil, model.DefaultRuleSet, nil, owner.String())
		if e != nil {
			return e
		}
		return rules.DeployRevisionTx(ctx, tx, p, nil, &r.HeadRevision, r.Version, owner.String())
	}); e != nil {
		t.Fatal(e)
	}
	if _, e := svcs.Collection.Create(ctx, p, "inherited", "inherited", nil); e != nil {
		t.Fatal(e)
	}
	var n int
	if e := db.QueryRow(`SELECT count(*) FROM db_rules WHERE project_id=$1 AND collection='inherited'`, p).Scan(&n); e != nil || n != 0 {
		t.Fatal("default inheritance overridden", n, e)
	}
	repo := repository.NewCollectionRepository(db).(repository.LegacyCollectionRepository)
	repo.SetMutationRecorder(record)
	if _, e := repo.Upsert(ctx, p, "direct", "direct", nil); e != nil {
		t.Fatal(e)
	}
	var audit int
	if e := db.QueryRow(`SELECT count(*) FROM management_audit WHERE project_id=$1 AND actor_id=$2 AND event='system.collections.upsert'`, p, uuid.Nil).Scan(&audit); e != nil || audit != 2 {
		t.Fatalf("direct/unattributed mutation missing truthful audit %d %v", audit, e)
	}
	if e := repo.Delete(ctx, p, "direct"); e != nil {
		t.Fatal(e)
	}
	if _, e := svcs.Collection.Create(ctx, p, "purge", "purge", nil); e != nil {
		t.Fatal(e)
	}
	if _, e := db.Exec(`INSERT INTO db_documents(project_id,collection,doc_id,path,data)VALUES($1,'purge','retained','purge/retained','{}')`, p); e != nil {
		t.Fatal(e)
	}
	// These direct inserts are fixture setup, recorded through the same snapshot
	// boundary now that index inventory is part of configuration drift detection.
	fixtureIndexSQL := func(query string, args ...any) error {
		return idxTx(t, db, func(tx *sql.Tx) error {
			return coordinator.RecordExternalMutationTx(ctx, tx, p, owner.String(), "fixture.index.setup", func() error {
				_, err := tx.ExecContext(ctx, query, args...)
				return err
			})
		})
	}
	managedID := uuid.New()
	if e := fixtureIndexSQL(`INSERT INTO db_indexes(id,project_id,collection,name,index_type,fields,status,state,implementation_state)VALUES($1,$2,'purge','pending','single_field','[{"field":"n","type":"number","order":"asc"}]','building','queued','managed_pending')`, managedID, p); e != nil {
		t.Fatal(e)
	}
	e := repo.PurgeOwned(ctx, p, owner, "purge", "purge")
	var d *dbErrors.DatabaseError
	if !errors.As(e, &d) || d.Code != "COLLECTION_DEPENDENCY" {
		t.Fatalf("managed dependency not blocked %v", e)
	}
	if e = fixtureIndexSQL(`DELETE FROM db_indexes WHERE id=$1`, managedID); e != nil {
		t.Fatal(e)
	} // fixture cleanup only, no physical artifact exists.
	if e = fixtureIndexSQL(`INSERT INTO db_indexes(project_id,collection,name,index_type,fields)VALUES($1,'purge','legacy','single_field','[{"field":"n","type":"number","order":"asc"}]')`, p); e != nil {
		t.Fatal(e)
	}
	if e = repo.PurgeOwned(ctx, p, uuid.New(), "purge", "purge"); !errors.Is(e, dbErrors.ErrAccessDenied) {
		t.Fatal("foreign owner accepted", e)
	}
	if e = repo.PurgeOwned(ctx, p, owner, "purge", "wrong"); e == nil {
		t.Fatal("bad confirmation accepted")
	}
	if e = repo.PurgeOwned(ctx, p, owner, "purge", "purge"); e != nil {
		t.Fatal("legacy unverified catalog changed purge semantics", e)
	}
	if e = db.QueryRow(`SELECT count(*) FROM db_documents WHERE project_id=$1 AND collection='purge'`, p).Scan(&n); e != nil || n != 0 {
		t.Fatal("owned purge did not remove documents", n, e)
	}
}
func TestPGLegacyPurgeNOWAITBreaksRawInsertGraphTableCycle(t *testing.T) {
	db, p, owner, _, svcs, a := coreFixture(t)
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	coordinator := management.New(db, a, nil)
	record := legacyCollectionRecorder(t, coordinator)
	legacy := svcs.Collection.(service.LegacyCollectionMutationService)
	legacy.SetMutationRecorder(record)
	if _, e := svcs.Collection.Create(ctx, p, "contended", "contended", nil); e != nil {
		t.Fatal(e)
	}
	entered, proceed := make(chan struct{}), make(chan struct{})
	release := sync.OnceFunc(func() { close(proceed) })
	defer release()
	legacy.SetMutationRecorder(func(ctx context.Context, tx *sql.Tx, p uuid.UUID, apply func() error) error {
		close(entered)
		<-proceed
		return record(ctx, tx, p, apply)
	})
	purgeDone := make(chan error, 1)
	go func() { purgeDone <- svcs.Collection.PurgeOwned(ctx, p, owner, "contended", "contended") }()
	select {
	case <-entered:
	case <-ctx.Done():
		t.Fatal("purge did not reach graph fence")
	}
	conn, e := db.Conn(ctx)
	if e != nil {
		t.Fatal(e)
	}
	defer conn.Close()
	var pid int
	if e = conn.QueryRowContext(ctx, `SELECT pg_backend_pid()`).Scan(&pid); e != nil {
		t.Fatal(e)
	}
	insertDone := make(chan error, 1)
	go func() {
		_, e := conn.ExecContext(ctx, `INSERT INTO db_documents(project_id,collection,doc_id,path,data)VALUES($1,'contended','new','contended/new','{}')`, p)
		insertDone <- e
	}()
	ticker := time.NewTicker(time.Millisecond * 5)
	defer ticker.Stop()
	waiting := false
	for !waiting {
		select {
		case <-ticker.C:
			if e = db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM pg_stat_activity WHERE pid=$1 AND wait_event='advisory')`, pid).Scan(&waiting); e != nil {
				t.Fatal(e)
			}
		case <-ctx.Done():
			t.Fatal("raw insert did not reach guarded lock wait")
		}
	}
	release()
	e = <-purgeDone
	var d *dbErrors.DatabaseError
	if !errors.As(e, &d) || d.Code != "COLLECTION_BUSY" || d.StatusCode != 409 {
		t.Fatalf("purge did not fail bounded/contention-safe: %v", e)
	}
	select {
	case e = <-insertDone:
		if e != nil {
			t.Fatal(e)
		}
	case <-ctx.Done():
		t.Fatal("raw insert remained deadlocked")
	}
	var count int
	if e = db.QueryRow(`SELECT count(*) FROM db_documents WHERE project_id=$1 AND collection='contended'`, p).Scan(&count); e != nil || count != 1 {
		t.Fatal("contention caused partial deletion", count, e)
	}
	if _, e = svcs.Collection.Get(ctx, p, "contended"); e != nil {
		t.Fatal("contention purged metadata", e)
	}
	var head int
	if e = db.QueryRow(`SELECT revision FROM management_project_heads WHERE project_id=$1`, p).Scan(&head); e != nil || head != 1 {
		t.Fatal(fmt.Sprint("failed purge advanced history ", head, e))
	}
}

func TestPGLegacyRoleSourceInitializationRemainsProtected(t *testing.T) {
	db, p, _, _, svcs, a := coreFixture(t)
	ctx := context.Background()
	coordinator := management.New(db, a, nil)
	svcs.Collection.(service.LegacyCollectionMutationService).SetMutationRecorder(legacyCollectionRecorder(t, coordinator))
	if _, e := db.Exec(`INSERT INTO project_policies(project_id,name,expression)VALUES($1,'users.read','{"role":{"collection":"members","field":"role","in":["admin"]}}')`, p); e != nil {
		t.Fatal(e)
	}
	if _, e := svcs.Collection.Create(ctx, p, "members", "members", nil); e != nil {
		t.Fatal(e)
	}
	allow, e := svcs.Rules.Allow(ctx, p, "members", "write", "ordinary-user", nil)
	if e != nil || allow {
		t.Fatalf("role source became self-writable: %v %v", allow, e)
	}
	allow, e = svcs.Rules.Allow(ctx, p, "members", "read", "ordinary-user", nil)
	if e != nil || !allow {
		t.Fatalf("auth-only role read changed: %v %v", allow, e)
	}
}
