package managementcore

import (
	"context"
	"database/sql"
	"encoding/json"
	"strconv"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/database"
	"superso.io/core/internal/management"
	"superso.io/core/internal/modules/database/model"
	"superso.io/core/internal/modules/database/service"
)

func indexConfigurationFixture(t *testing.T) (*database.DB, uuid.UUID, *management.Service, management.Actor, *Adapter) {
	t.Helper()
	db, p, owner, _, svcs, a := coreFixture(t)
	prepared, e := NewPreparedAdapter(a)
	if e != nil {
		t.Fatal(e)
	}
	s := management.New(db, prepared, func(context.Context, management.Actor) error { return nil })
	a.Indexes.Service.SetPreparationAuthorizer(s.AuthorizePreparation)
	a.Indexes.Service.SetTTLDeleter(svcs.Document.(service.TransactionalDocumentService).DeleteExpiredTx)
	actor := management.Actor{ProjectID: p, ActorID: owner, GrantID: uuid.New(), ExpiresAt: time.Now().Add(time.Hour), Scopes: []string{"configuration.read", "configuration.plan", "configuration.apply", "operations.read", "collections.read", "collections.write", "rules.read", "rules.write", "rules.deploy", "indexes.read", "indexes.write", "policies.read", "security.read", "resources.delete"}}
	return db, p, s, actor, a
}
func planIndexConfiguration(t *testing.T, s *management.Service, a management.Actor, config configuration) *management.Plan {
	t.Helper()
	snapshot, e := s.Discover(context.Background(), a)
	if e != nil {
		t.Fatal(e)
	}
	raw, e := json.Marshal(config)
	if e != nil {
		t.Fatal(e)
	}
	plan, e := s.Plan(context.Background(), a, management.PlanInput{BaseRevision: snapshot.ProjectRevision, Configuration: raw}, "declarative-index")
	if e != nil {
		t.Fatal(e)
	}
	return plan
}
func applyIndexConfiguration(t *testing.T, s *management.Service, a management.Actor, plan *management.Plan) *management.Operation {
	t.Helper()
	approval, e := s.ConfirmOwner(context.Background(), a.ActorID, a.ProjectID, plan.ID, plan.Digest, plan.BaseRevision, "")
	if e != nil {
		t.Fatal(e)
	}
	op, e := s.Apply(context.Background(), a, plan.ID, approval.ID, uuid.New(), plan.BaseRevision, "")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.RunOnce(context.Background()); e != nil {
		t.Fatal(e)
	}
	got, e := s.GetOperation(context.Background(), a, op.ID)
	if e != nil || got.State != "succeeded" {
		t.Fatalf("apply result %+v %v", got, e)
	}
	return got
}
func allIndexConfiguration(t *testing.T, p uuid.UUID, a *Adapter) configuration {
	t.Helper()
	config := configuration{Schema: "superso.infrastructure/v1", ProjectID: p, BaseURL: a.BaseURL, Collections: []json.RawMessage{json.RawMessage(`{"path":"declarative_items"}`)}}
	for _, spec := range []string{
		`{"name":"by_title","index_type":"single_field","fields":[{"field":"title","type":"string","order":"ASC"}]}`,
		`{"name":"by_title_count","index_type":"composite","fields":[{"field":"title","type":"string","order":"ASC"},{"field":"count","type":"number","order":"DESC"}]}`,
		`{"name":"unique_serial","index_type":"unique","fields":[{"field":"serial","type":"string","order":"ASC"}]}`,
		`{"name":"text_body","index_type":"text","fields":[{"field":"body","type":"string"}]}`,
		`{"name":"expire_after_day","index_type":"ttl","fields":[{"field":"expires","type":"timestamp"}],"expire_after_seconds":86400,"ttl":{"state":"paused","grace_seconds":86400}}`,
	} {
		var v map[string]any
		if e := json.Unmarshal([]byte(spec), &v); e != nil {
			t.Fatal(e)
		}
		v["collection_id"] = "ref:declarative_items"
		raw, _ := json.Marshal(v)
		config.Indexes = append(config.Indexes, raw)
	}
	return config
}
func TestPGDeclarativeIndexesFiveTypesPullNoopAndOmissionSafety(t *testing.T) {
	db, p, s, actor, a := indexConfigurationFixture(t)
	config := allIndexConfiguration(t, p, a)
	plan := planIndexConfiguration(t, s, actor, config)
	if len(plan.Commands) != 6 {
		t.Fatalf("expected collection+five index commands %+v", plan.Commands)
	}
	var n int
	if e := db.QueryRow("SELECT count(*) FROM db_indexes WHERE project_id=$1", p).Scan(&n); e != nil || n != 0 {
		t.Fatalf("planning persisted index %d %v", n, e)
	}
	op := applyIndexConfiguration(t, s, actor, plan)
	if op.ProjectRevision != "1" {
		t.Fatalf("unexpected create revisions %+v", op)
	}
	if e := db.QueryRow("SELECT count(*) FROM db_indexes WHERE project_id=$1 AND state='ready' AND physical_verified", p).Scan(&n); e != nil || n != 5 {
		t.Fatalf("not five actual ready indexes %d %v", n, e)
	}
	snapshot, e := s.Discover(context.Background(), actor)
	if e != nil {
		t.Fatal(e)
	}
	var pulled configuration
	if e = json.Unmarshal(snapshot.Configuration, &pulled); e != nil {
		t.Fatal(e)
	}
	if len(pulled.Indexes) != 5 {
		t.Fatalf("export dropped indexes %+v", pulled.Indexes)
	}
	noop := planIndexConfiguration(t, s, actor, pulled)
	if len(noop.Commands) != 0 {
		t.Fatalf("pull does not converge %+v", noop.Commands)
	}
	config.Indexes = nil
	omitted := planIndexConfiguration(t, s, actor, config)
	if len(omitted.Commands) != 0 {
		t.Fatalf("omission deleted indexes %+v", omitted.Commands)
	}
	// TTL activation is a separate approved mutation, never folded into creation.
	for i, raw := range pulled.Indexes {
		var spec indexDeclaration
		json.Unmarshal(raw, &spec)
		if spec.IndexType == model.IndexTypeTTL {
			spec.TTL.State = "active"
			pulled.Indexes[i], _ = json.Marshal(spec)
		}
	}
	ttlPlan := planIndexConfiguration(t, s, actor, pulled)
	if len(ttlPlan.Commands) != 1 || ttlPlan.Commands[0].Method != "PATCH" {
		t.Fatalf("wrong TTL plan %+v", ttlPlan.Commands)
	}
	applyIndexConfiguration(t, s, actor, ttlPlan)
	snapshot, e = s.Discover(context.Background(), actor)
	if e != nil {
		t.Fatal(e)
	}
	json.Unmarshal(snapshot.Configuration, &pulled)
	if again := planIndexConfiguration(t, s, actor, pulled); len(again.Commands) != 0 {
		t.Fatalf("active TTL export drift %+v", again.Commands)
	}
}
func TestPGDeclarativeIndexDefinitionConflictAndLegacyObservation(t *testing.T) {
	db, p, s, actor, a := indexConfigurationFixture(t)
	config := allIndexConfiguration(t, p, a)
	applyIndexConfiguration(t, s, actor, planIndexConfiguration(t, s, actor, config))
	// Canonical external mutation recording preserves legacy metadata without
	// implicitly converting its dashboard declaration into a physical index.
	if e := idxTx(t, db, func(tx *sql.Tx) error {
		return s.RecordExternalMutationTx(context.Background(), tx, p, actor.ActorID.String(), "fixture.legacy.index", func() error {
			_, e := tx.Exec(`INSERT INTO db_indexes(project_id,collection,name,index_type,fields)VALUES($1,'declarative_items','old_declaration','single_field','[{"field":"legacy","order":"asc"}]')`, p)
			return e
		})
	}); e != nil {
		t.Fatal(e)
	}
	snapshot, e := s.Discover(context.Background(), actor)
	if e != nil {
		t.Fatal(e)
	}
	var pulled configuration
	json.Unmarshal(snapshot.Configuration, &pulled)
	if len(pulled.Indexes) != 5 {
		t.Fatal("legacy declaration promoted during pull")
	}
	var observed struct {
		Indexes []json.RawMessage `json:"indexes"`
	}
	json.Unmarshal(pulled.Observed, &observed)
	if len(observed.Indexes) != 6 {
		t.Fatal("legacy inventory lost")
	}
	if plan := planIndexConfiguration(t, s, actor, pulled); len(plan.Commands) != 0 {
		t.Fatalf("pull promoted old definition %+v", plan.Commands)
	}
	var first indexDeclaration
	json.Unmarshal(config.Indexes[0], &first)
	first.Fields[0].Type = "number"
	config.Indexes[0], _ = json.Marshal(first)
	raw, _ := json.Marshal(config)
	if _, e := s.Plan(context.Background(), actor, management.PlanInput{BaseRevision: snapshot.ProjectRevision, Configuration: raw}, ""); e == nil {
		t.Fatal("definition edit silently replaced existing index")
	} else if f, ok := e.(*management.Fault); !ok || f.Code != "INDEX_DEFINITION_CONFLICT" {
		t.Fatalf("wrong conflict %v", e)
	}
}
func TestPGDeclarativeIndexDeletionCapturesRetirementSnapshot(t *testing.T) {
	db, p, s, actor, a := indexConfigurationFixture(t)
	config := allIndexConfiguration(t, p, a)
	config.Indexes = config.Indexes[:1]
	applyIndexConfiguration(t, s, actor, planIndexConfiguration(t, s, actor, config))
	var id uuid.UUID
	var revision int64
	if e := db.QueryRow("SELECT id,revision FROM db_indexes WHERE project_id=$1", p).Scan(&id, &revision); e != nil {
		t.Fatal(e)
	}
	raw, _ := json.Marshal(map[string]any{"schema": config.Schema, "project_id": p, "base_url": a.BaseURL, "deletions": []any{map[string]any{"resource_type": "index", "id": id, "expected_revision": strconv.FormatInt(revision, 10), "reason": "test cleanup", "confirmation_name": "by_title"}}})
	var deletion configuration
	json.Unmarshal(raw, &deletion)
	op := applyIndexConfiguration(t, s, actor, planIndexConfiguration(t, s, actor, deletion))
	if op.ProjectRevision != "3" {
		t.Fatalf("retirement snapshot not versioned %+v", op)
	}
	var state string
	if e := db.QueryRow("SELECT configuration->'observed'->'indexes'->0->>'state' FROM management_snapshots WHERE project_id=$1 AND revision=2", p).Scan(&state); e != nil || state != "deleting" {
		t.Fatalf("activation snapshot overwritten %s %v", state, e)
	}
	if e := db.QueryRow("SELECT configuration->'observed'->'indexes'->0->>'state' FROM management_snapshots WHERE project_id=$1 AND revision=3", p).Scan(&state); e != nil || state != "deleted" {
		t.Fatalf("retirement snapshot missing %s %v", state, e)
	}
}
