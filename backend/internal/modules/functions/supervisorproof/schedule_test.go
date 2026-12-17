package supervisorproof

import (
	"context"
	"crypto/ed25519"
	"database/sql"
	"encoding/json"
	"github.com/google/uuid"
	"os"
	"path/filepath"
	"superso.io/core/internal/modules/functions/custody"
	"superso.io/core/internal/modules/functions/execution"
	"superso.io/core/internal/modules/functions/triggerauthority"
	"superso.io/core/internal/modules/functions/triggers"
	"testing"
	"time"
)

var _ triggerauthority.CurrentProducer = (*Policy)(nil)
var _ custody.HTTPAuthKeys = (*Policy)(nil)
var _ custody.HTTPAuthPolicy = (*Policy)(nil)

func TestScheduleIndependentScopeAndDeadline(t *testing.T) {
	dir := t.TempDir()
	pub, priv, _ := ed25519.GenerateKey(nil)
	dep := uuid.New()
	a, err := Open(dir, dep, pub)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	p := &Policy{Proof: a}
	ctx := context.Background()
	tx := new(sql.Tx)
	sign := func(purpose string, subject, result any) {
		binding, err := digest(subject)
		if err != nil {
			t.Fatal(err)
		}
		raw, _ := json.Marshal(result)
		now := time.Now().Unix()
		st := Statement{dep.String(), purpose, binding, "", now, now + 60, raw}
		body, _ := json.Marshal(st)
		b, _ := json.Marshal(Envelope{st, ed25519.Sign(priv, append([]byte(Domain), body...))})
		if err := os.WriteFile(filepath.Join(dir, purpose+"-"+binding+".json"), b, 0600); err != nil {
			t.Fatal(err)
		}
	}
	tr := triggers.Trigger{ID: uuid.New(), ProjectID: uuid.New(), Environment: "development", Enabled: true, Type: "schedule"}
	s := &triggers.Schedule{TriggerID: tr.ID, ProjectID: tr.ProjectID, Environment: tr.Environment}
	sign("schedule-qualify", []any{tr, s, nil}, true)
	if p.Check(ctx, tx, tr, s, nil) != nil {
		t.Fatal("schedule approval")
	}
	tr.Type = "signed_http"
	sign("schedule-qualify", []any{tr, s, nil}, true)
	if p.Check(ctx, tx, tr, s, nil) == nil {
		t.Fatal("foreign producer")
	}
	now := time.Now().UTC()
	i := execution.TriggerIdentity{Request: execution.TriggerRequest{ScheduledAt: now.Truncate(time.Minute), TriggerID: tr.ID, DeliveryID: uuid.New()}, DeploymentID: uuid.New(), ConfigurationID: uuid.New()}
	d := execution.DeploymentAuthority{DeploymentID: i.DeploymentID, ConfigurationID: i.ConfigurationID}
	sign("schedule-admit", []any{i, d}, now.Add(time.Minute))
	sign("schedule-mac", []any{i, "key"}, now.Add(time.Minute))
	i.DeadlineAt = now.Add(time.Second)
	d.DeadlineAt = i.DeadlineAt
	if p.AllowTriggerInputMAC(ctx, tx, i, "key") != nil || p.AllowTriggerInputMAC(ctx, tx, i, "foreign") == nil {
		t.Fatal("MAC authority")
	}
	if p.QualifyTrigger(ctx, tx, i, d) != nil {
		t.Fatal("approved deadline")
	}
	i.DeadlineAt = now.Add(2 * time.Minute)
	d.DeadlineAt = i.DeadlineAt
	if p.QualifyTrigger(ctx, tx, i, d) == nil || p.AllowTriggerInputMAC(ctx, tx, i, "key") == nil {
		t.Fatal("exceeded through time")
	}
	i.DeadlineAt = now.Add(time.Second)
	d.DeadlineAt = i.DeadlineAt
	i.Request.DeliveryID = uuid.New()
	if p.QualifyTrigger(ctx, tx, i, d) == nil || p.AllowTriggerInputMAC(ctx, tx, i, "key") == nil {
		t.Fatal("other delivery")
	}

	d.DeadlineAt = time.Time{}
	h := execution.HTTPProof{Schema: "signed_http/1", DeploymentID: d.DeploymentID, ConfigurationID: d.ConfigurationID, EventID: uuid.New()}
	sign("http-admit", []any{h, d, false}, now.Add(time.Minute))
	h.Deadline = now.Add(time.Second)
	d.DeadlineAt = h.Deadline
	h.ExecutionID, h.JobID, h.ReservationID, h.DeliveryID, h.ObjectID = uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	if p.QualifyHTTP(ctx, tx, h, d, false) != nil || p.QualifyHTTP(ctx, tx, h, d, true) == nil {
		t.Fatal("HTTP decision scope")
	}
	h.EventID = uuid.New()
	if p.QualifyHTTP(ctx, tx, h, d, false) == nil {
		t.Fatal("foreign event")
	}
}
