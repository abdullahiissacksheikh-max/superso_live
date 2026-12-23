package main

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"superso.io/core/internal/modules/functions/persistence"
	sp "superso.io/core/internal/modules/functions/supervisorproof"
	"testing"
	"time"

	"github.com/google/uuid"
	w "superso.io/core/internal/modules/functions/workerengine"
)

func TestExactPreparationDecision(t *testing.T) {
	dir, e := os.MkdirTemp("/tmp", "expiry-")
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	root, e := os.OpenRoot(dir)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { root.Close() })
	observer, private, _ := ed25519.GenerateKey(nil)
	_, challenge, _ := ed25519.GenerateKey(nil)
	cfg := config{Deployment: uuid.New(), Stage: "staging", Role: "physical", Socket: filepath.Join(dir, "socket"), Observer: observer, Seed: challenge.Seed()}
	a := readinessEndpoint(t, cfg, root)
	now := time.Now().UTC()
	v := w.PreparationExpiry{ProjectID: uuid.New(), FunctionID: uuid.New(), JobID: uuid.New(), ResourceID: uuid.New(), Environment: "development", Kind: "build", Deadline: now.Add(-time.Second)}
	ctx := context.Background()
	if a.AuthorizePreparation(ctx, v) == nil {
		t.Fatal("unsigned timeout")
	}
	encode := func(stage, environment string) []byte {
		subject := v
		subject.Environment = environment
		raw, _ := json.Marshal(struct {
			Deployment      uuid.UUID
			Stage           string
			Subject         w.PreparationExpiry
			Issued, Expires int64
		}{cfg.Deployment, stage, subject, now.Unix(), now.Unix() + 120})
		return raw
	}
	for _, c := range []struct {
		stage, environment string
		ok                 bool
	}{{"production", "production", true}, {"production", "development", true}, {"staging", "production", false}, {"", "development", false}, {"other", "development", false}} {
		if _, e := prepare(bytes.NewReader(encode(c.stage, c.environment)), "expire-preparation"); (e == nil) != c.ok {
			t.Fatal("expiry stage scope", c.stage, c.environment)
		}
	}
	message, e := prepare(bytes.NewReader(encode("staging", "development")), "expire-preparation")
	if e != nil {
		t.Fatal(e)
	}
	input, _ := json.Marshal(struct {
		Message, Signature []byte
		Observer           ed25519.PublicKey
	}{message, ed25519.Sign(private, message), observer})
	body, e := assemble(bytes.NewReader(input))
	digest, _ := scopeHash(v)
	if e != nil || root.WriteFile("expire-preparation-"+digest+".json", body, 0600) != nil {
		t.Fatal("install fixture", e)
	}
	if a.AuthorizePreparation(ctx, v) != nil {
		t.Fatal("valid approval refused")
	}
	for _, edit := range []func(*w.PreparationExpiry){
		func(x *w.PreparationExpiry) { x.Kind = "readiness" },
		func(x *w.PreparationExpiry) { x.JobID = uuid.New() },
		func(x *w.PreparationExpiry) { x.ProjectID = uuid.New() },
		func(x *w.PreparationExpiry) { x.Deadline = x.Deadline.Add(time.Microsecond) },
		func(x *w.PreparationExpiry) { x.Environment = "production" },
	} {
		other := v
		edit(&other)
		if a.AuthorizePreparation(ctx, other) == nil {
			t.Fatal("rebound admission")
		}
	}
}

// A withheld subject is authenticated by its full local canonical digest.
// An approved decision cannot be used for a different owner or deployment.
func TestPrivateDecisionOverAuthoritySocket(t *testing.T) {
	dir, e := os.MkdirTemp("/tmp", "private-")
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	root, e := os.OpenRoot(dir)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { root.Close() })
	observer, private, _ := ed25519.GenerateKey(nil)
	_, challenge, _ := ed25519.GenerateKey(nil)
	cfg := config{Deployment: uuid.New(), Stage: "staging", Role: "policy", Socket: filepath.Join(dir, "policy"), Observer: observer, Seed: challenge.Seed()}
	policy := sp.Policy{Proof: readinessEndpoint(t, cfg, root)}
	ctx := context.Background()
	principal := persistence.Scope{ProjectID: uuid.New(), OwnerID: uuid.New(), Environment: "development"}
	function, release := uuid.New(), uuid.New()
	if _, e := policy.Activate(ctx, new(sql.Tx), principal, function, release); e == nil {
		t.Fatal("unsigned activation")
	}
	scope := []any{principal, function, release}
	hash, _ := scopeHash(scope)
	now := time.Now().Unix()
	st := sp.Statement{Deployment: cfg.Deployment.String(), Purpose: "activate", Binding: hash, Issued: now, Expires: now + 90, Result: json.RawMessage(`{"Approved":true,"RevokeExisting":true}`)}
	raw, _ := json.Marshal(st)
	packet, _ := json.Marshal(sp.Envelope{Statement: st, Signature: ed25519.Sign(private, append([]byte(sp.Domain), raw...))})
	if root.WriteFile(st.Purpose+"-"+hash+".json", packet, 0600) != nil {
		t.Fatal("install")
	}
	if revoke, e := policy.Activate(ctx, new(sql.Tx), principal, function, release); e != nil || !revoke {
		t.Fatal("activation refused", e)
	}
	other := principal
	other.OwnerID = uuid.New()
	if _, e := policy.Activate(ctx, new(sql.Tx), other, function, release); e == nil {
		t.Fatal("owner drift")
	}
	raw, _ = json.Marshal(scope)
	q := sp.Request{Deployment: st.Deployment, Purpose: st.Purpose, Binding: hash, Challenge: uuid.NewString(), Subject: raw}
	if _, e := cfg.answer(root, q); e == nil {
		t.Fatal("unexpected private projection")
	}
	q.Purpose = "control"
	q.Subject = json.RawMessage("null")
	// Install a matching exact decision too. The projection is mandatory.
	st.Purpose = q.Purpose
	st.Result = json.RawMessage("true")
	raw, _ = json.Marshal(st)
	packet, _ = json.Marshal(sp.Envelope{Statement: st, Signature: ed25519.Sign(private, append([]byte(sp.Domain), raw...))})
	if root.WriteFile(st.Purpose+"-"+hash+".json", packet, 0600) != nil {
		t.Fatal("install")
	}
	if _, e := cfg.answer(root, q); e == nil {
		t.Fatal("missing mandatory projection")
	}
}
