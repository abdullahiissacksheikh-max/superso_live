package supervisorproof

import (
	"context"
	"crypto/ed25519"
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/execution"
	"superso.io/core/internal/modules/functions/triggers"
)

func TestDocumentPurposeScopeAndHorizon(t *testing.T) {
	dir := t.TempDir()
	dep := uuid.New()
	pub, priv, _ := ed25519.GenerateKey(nil)
	issuer, err := Open(dir, dep, pub)
	if err != nil {
		t.Fatal(err)
	}
	defer issuer.Close()
	p := &Policy{Proof: issuer, DB: new(sql.DB), Stage: "staging", DocumentEvents: true}
	ctx := context.Background()
	tx := new(sql.Tx)
	sign := func(purpose string, subject, result any) {
		t.Helper()
		binding, err := digest(subject)
		if err != nil {
			t.Fatal(err)
		}
		raw, _ := json.Marshal(result)
		now := time.Now().Unix()
		st := Statement{dep.String(), purpose, binding, "", now, now + 60, raw}
		body, _ := json.Marshal(st)
		b, _ := json.Marshal(Envelope{st, ed25519.Sign(priv, append([]byte(Domain), body...))})
		if err = os.WriteFile(filepath.Join(dir, purpose+"-"+binding+".json"), b, 0600); err != nil {
			t.Fatal(err)
		}
	}
	kind := "database.document.created"
	tr := triggers.Trigger{ID: uuid.New(), ProjectID: uuid.New(), FunctionID: uuid.New(), Environment: "development", Revision: 1, Enabled: true, Type: "event", EventType: &kind}
	resource := uuid.New()
	now := time.Now().UTC()
	event := &triggers.Event{Type: kind, SchemaVersion: 1, EventID: uuid.New(), ResourceID: &resource, OccurredAt: now}
	if p.Check(ctx, tx, tr, nil, event) == nil {
		t.Fatal("unsigned event")
	}
	sign("document-qualify", []any{tr, nil}, true)
	if p.Check(ctx, tx, tr, nil, nil) != nil || p.Check(ctx, tx, tr, nil, event) == nil {
		t.Fatal("enablement scope")
	}
	sign("document-qualify", []any{tr, event}, false)
	if p.Check(ctx, tx, tr, nil, event) == nil {
		t.Fatal("signed refusal")
	}
	sign("document-qualify", []any{tr, event}, true)
	if p.Check(ctx, tx, tr, nil, event) != nil {
		t.Fatal("signed event")
	}
	event.Depth = 1
	sign("document-qualify", []any{tr, event}, true)
	if p.Check(ctx, tx, tr, nil, event) == nil {
		t.Fatal("signed invalid ancestry")
	}
	event.Depth = 0
	sha := strings.Repeat("3", 64)
	h := execution.DocumentProof{Schema: "document.created/1", Environment: tr.Environment, ProjectID: tr.ProjectID, FunctionID: tr.FunctionID, TriggerID: tr.ID, TriggerRevision: 1, EventID: event.EventID, DeliveryID: uuid.New(), ResourceID: resource, ConfigurationID: uuid.New(), DeploymentID: uuid.New(), ExecutionID: uuid.New(), JobID: uuid.New(), ReservationID: uuid.New(), ObjectID: uuid.New(), KeyID: "fixture", InputBytes: 215, PayloadSHA: sha, SnapshotSHA: sha, InputSHA: sha, Binding: sha, MAC: sha, OccurredAt: now, Deadline: now.Add(30 * time.Second)}
	d := execution.DeploymentAuthority{FunctionID: h.FunctionID, DeploymentID: h.DeploymentID, ConfigurationID: h.ConfigurationID, DeadlineAt: h.Deadline}
	m, a := h, d
	m.ExecutionID, m.JobID, m.ReservationID, m.ObjectID = uuid.Nil, uuid.Nil, uuid.Nil, uuid.Nil
	m.Binding, m.MAC = "", ""
	m.Deadline, a.DeadlineAt = time.Time{}, time.Time{}
	projection := []any{m, a}
	sign("document-admit", projection, h.Deadline.Add(-time.Second))
	if p.QualifyDocument(ctx, tx, h, d, false) == nil {
		t.Fatal("insufficient horizon")
	}
	sign("document-admit", projection, h.Deadline)
	if p.QualifyDocument(ctx, tx, h, d, false) != nil || p.QualifyDocument(ctx, tx, h, d, true) == nil {
		t.Fatal("admission is not execution")
	}
	sign("document-execute", []any{h, d}, h.Deadline)
	if p.QualifyDocument(ctx, tx, h, d, true) != nil {
		t.Fatal("execution proof")
	}
	altered := h
	altered.ExecutionID = uuid.New()
	if p.QualifyDocument(ctx, tx, altered, d, true) == nil {
		t.Fatal("foreign execution")
	}
	altered = h
	altered.ResourceID = uuid.New()
	if p.QualifyDocument(ctx, tx, altered, d, false) == nil {
		t.Fatal("foreign resource")
	}
	p.DocumentEvents = false
	if p.Check(ctx, tx, tr, nil, event) == nil || p.QualifyDocument(ctx, tx, h, d, true) == nil {
		t.Fatal("inactive profile")
	}
}
