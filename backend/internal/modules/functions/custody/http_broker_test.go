package custody

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"database/sql"
	"encoding/json"
	"github.com/google/uuid"
	"net/http"
	"net/http/httptest"
	"superso.io/core/internal/database"
	core "superso.io/core/internal/migrations"
	aidto "superso.io/core/internal/modules/ai/dto"
	ai "superso.io/core/internal/modules/ai/migrations"
	airepository "superso.io/core/internal/modules/ai/repository"
	aiservice "superso.io/core/internal/modules/ai/service"
	docservice "superso.io/core/internal/modules/database/service"
	"superso.io/core/internal/modules/functions/broker"
	"superso.io/core/internal/modules/functions/brokercap"
	w "superso.io/core/internal/modules/functions/workerengine"
	"sync/atomic"
	"testing"
	"time"
)

func verifyHTTPBroker(t *testing.T, engine *w.Store, objects *Objects, peer w.Peer, lease *w.Lease, policy *testHTTPPolicy) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	codec, err := brokercap.NewEd25519(brokercap.Options{ActiveKeyID: "broker-fixture", Issuer: "broker-owned-fixture", AllowedIssuers: []string{"broker-owned-fixture"}, PrivateKeys: map[string]ed25519.PrivateKey{"broker-fixture": priv}, PublicKeys: map[string]ed25519.PublicKey{"broker-fixture": pub}, Policy: &pipelineBrokerKeyPolicy{}})
	if err != nil {
		t.Fatal(err)
	}
	engine.BrokerCapabilities = codec
	mac, err := broker.NewOperationMACKeys("operation-fixture", map[string][]byte{"operation-fixture": bytes.Repeat([]byte{3}, 32)}, pipelineOperationPolicy{})
	if err != nil {
		t.Fatal(err)
	}
	domain := docservice.NewDatabaseServices(&database.DB{DB: engine.DB})
	runtime := &broker.Runtime{DB: engine.DB, Engine: engine, Signer: codec, Policy: &pipelineBrokerPolicy{}, Fingerprints: mac, Results: &BrokerResults{DB: engine.DB, Objects: objects}, Database: broker.Database{Rules: domain.Rules, Documents: domain.Document}}
	ctx := context.Background()
	issue := func() (broker.Capability, error) {
		return runtime.Issue(ctx, peer, lease.JobID, artifactLeaseProof(lease))
	}
	token, e := issue()
	if e != nil || token.Token == "" || !token.ExpiresAt.After(time.Now()) {
		t.Fatal("trigger capability issuance", e)
	}
	called := 0
	var held context.Context
	var original w.Job
	var active *sql.Tx
	use := func() error {
		return engine.WithCapabilityAuthority(ctx, peer, token.Token, func(bound context.Context, tx *sql.Tx, j w.Job, l w.Lease, c brokercap.Claims) error {
			if c.ActorType != "trigger" || c.SubjectID != "" || j.ID != lease.JobID || l.LeaseID != lease.LeaseID || !w.TriggerAuthorized(bound, tx, j) {
				t.Fatal("trigger authority scope")
			}
			original, active, held = j, tx, bound
			called++
			return nil
		})
	}
	if err := use(); err != nil || called != 1 || w.TriggerAuthorized(held, active, original) {
		t.Fatal("use or scope lifetime", err)
	}
	wrapped := &database.DB{DB: engine.DB}
	if err := core.NewRunner(wrapped).Run(ctx, ai.All); err != nil {
		t.Fatal(err)
	}
	var calls atomic.Int32
	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Header.Get("Authorization") != "Bearer synthetic-project" {
			w.WriteHeader(403)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"model":"fixture","choices":[{"message":{"role":"assistant","content":"project response"}}]}`))
	}))
	defer stub.Close()
	t.Setenv("AI_ALLOW_PRIVATE_ENDPOINTS", "true")
	gateway := aiservice.New(airepository.New(wrapped), "synthetic-fixture")
	if _, err := gateway.SaveProvider(ctx, lease.ProjectID, aidto.SaveProviderRequest{ProviderName: "deepseek", APIKey: "synthetic-project", Enabled: true, BaseURL: stub.URL}); err != nil {
		t.Fatal(err)
	}
	runtime.AI = gateway
	req := broker.Call{ExecutionID: lease.ResourceID, AttemptID: *lease.ExecutionAttemptID, Generation: lease.Generation, OperationID: uuid.New(), Service: "ai", Action: "ai.chat", Resource: "ai/chat", Input: json.RawMessage(`{"messages":[{"role":"user","content":"hello"}]}`)}
	for i := 0; i < 2; i++ {
		out, err := runtime.Call(ctx, peer, token.Token, req)
		if err != nil || !bytes.Contains(out.Output, []byte("project response")) || calls.Load() != 1 {
			t.Fatal("trigger gateway replay", i, calls.Load(), err)
		}
	}
	policy.deny = true
	req.OperationID = uuid.New()
	if out, err := runtime.Call(ctx, peer, token.Token, req); err == nil || len(out.Output) != 0 || calls.Load() != 1 {
		t.Fatal("revoked gateway")
	}

	if err := use(); err == nil || called != 1 {
		t.Fatal("used revoked authority")
	}
	if cap, e := issue(); e == nil || cap.Token != "" {
		t.Fatal("revoked trigger authority")
	}
	policy.deny = false
}
