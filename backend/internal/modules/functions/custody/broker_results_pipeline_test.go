package custody

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"
	"superso.io/core/internal/authz"
	"superso.io/core/internal/database"
	core "superso.io/core/internal/migrations"
	dm "superso.io/core/internal/modules/database/migrations"
	docmodel "superso.io/core/internal/modules/database/model"
	docservice "superso.io/core/internal/modules/database/service"
	"superso.io/core/internal/modules/functions/accounting"
	"superso.io/core/internal/modules/functions/broker"
	"superso.io/core/internal/modules/functions/brokercap"
	"superso.io/core/internal/modules/functions/management"
	"superso.io/core/internal/modules/functions/security"
	"superso.io/core/internal/modules/functions/workerengine"
)

// Actual native Rules/Documents, Functions Claim/SQL/capability fencing and AES
// result custody run against one owned disposable PostgreSQL database. Host/key/
// pool/resource qualification remains explicitly SIMULATED. No tenant code/guest.
type pipelineBrokerKeyPolicy struct{ denied bool }

func (p *pipelineBrokerKeyPolicy) Allow(ctx context.Context, _, _ string) error {
	if _, ok := brokercap.CurrentTransaction(ctx); !ok || p.denied {
		return brokercap.ErrUnavailable
	}
	return nil
}

type pipelineOperationPolicy struct{}

func (pipelineOperationPolicy) Allow(context.Context, *sql.Tx, broker.Scope, string) error {
	return nil
}

type pipelineBrokerPolicy struct {
	mu       sync.Mutex
	deny     bool
	calls    int
	layer    string
	maxBytes int
}

func (p *pipelineBrokerPolicy) Snapshot(_ context.Context, _ *sql.Tx, _ broker.Scope, c management.ConfigurationCreate) (broker.PolicySnapshot, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.calls++
	if p.deny {
		return broker.PolicySnapshot{}, security.ErrUnavailable
	}
	out := broker.PolicySnapshot{EvidenceSHA256: strings.Repeat("f", 64), Project: c.Grants, Environment: c.Grants, Admitted: c.Grants, Current: c.Grants, MaxCalls: 100, MaxOutstanding: 8, MaxRequestBytes: 64 << 10, MaxResponseBytes: 256 << 10}
	if p.layer != "" {
		var selected *[]management.Grant
		switch p.layer {
		case "project":
			selected = &out.Project
		case "environment":
			selected = &out.Environment
		case "admitted":
			selected = &out.Admitted
		case "current":
			selected = &out.Current
		}
		if selected != nil {
			raw, _ := json.Marshal(*selected)
			var detached []management.Grant
			json.Unmarshal(raw, &detached)
			for i := range detached {
				detached[i].Limits.MaxBytes = p.maxBytes
			}
			*selected = detached
		}
	}
	return out, nil
}

type brokerPipelineFixture struct {
	base         resultFixture
	runtime      *broker.Runtime
	domain       *docservice.DatabaseServices
	policy       *pipelineBrokerPolicy
	token        string
	capKeyPolicy *pipelineBrokerKeyPolicy
	issueError   error
}

func setupBrokerPipeline(t *testing.T, mode string, maxBytes int) brokerPipelineFixture {
	return setupBrokerPipelineActor(t, mode, maxBytes, "owner")
}
func setupBrokerPipelineActor(t *testing.T, mode string, maxBytes int, actor string) brokerPipelineFixture {
	t.Helper()
	return setupBrokerWorker(t, mode, maxBytes, actor, "")
}
func setupBrokerWorker(t *testing.T, mode string, maxBytes int, actor, fingerprint string) brokerPipelineFixture {
	t.Helper()
	f := setupResult(t)
	db := f.s.DB
	var has bool
	if db.QueryRow(`SELECT EXISTS(SELECT 1 FROM information_schema.columns WHERE table_name='functions_service_operations' AND column_name='response_reserved_bytes')`).Scan(&has) != nil {
		t.Fatal("schema check")
	}
	if !has {
		raw, err := os.ReadFile("../migrations/009_broker_response_holds.sql")
		if err != nil {
			t.Fatal(err)
		}
		if _, err = db.Exec(string(raw)); err != nil {
			t.Fatal(err)
		}
	}
	cfg := management.ConfigurationCreate{EnvironmentVariables: map[string]string{}, Secrets: []management.SecretBinding{}, Grants: []management.Grant{{Service: "database", Actions: []string{"database.document.create", "database.document.delete", "database.document.get", "database.document.update"}, Resources: []string{"database/collections/items"}, Mode: mode, MaxCalls: 100, Limits: management.GrantLimits{MaxBytes: maxBytes}}}, Limits: management.ResourceLimits{MemoryMiB: 256, CPUMillis: 500, DeadlineSeconds: 30, TmpMiB: 64}, InvocationPolicy: management.InvocationPolicy{Mode: "authenticated", AllowedKeyIDs: []uuid.UUID{}, MaxPerMinute: 60}, RetryPolicy: management.RetryPolicy{Mode: "none", MaxAttempts: 1, SideEffects: "broker_idempotent"}}
	raw, _ := json.Marshal(cfg)
	env, _ := json.Marshal(cfg.EnvironmentVariables)
	limits, _ := json.Marshal(cfg.Limits)
	invocation, _ := json.Marshal(cfg.InvocationPolicy)
	retry, _ := json.Marshal(cfg.RetryPolicy)
	if _, err := db.Exec(`UPDATE functions_configurations SET environment_variables=$2,limits=$3,invocation_policy=$4,retry_policy=$5,content_hash=$6 WHERE id=$1`, f.configuration, env, limits, invocation, retry, digest(raw)); err != nil {
		t.Fatal(err)
	}
	actions, _ := json.Marshal(cfg.Grants[0].Actions)
	resources, _ := json.Marshal(cfg.Grants[0].Resources)
	gl, _ := json.Marshal(map[string]int{"max_calls": 100, "max_bytes": maxBytes})
	if _, err := db.Exec(`INSERT INTO functions_grants(project_id,environment,configuration_id,service,actions,resources,mode,limits) VALUES($1,'development',$2,'database',$3,$4,$5,$6)`, f.scope.Principal.ProjectID, f.configuration, actions, resources, mode, gl); err != nil {
		t.Fatal(err)
	}
	wrapped := &database.DB{DB: db}
	all := append([]core.Migration{}, dm.All...)
	all = append(all, authz.Migrations...)
	if err := core.NewRunner(wrapped).Run(context.Background(), all); err != nil {
		t.Fatal(err)
	}
	domain := docservice.NewDatabaseServices(wrapped)
	collection := "items"
	if _, err := domain.Rules.Upsert(context.Background(), f.scope.Principal.ProjectID, &collection, docmodel.RuleSet{Read: true, Write: true}); err != nil {
		t.Fatal(err)
	}
	if err := domain.Rules.Deploy(context.Background(), f.scope.Principal.ProjectID, &collection, "owned-fixture"); err != nil {
		t.Fatal(err)
	}
	if actor != "owner" {
		if _, err := db.Exec(`UPDATE functions_executions SET actor_type=$2 WHERE id=$1`, f.execution.ID, actor); err != nil {
			t.Fatal(err)
		}
	}
	if fingerprint != "" {
		if _, err := db.Exec("UPDATE functions_workers SET certificate_fingerprint=$1 WHERE id=$2", fingerprint, f.peer.ID); err != nil {
			t.Fatal(err)
		}
		f.peer.CertificateFingerprint = fingerprint
	}
	f.claim(t)
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	keyPolicy := &pipelineBrokerKeyPolicy{}
	codec, err := brokercap.NewEd25519(brokercap.Options{ActiveKeyID: "broker-fixture", Issuer: "broker-owned-fixture", AllowedIssuers: []string{"broker-owned-fixture"}, PrivateKeys: map[string]ed25519.PrivateKey{"broker-fixture": priv}, PublicKeys: map[string]ed25519.PublicKey{"broker-fixture": pub}, Policy: keyPolicy})
	if err != nil {
		t.Fatal(err)
	}
	f.engine.BrokerCapabilities = codec
	policy := &pipelineBrokerPolicy{}
	mac, err := broker.NewOperationMACKeys("operation-fixture", map[string][]byte{"operation-fixture": bytes.Repeat([]byte{3}, 32)}, pipelineOperationPolicy{})
	if err != nil {
		t.Fatal(err)
	}
	runtime := &broker.Runtime{DB: db, Engine: f.engine, Signer: codec, Policy: policy, Fingerprints: mac, Results: &BrokerResults{DB: db, Objects: f.s.Objects}, Database: broker.Database{Rules: domain.Rules, Documents: domain.Document}}
	cap, err := runtime.Issue(context.Background(), f.peer, f.lease.JobID, workerengine.Proof{LeaseID: f.lease.LeaseID, Generation: f.lease.Generation, LeaseToken: f.lease.LeaseToken})
	if err != nil && actor == "owner" {
		t.Fatal("native W12 issue", err)
	}
	return brokerPipelineFixture{base: f, runtime: runtime, domain: domain, policy: policy, token: cap.Token, capKeyPolicy: keyPolicy, issueError: err}
}
func (f brokerPipelineFixture) request(action, doc, input string) broker.Call {
	return broker.Call{ExecutionID: f.base.execution.ID, AttemptID: *f.base.lease.ExecutionAttemptID, Generation: f.base.lease.Generation, OperationID: uuid.New(), Service: "database", Action: action, Resource: "database/collections/items/documents/" + doc, Input: json.RawMessage(input)}
}
func (f brokerPipelineFixture) call(r broker.Call) (broker.Result, error) {
	return f.runtime.Call(context.Background(), f.base.peer, f.token, r)
}
func TestBrokerPipelineActualNativeRulesFourActionsAndEncryptedReplay(t *testing.T) {
	f := setupBrokerPipeline(t, "service", 4096)
	create := f.request("database.document.create", "stable-id", `{"data":{"value":1}}`)
	first, err := f.call(create)
	if err != nil {
		t.Fatal("actual native broker create", err)
	}
	defer clear(first.Output)
	// Mutate through the real native service: exact operation replay must retain its
	// original known projection instead of calling Create or reading today's data.
	if _, err = f.domain.Document.Update(context.Background(), f.base.scope.Principal.ProjectID, "items", "stable-id", map[string]interface{}{"value": 2}, nil); err != nil {
		t.Fatal(err)
	}
	replay := create
	replay.Input = json.RawMessage(` { "data": { "value": 1 } } `)
	again, err := f.call(replay)
	defer clear(again.Output)
	if err != nil || !bytes.Equal(first.Output, again.Output) {
		t.Fatal("exact encrypted native replay changed", err)
	}
	changed := create
	changed.Input = json.RawMessage(`{"data":{"value":3}}`)
	if _, err = f.call(changed); !errors.Is(err, broker.ErrConflict) {
		t.Fatal("conflicting input reused operation", err)
	}
	for _, r := range []broker.Call{f.request("database.document.get", "stable-id", `{}`), f.request("database.document.update", "stable-id", `{"data":{"value":4}}`), f.request("database.document.delete", "stable-id", `{}`)} {
		out, err := f.call(r)
		clear(out.Output)
		if err != nil {
			t.Fatal("actual native document action", r.Action, err)
		}
	}
	var known int
	var reserved int64
	if err = f.base.s.DB.QueryRow(`SELECT count(*),(SELECT reserved_storage_bytes FROM functions_quotas WHERE project_id=$2) FROM functions_service_operations WHERE execution_id=$1 AND state='succeeded' AND response_settled_at IS NOT NULL`, f.base.execution.ID, f.base.scope.Principal.ProjectID).Scan(&known, &reserved); err != nil || known != 4 || reserved != 1310720 {
		t.Fatal("native operation/hold accounting", known, reserved, err)
	}
}
func TestBrokerPipelineZeroBytesAndOwnerCallerModeNeverInitiate(t *testing.T) {
	for _, mode := range []string{"zero", "caller"} {
		t.Run(mode, func(t *testing.T) {
			grantMode := "service"
			max := 4096
			if mode == "zero" {
				max = 0
			} else {
				grantMode = "caller"
			}
			f := setupBrokerPipeline(t, grantMode, max)
			_, err := f.call(f.request("database.document.get", "id", `{}`))
			if mode == "caller" && !errors.Is(err, security.ErrActorRequired) || mode == "zero" && !errors.Is(err, security.ErrDenied) {
				t.Fatal("byte/actor policy not enforced", err)
			}
			var n int
			if err = f.base.s.DB.QueryRow(`SELECT count(*) FROM functions_service_operations WHERE execution_id=$1`, f.base.execution.ID).Scan(&n); err != nil || n != 0 {
				t.Fatal("denied request initiated effect")
			}
		})
	}
}
func TestBrokerPipelineRuleRevocationProtectsStoredProjection(t *testing.T) {
	f := setupBrokerPipeline(t, "service", 4096)
	r := f.request("database.document.create", "rule-id", `{"data":{"private":"owned-fixture"}}`)
	out, err := f.call(r)
	clear(out.Output)
	if err != nil {
		t.Fatal(err)
	}
	collection := "items"
	if _, err = f.domain.Rules.Upsert(context.Background(), f.base.scope.Principal.ProjectID, &collection, docmodel.RuleSet{Read: false, Write: false}); err != nil {
		t.Fatal(err)
	}
	if err = f.domain.Rules.Deploy(context.Background(), f.base.scope.Principal.ProjectID, &collection, "owned-fixture"); err != nil {
		t.Fatal(err)
	}
	if out, err = f.call(r); !errors.Is(err, security.ErrDenied) || len(out.Output) != 0 {
		clear(out.Output)
		t.Fatal("revoked native rule disclosed cached data", err)
	}
}
func TestBrokerPipelinePostIOOverflowIsUncertainAndNeverResent(t *testing.T) {
	f := setupBrokerPipeline(t, "service", 128)
	if _, err := f.domain.Document.Create(context.Background(), f.base.scope.Principal.ProjectID, "items", "large", map[string]interface{}{"payload": strings.Repeat("x", 1024)}, nil); err != nil {
		t.Fatal(err)
	}
	r := f.request("database.document.get", "large", `{}`)
	out, err := f.call(r)
	if !errors.Is(err, broker.ErrUncertain) || len(out.Output) != 0 {
		clear(out.Output)
		t.Fatal("postIO overflow fabricated success", err)
	}
	out, err = f.call(r)
	if !errors.Is(err, broker.ErrUncertain) && !errors.Is(err, broker.ErrPending) {
		clear(out.Output)
		t.Fatal("uncertain operation was resent", err)
	}
	var held bool
	if err = f.base.s.DB.QueryRow(`SELECT response_reserved_bytes=128 AND response_consumed_bytes=0 AND response_settled_at IS NULL AND state IN ('pending','uncertain') FROM functions_service_operations WHERE execution_id=$1 AND operation_id=$2`, r.ExecutionID, r.OperationID).Scan(&held); err != nil || !held {
		t.Fatal("uncertain response hold released", err)
	}
}

func TestBrokerPipelineCommittedMutationThenCipherFailureIsNeverResent(t *testing.T) {
	f := setupBrokerPipeline(t, "service", 4096)
	storage := f.runtime.Results.(*BrokerResults)
	o := *storage.Objects
	o.Gateway = resultMutatingGateway{o.Gateway}
	copyStorage := *storage
	copyStorage.Objects = &o
	f.runtime.Results = &copyStorage
	r := f.request("database.document.create", "uncertain-id", `{"data":{"committed":true}}`)
	out, err := f.call(r)
	if !errors.Is(err, broker.ErrUncertain) || len(out.Output) != 0 {
		clear(out.Output)
		t.Fatal("post-mutation custody failure fabricated result", err)
	}
	doc, err := f.domain.Document.Get(context.Background(), f.base.scope.Principal.ProjectID, "items", "uncertain-id")
	if err != nil || doc == nil {
		t.Fatal("fixture did not commit actual native mutation", err)
	}
	out, err = f.call(r)
	if !errors.Is(err, broker.ErrUncertain) && !errors.Is(err, broker.ErrPending) {
		clear(out.Output)
		t.Fatal("uncertain native write was resent", err)
	}
	var known bool
	if err = f.base.s.DB.QueryRow(`SELECT count(*)=1 AND bool_and(state IN ('pending','uncertain') AND response_settled_at IS NULL AND response_reserved_bytes=4096) FROM functions_service_operations WHERE execution_id=$1`, r.ExecutionID).Scan(&known); err != nil || !known {
		t.Fatal("pending/uncertain intent lost", err)
	}
}
func TestBrokerPipelineOutstandingAndProjectStorageBudgetsBeforeDomainIO(t *testing.T) {
	t.Run("storage", func(t *testing.T) {
		f := setupBrokerPipeline(t, "service", 4096)
		if _, err := f.base.s.DB.Exec(`UPDATE functions_quotas SET max_storage_bytes=reserved_storage_bytes WHERE project_id=$1`, f.base.scope.Principal.ProjectID); err != nil {
			t.Fatal(err)
		}
		if _, err := f.call(f.request("database.document.create", "not-created", `{"data":{"ok":true}}`)); !errors.Is(err, accounting.ErrQuota) {
			t.Fatal("response hold exceeded project capacity", err)
		}
		var count int
		if err := f.base.s.DB.QueryRow(`SELECT count(*) FROM functions_service_operations WHERE execution_id=$1`, f.base.execution.ID).Scan(&count); err != nil || count != 0 {
			t.Fatal("quota denial initiated effect")
		}
	})
	t.Run("outstanding", func(t *testing.T) {
		f := setupBrokerPipeline(t, "service", 4096)
		proof := workerengine.Proof{LeaseID: f.base.lease.LeaseID, Generation: f.base.lease.Generation, LeaseToken: f.base.lease.LeaseToken}
		err := f.base.engine.WithObjectAuthority(context.Background(), f.base.peer, f.base.lease.JobID, proof, func(ctx context.Context, tx *sql.Tx, j workerengine.Job, l workerengine.Lease) error {
			for i := 0; i < 8; i++ {
				if err := (accounting.Ledger{}).ReserveBrokerResponse(ctx, tx, accounting.BrokerInitiation{Scope: accounting.Scope{ProjectID: j.ProjectID, Environment: j.Environment}, ID: uuid.New(), ExecutionID: *j.ExecutionID, AttemptID: *l.ExecutionAttemptID, OperationID: uuid.New(), ConfigurationID: *j.ConfigurationID, LeaseID: l.LeaseID, Generation: l.Generation, Service: "database", Action: "database.document.get", Resource: "database/collections/items/documents/pending", RequestHash: strings.Repeat("e", 64), FingerprintKeyID: "operation-fixture", MaxResponseBytes: 64}); err != nil {
					return err
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		if _, err = f.call(f.request("database.document.create", "ninth", `{"data":{"ok":true}}`)); !errors.Is(err, workerengine.ErrQuota) {
			t.Fatal("ninth outstanding effect admitted", err)
		}
	})
}

func TestBrokerPipelineCumulativeCallCeilingAllowsFreeKnownReplay(t *testing.T) {
	f := setupBrokerPipeline(t, "service", 4096)
	r := f.request("database.document.create", "first", `{"data":{"ok":true}}`)
	first, err := f.call(r)
	defer clear(first.Output)
	if err != nil {
		t.Fatal(err)
	}
	// Synthetic retained history only exercises the100-call counter. All99 records
	// share one actual authenticated charged cipher object, with zero dedup charge.
	_, err = f.base.s.DB.Exec(`INSERT INTO functions_service_operations(project_id,environment,execution_id,attempt_id,operation_id,service,action,resource,request_hash,state,result_object_id,response_reserved_bytes,response_consumed_bytes,response_settled_at,fingerprint_key_id) SELECT project_id,environment,execution_id,attempt_id,uuid_generate_v4(),service,action,resource,repeat('d',64),'succeeded',result_object_id,response_reserved_bytes,0,clock_timestamp(),fingerprint_key_id FROM functions_service_operations CROSS JOIN generate_series(1,99) WHERE execution_id=$1 AND operation_id=$2`, r.ExecutionID, r.OperationID)
	if err != nil {
		t.Fatal(err)
	}
	if out, err := f.call(f.request("database.document.create", "beyond-limit", `{"data":{"ok":true}}`)); !errors.Is(err, workerengine.ErrQuota) {
		clear(out.Output)
		t.Fatal("101st operation admitted", err)
	}
	again, err := f.call(r)
	defer clear(again.Output)
	if err != nil || !bytes.Equal(first.Output, again.Output) {
		t.Fatal("known replay consumed new call quota", err)
	}
}
func TestBrokerPipelineConcurrentSameOperationNeverDuplicatesNativeEffect(t *testing.T) {
	f := setupBrokerPipeline(t, "service", 4096)
	r := f.request("database.document.create", "concurrent-id", `{"data":{"once":true}}`)
	var wg sync.WaitGroup
	success := make(chan struct{}, 4)
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			out, err := f.call(r)
			defer clear(out.Output)
			if err == nil {
				success <- struct{}{}
			} else if !errors.Is(err, broker.ErrPending) {
				t.Error("concurrent operation", err)
			}
		}()
	}
	wg.Wait()
	close(success)
	if len(success) == 0 {
		t.Fatal("no operation completed")
	}
	var count, docs int
	if err := f.base.s.DB.QueryRow(`SELECT (SELECT count(*) FROM functions_service_operations WHERE execution_id=$1),(SELECT count(*) FROM db_documents WHERE project_id=$2 AND doc_id='concurrent-id')`, r.ExecutionID, f.base.scope.Principal.ProjectID).Scan(&count, &docs); err != nil || count != 1 || docs != 1 {
		t.Fatal("duplicate native intent/effect", count, docs, err)
	}
}

func TestBrokerPipelineEveryQualifiedLayerNarrowsByteAllowance(t *testing.T) {
	for _, layer := range []string{"project", "environment", "admitted", "current"} {
		t.Run(layer, func(t *testing.T) {
			f := setupBrokerPipeline(t, "service", 4096)
			f.policy.layer = layer
			f.policy.maxBytes = 128
			cap, err := f.runtime.Issue(context.Background(), f.base.peer, f.base.lease.JobID, workerengine.Proof{LeaseID: f.base.lease.LeaseID, Generation: f.base.lease.Generation, LeaseToken: f.base.lease.LeaseToken})
			if err != nil {
				t.Fatal(err)
			}
			f.token = cap.Token
			input, _ := json.Marshal(map[string]any{"data": map[string]string{"payload": strings.Repeat("x", 200)}})
			if _, err = f.call(f.request("database.document.create", "blocked", string(input))); !errors.Is(err, security.ErrDenied) {
				t.Fatal("qualified layer byte cap ignored", layer, err)
			}
			var count int
			if err = f.base.s.DB.QueryRow(`SELECT count(*) FROM functions_service_operations WHERE execution_id=$1`, f.base.execution.ID).Scan(&count); err != nil || count != 0 {
				t.Fatal("byte denial initiated effect")
			}
		})
	}
}

type revokingBrokerDocs struct {
	broker.Documents
	policy *pipelineBrokerKeyPolicy
}

func (d revokingBrokerDocs) Create(ctx context.Context, p uuid.UUID, c, id string, data map[string]interface{}, subject *string) (*docmodel.Document, error) {
	doc, err := d.Documents.Create(ctx, p, c, id, data, subject)
	if err == nil {
		d.policy.denied = true
	}
	return doc, err
}
func TestBrokerPipelinePostMutationKeyRevocationPreservesTerminalUncertainty(t *testing.T) {
	f := setupBrokerPipeline(t, "service", 4096)
	f.runtime.Database.Documents = revokingBrokerDocs{Documents: f.domain.Document, policy: f.capKeyPolicy}
	r := f.request("database.document.create", "key-revoked", `{"data":{"committed":true}}`)
	out, err := f.call(r)
	if !errors.Is(err, broker.ErrUncertain) || len(out.Output) != 0 {
		clear(out.Output)
		t.Fatal("revoked key exposed successful effect result", err)
	}
	if _, err = f.domain.Document.Get(context.Background(), f.base.scope.Principal.ProjectID, "items", "key-revoked"); err != nil {
		t.Fatal("actual native mutation missing", err)
	}
	// The worker cannot erase a pending broker effect by requesting success. Host
	// metering/stop providers are explicit SIMULATIONS; SQL normalization is real.
	finish := f.base.finish(`{"requested":"success"}`)
	if _, err = f.base.engine.Complete(context.Background(), f.base.peer, f.base.lease.JobID, finish); err != nil {
		t.Fatal("native uncertain completion", err)
	}
	var honest bool
	var reserved int64
	if err = f.base.s.DB.QueryRow(`SELECT e.state='dead_letter' AND e.error_code='UNCERTAIN_EFFECTS' AND e.result_object_id IS NULL AND a.side_effect_state='uncertain',q.reserved_storage_bytes FROM functions_executions e JOIN functions_attempts a ON a.execution_id=e.id JOIN functions_quotas q ON q.project_id=e.project_id WHERE e.id=$1`, r.ExecutionID).Scan(&honest, &reserved); err != nil || !honest || reserved != 4096 {
		t.Fatal("terminal result hid unresolved broker effect/hold", honest, reserved, err)
	}
}

func TestBrokerPipelineUnknownAndUnqualifiedTriggerActorsCannotIssue(t *testing.T) {
	for _, actor := range []string{"unrecognized", "schedule", "service_event"} {
		t.Run(actor, func(t *testing.T) {
			f := setupBrokerPipelineActor(t, "service", 4096, actor)
			if !errors.Is(f.issueError, security.ErrDenied) || f.token != "" {
				t.Fatal("unqualified execution actor obtained broker capability", actor, f.issueError)
			}
			var n int
			if err := f.base.s.DB.QueryRow(`SELECT count(*) FROM functions_service_operations WHERE execution_id=$1`, f.base.execution.ID).Scan(&n); err != nil || n != 0 {
				t.Fatal("unqualified actor initiated effect")
			}
		})
	}
}
