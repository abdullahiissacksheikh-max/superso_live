package custody

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/accounting"
	"superso.io/core/internal/modules/functions/artifact"
	"superso.io/core/internal/modules/functions/buildplane"
	"superso.io/core/internal/modules/functions/execution"
	"superso.io/core/internal/modules/functions/management"
	"superso.io/core/internal/modules/functions/security"
	"superso.io/core/internal/modules/functions/triggers"
)

// Real native SQL + AES-GCM/receipt/input ledger; producer/host/artifact/key
// qualification is explicitly SIMULATED. No scheduler daemon/guest/provider runs.
type triggerQualificationFixture struct {
	deny   bool
	mutate string
	calls  int
}

func (q *triggerQualificationFixture) Check(context.Context, *sql.Tx, triggers.Trigger, *triggers.Schedule, *triggers.Event) error {
	if q == nil || q.deny {
		return triggers.ErrUnavailable
	}
	return nil
}
func (q *triggerQualificationFixture) QualifyTrigger(ctx context.Context, tx *sql.Tx, i execution.TriggerIdentity, a execution.DeploymentAuthority) error {
	if q == nil || q.deny {
		return execution.ErrUnavailable
	}
	q.calls++
	if a.RuntimeKey != "custody-fixture" || i.Request.TriggerID == uuid.Nil || i.DeploymentID != a.DeploymentID {
		return execution.ErrUnavailable
	}
	if q.mutate == "detached" {
		a.Configuration.EnvironmentVariables["MUTATED"] = "yes"
		return nil
	}
	if q.mutate != "" {
		_, err := tx.ExecContext(ctx, q.mutate, i.Request.ProjectID, i.ConfigurationID)
		return err
	}
	return nil
}

type triggerMACPolicyFixture struct {
	deny   bool
	mutate string
	calls  int
}

func (p *triggerMACPolicyFixture) AllowTriggerInputMAC(ctx context.Context, tx *sql.Tx, i execution.TriggerIdentity, key string) error {
	if p == nil || p.deny || key != "trigger-test-v1" {
		return ErrUnavailable
	}
	p.calls++
	if p.mutate != "" {
		_, err := tx.ExecContext(ctx, p.mutate, i.Request.ProjectID, i.ConfigurationID)
		return err
	}
	return nil
}

type triggerFixture struct {
	base   fixture
	store  *triggers.Store
	engine *execution.TriggerStore
	inputs *TriggerInputs
	qual   *triggerQualificationFixture
	mac    *triggerMACPolicyFixture
	tid    uuid.UUID
	config management.ConfigurationCreate
}

func setupTrigger(t *testing.T, template string) *triggerFixture {
	t.Helper()
	f := setup(t)
	applyTriggerProofFixture(t, f.s.DB) // Explicit unregistered011 native fixture, not product registration.
	ctx := context.Background()
	c := management.ConfigurationCreate{EnvironmentVariables: map[string]string{}, Secrets: []management.SecretBinding{}, Grants: []management.Grant{}, Limits: management.ResourceLimits{MemoryMiB: 256, CPUMillis: 500, DeadlineSeconds: 30, TmpMiB: 64}, InvocationPolicy: management.InvocationPolicy{Mode: "authenticated", AllowedKeyIDs: []uuid.UUID{}, MaxPerMinute: 60}, RetryPolicy: management.RetryPolicy{Mode: "none", MaxAttempts: 1, SideEffects: "none"}}
	x := &triggerFixture{base: f, qual: &triggerQualificationFixture{}, mac: &triggerMACPolicyFixture{}, config: c}
	x.updateConfig(t)
	tx, err := f.s.DB.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	var version uuid.UUID
	if tx.QueryRow(`SELECT version_id FROM functions_deployments WHERE id=$1`, f.deployment).Scan(&version) != nil {
		t.Fatal("artifact ancestry")
	}
	ledger := accounting.Ledger{}
	sc := accounting.Scope{ProjectID: f.scope.Principal.ProjectID, Environment: "development"}
	artifact := uuid.New()
	err = ledger.InsertUncharged(ctx, tx, sc, accounting.Object{ID: artifact, Kind: "artifact", SHA256: digest(nil), StorageKey: "synthetic-qualified-native-artifact", SizeBytes: 0, State: "verified"})
	if err == nil {
		_, err = tx.Exec(`UPDATE functions_versions SET object_id=$2 WHERE id=$1`, version, artifact)
	}
	var hold *accounting.DirectHold
	if err == nil {
		hold, err = ledger.ReserveDirect(ctx, tx, sc, 0)
	}
	if err == nil {
		err = ledger.ChargeDirect(ctx, tx, hold, artifact)
	}
	if err != nil {
		tx.Rollback()
		t.Fatal(err)
	}
	if err = tx.Commit(); err != nil {
		t.Fatal(err)
	}
	keys, err := NewTriggerMACKeys("trigger-test-v1", map[string][]byte{"trigger-test-v1": bytes.Repeat([]byte{25}, 32)}, x.mac)
	if err != nil {
		t.Fatal(err)
	}
	x.inputs = &TriggerInputs{DB: f.s.DB, Objects: f.s.Objects, MAC: keys}
	x.engine = &execution.TriggerStore{DB: f.s.DB, Authority: x.qual, Inputs: x.inputs}
	x.store = &triggers.Store{DB: f.s.DB, Qualifier: x.qual, Admission: &triggers.NativeAdmission{DB: f.s.DB, Executions: x.engine}}
	var raw any
	if template != "" {
		raw = []byte(template)
	}
	if err = f.s.DB.QueryRow(`INSERT INTO functions_triggers(project_id,environment,function_id,name,type,enabled,revision,input_template) VALUES($1,'development',$2,'native-schedule','schedule',true,1,$3) RETURNING id`, f.scope.Principal.ProjectID, f.scope.FunctionID, raw).Scan(&x.tid); err != nil {
		t.Fatal(err)
	}
	if _, err = f.s.DB.Exec(`WITH instant AS (SELECT clock_timestamp() AS at) INSERT INTO functions_schedules(project_id,environment,trigger_id,cron,timezone,overlap,misfire,revision,next_due_at) SELECT $1,'development',$2,extract(minute FROM at)::integer::text||' * * * *','UTC','queue','coalesce_latest',1,date_trunc('minute',at) FROM instant`, f.scope.Principal.ProjectID, x.tid); err != nil {
		t.Fatal(err)
	}
	return x
}
func (f *triggerFixture) updateConfig(t *testing.T) {
	t.Helper()
	body, _ := json.Marshal(f.config)
	env, _ := json.Marshal(f.config.EnvironmentVariables)
	limits, _ := json.Marshal(f.config.Limits)
	policy, _ := json.Marshal(f.config.InvocationPolicy)
	retry, _ := json.Marshal(f.config.RetryPolicy)
	if _, err := f.base.s.DB.Exec(`UPDATE functions_configurations SET environment_variables=$2,limits=$3,invocation_policy=$4,retry_policy=$5,content_hash=$6 WHERE id=$1`, f.base.configuration, env, limits, policy, retry, digest(body)); err != nil {
		t.Fatal(err)
	}
}
func (f *triggerFixture) tick() (bool, error) {
	return f.store.TickSchedule(context.Background(), f.base.scope.Principal.ProjectID, f.base.scope.FunctionID, f.tid)
}
func (f *triggerFixture) clean(t *testing.T) {
	t.Helper()
	var exact bool
	err := f.base.s.DB.QueryRow(`SELECT q.queued=0 AND q.storage_bytes=0 AND q.reserved_storage_bytes=0 AND NOT EXISTS(SELECT 1 FROM functions_executions WHERE project_id=q.project_id) AND NOT EXISTS(SELECT 1 FROM functions_objects WHERE project_id=q.project_id AND kind='input') AND NOT EXISTS(SELECT 1 FROM functions_deliveries WHERE project_id=q.project_id) FROM functions_quotas q WHERE q.project_id=$1`, f.base.scope.Principal.ProjectID).Scan(&exact)
	if err != nil || !exact {
		t.Fatal("logical admission leaked", exact, err)
	}
}

func TestNativeTriggerActualCipherLedgerAndDedicatedGraph(t *testing.T) {
	for _, value := range []string{`{"value":9007199254740993,"secret":"native-cipher-only"}`, `[1,true,null]`, `"literal ${NO_INTERPOLATION}"`, `null`, `false`, `123`, strings.Repeat("[", 32) + "0" + strings.Repeat("]", 32), ``} {
		t.Run(value, func(t *testing.T) {
			f := setupTrigger(t, value)
			ok, err := f.tick()
			if err != nil || !ok {
				t.Fatal("native tick", ok, err)
			}
			var object, executionID uuid.UUID
			var graph bool
			var used, held int64
			err = f.base.s.DB.QueryRow(`SELECT e.input_object_id,e.id,e.actor_type='trigger' AND e.actor_key_id IS NULL AND e.subject_id IS NULL AND e.state='queued' AND e.deployment_id=$2 AND j.kind='execution' AND j.state='queued' AND r.kind='execution' AND r.settled_at IS NULL AND d.state='admitted' AND d.attempts=1 AND q.queued=1,q.storage_bytes,q.reserved_storage_bytes FROM functions_deliveries d JOIN functions_executions e ON e.id=d.execution_id JOIN functions_jobs j ON j.execution_id=e.id JOIN functions_reservations r ON r.execution_id=e.id JOIN functions_quotas q ON q.project_id=e.project_id WHERE d.trigger_id=$1`, f.tid, f.base.deployment).Scan(&object, &executionID, &graph, &used, &held)
			if err != nil || !graph || held != 1310720 {
				t.Fatal("native graph", graph, used, held, err)
			}
			tx, err := f.base.s.DB.BeginTx(context.Background(), nil)
			if err != nil {
				t.Fatal(err)
			}
			defer tx.Rollback()
			sc := accounting.Scope{ProjectID: f.base.scope.Principal.ProjectID, Environment: "development"}
			charge, err := (accounting.Ledger{}).Inspect(context.Background(), tx, sc, object)
			if err != nil {
				t.Fatal(err)
			}
			raw, err := f.inputs.Objects.open(context.Background(), tx, objectSpec(sc, charge.Object), 256<<10)
			if err != nil {
				t.Fatal(err)
			}
			defer clear(raw)
			want := value
			if want == "" {
				want = "null"
			}
			canon, err := canonical([]byte(want))
			if err != nil || !bytes.Equal(raw, canon) || used != int64(len(canon)) {
				t.Fatal("actual input", string(raw), used, err)
			}
			clear(canon)
			if charge.Origin.String != "direct" || !charge.Reference.Valid {
				t.Fatal("known charge missing")
			}
			tx.Rollback()
			if ok, err = f.tick(); err != nil || ok {
				t.Fatal("occurrence replay", ok, err)
			}
			var count int
			if f.base.s.DB.QueryRow(`SELECT count(*) FROM functions_executions`).Scan(&count) != nil || count != 1 {
				t.Fatal("duplicate execution", count)
			}
		})
	}
}
func TestNativeTriggerMissingAndTypedNilQualificationsNeverPublish(t *testing.T) {
	for _, kind := range []string{"authority", "typed-authority", "inputs", "typed-inputs", "mac-policy", "mac-denied", "gateway-policy", "qualified-denied"} {
		t.Run(kind, func(t *testing.T) {
			f := setupTrigger(t, `{"private":true}`)
			switch kind {
			case "authority":
				f.engine.Authority = nil
			case "typed-authority":
				f.engine.Authority = (*triggerQualificationFixture)(nil)
			case "inputs":
				f.engine.Inputs = nil
			case "typed-inputs":
				f.engine.Inputs = (*TriggerInputs)(nil)
			case "mac-policy":
				f.inputs.MAC.policy = (*triggerMACPolicyFixture)(nil)
			case "mac-denied":
				f.mac.deny = true
			case "gateway-policy":
				f.base.policy.denied.Store(true)
			case "qualified-denied":
				f.qual.deny = true
			}
			if _, err := f.tick(); err == nil {
				t.Fatal("missing qualifier accepted")
			}
			f.clean(t)
		})
	}
}

type triggerGatewayHook struct {
	buildplane.Gateway
	op    string
	hook   func(context.Context, buildplane.ObjectSpec) error
	calls  atomic.Int64
	opened atomic.Int64
}

func (g *triggerGatewayHook) Put(ctx context.Context, s buildplane.ObjectSpec, r io.Reader) (buildplane.Signed, error) {
	g.calls.Add(1)
	if g.op == "put" {
		if err := g.hook(ctx, s); err != nil {
			return buildplane.Signed{}, err
		}
	}
	return g.Gateway.Put(ctx, s, r)
}
func (g *triggerGatewayHook) Open(ctx context.Context, s buildplane.ObjectSpec) (io.ReadCloser, buildplane.Signed, error) {
	g.calls.Add(1)
	g.opened.Add(1)
	if g.op == "open" {
		if err := g.hook(ctx, s); err != nil {
			return nil, buildplane.Signed{}, err
		}
	}
	return g.Gateway.Open(ctx, s)
}
func TestNativeTriggerCryptoCallbacksCannotMutateAuthorityOrAccounting(t *testing.T) {
	mutations := map[string]string{"quota": `UPDATE functions_quotas SET storage_bytes=storage_bytes+1 WHERE project_id=$1`, "configuration": `UPDATE functions_configurations SET environment_variables='{"ALTERED":"yes"}' WHERE project_id=$1`, "epoch": `UPDATE functions_functions SET policy_epoch=policy_epoch+1 WHERE project_id=$1`, "delivery": `UPDATE functions_deliveries SET payload_hash=repeat('e',64) WHERE project_id=$1`, "schedule": `UPDATE functions_schedules SET cron='0 0 * * *' WHERE project_id=$1`, "input-charge": `UPDATE functions_objects SET storage_key=storage_key||'-changed' WHERE project_id=$1 AND kind='input'`}
	for _, op := range []string{"put", "open"} {
		for name, sqlMutation := range mutations {
			t.Run(op+"/"+name, func(t *testing.T) {
				f := setupTrigger(t, `{"guard":"actual cipher"}`)
				g := &triggerGatewayHook{Gateway: f.inputs.Objects.Gateway, op: op}
				g.hook = func(ctx context.Context, s buildplane.ObjectSpec) error {
					a, ok := CurrentAccess(ctx)
					if !ok {
						return ErrUnavailable
					}
					_, err := a.Transaction.ExecContext(ctx, sqlMutation, s.ProjectID)
					return err
				}
				f.inputs.Objects.Gateway = g
				if op == "open" {
					// A new input is never read back in its creating transaction
					// (committed-only observer rule), so no open callback runs.
					if ok, err := f.tick(); err != nil || !ok || g.opened.Load() != 0 {
						t.Fatal("creating tick opened its new input", ok, err, g.opened.Load())
					}
					return
				}
				if _, err := f.tick(); err == nil {
					t.Fatal("mutating cipher callback accepted")
				}
				f.clean(t)
			})
		}
	}
}
func TestNativeTriggerPolicyCallbacksCannotCommitMutation(t *testing.T) {
	for _, boundary := range []string{"qualification", "MAC"} {
		for _, mutation := range []string{`UPDATE functions_quotas SET reserved_storage_bytes=reserved_storage_bytes+1 WHERE project_id=$1 AND $2::uuid IS NOT NULL`, `UPDATE functions_configurations SET environment_variables='{"CHANGED":"yes"}' WHERE project_id=$1 AND id=$2`} {
			t.Run(boundary+mutation[:20], func(t *testing.T) {
				f := setupTrigger(t, `true`)
				if boundary == "qualification" {
					f.qual.mutate = mutation
				} else {
					f.mac.mutate = mutation
				}
				if _, err := f.tick(); err == nil {
					t.Fatal("policy mutation accepted")
				}
				f.clean(t)
			})
		}
	}
	t.Run("detached-config", func(t *testing.T) {
		f := setupTrigger(t, `true`)
		f.qual.mutate = "detached"
		if _, err := f.tick(); err == nil {
			t.Fatal("detached mutation accepted")
		}
		f.clean(t)
	})
}
func TestNativeTriggerTryGlobalFenceAndStorageBudgetBeforeCipher(t *testing.T) {
	t.Run("global-try", func(t *testing.T) {
		f := setupTrigger(t, `true`)
		tx, err := f.base.s.DB.BeginTx(context.Background(), nil)
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback()
		if _, err = tx.Exec(`SELECT pg_advisory_xact_lock(1398097486,1793)`); err != nil {
			t.Fatal(err)
		}
		start := time.Now()
		if _, err = f.tick(); !errors.Is(err, execution.ErrRate) || time.Since(start) > time.Second {
			t.Fatal("blocking inverted fence", err, time.Since(start))
		}
		f.clean(t)
	})
	t.Run("storage-budget", func(t *testing.T) {
		f := setupTrigger(t, `true`)
		if _, err := f.base.s.DB.Exec(`UPDATE functions_quotas SET max_storage_bytes=1310719 WHERE project_id=$1`, f.base.scope.Principal.ProjectID); err != nil {
			t.Fatal(err)
		}
		if _, err := f.tick(); !errors.Is(err, execution.ErrQuota) {
			t.Fatal(err)
		}
		if f.mac.calls != 0 {
			t.Fatal("cipher MAC before capacity")
		}
		f.clean(t)
	})
}
func TestNativeTriggerDeadlineDuringActualCipherIOAndKeyRevocation(t *testing.T) {
	for _, reason := range []string{"deadline", "retained-key"} {
		t.Run(reason, func(t *testing.T) {
			f := setupTrigger(t, `{"actual":"cipher"}`)
			if reason == "deadline" {
				f.config.Limits.DeadlineSeconds = 1
				f.updateConfig(t)
			}
			g := &triggerGatewayHook{Gateway: f.inputs.Objects.Gateway, op: "put"}
			g.hook = func(context.Context, buildplane.ObjectSpec) error {
				if reason == "deadline" {
					time.Sleep(1200 * time.Millisecond)
				} else {
					f.mac.deny = true
				}
				return nil
			}
			f.inputs.Objects.Gateway = g
			if _, err := f.tick(); err == nil {
				t.Fatal("late expiry/revocation accepted")
			}
			f.clean(t)
		})
	}
}
func TestNativeTriggerConcurrentScheduleAndLiteralInputDedup(t *testing.T) {
	f := setupTrigger(t, `{"same":"literal"}`)
	var wg sync.WaitGroup
	var accepted atomic.Int64
	for n := 0; n < 4; n++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ok, err := f.tick()
			if err != nil {
				t.Error(err)
			}
			if ok {
				accepted.Add(1)
			}
		}()
	}
	wg.Wait()
	if accepted.Load() != 1 {
		t.Fatal("duplicate occurrence", accepted.Load())
	}
	// A second actual trigger may share tenant-identical encrypted input, but gets
	// its own trigger identity, durable occurrence, execution and full reservation.
	var second uuid.UUID
	if err := f.base.s.DB.QueryRow(`INSERT INTO functions_triggers(project_id,environment,function_id,name,type,enabled,revision,input_template) SELECT project_id,environment,function_id,'second-native','schedule',true,1,input_template FROM functions_triggers WHERE id=$1 RETURNING id`, f.tid).Scan(&second); err != nil {
		t.Fatal(err)
	}
	if _, err := f.base.s.DB.Exec(`WITH instant AS (SELECT clock_timestamp() AS at) INSERT INTO functions_schedules(project_id,environment,trigger_id,cron,timezone,overlap,misfire,revision,next_due_at) SELECT project_id,environment,$2,extract(minute FROM at)::integer::text||' * * * *',timezone,overlap,misfire,1,date_trunc('minute',at) FROM functions_schedules CROSS JOIN instant WHERE trigger_id=$1`, f.tid, second); err != nil {
		t.Fatal(err)
	}
	f.tid = second
	if ok, err := f.tick(); err != nil || !ok {
		t.Fatal("charged dedup", ok, err)
	}
	var valid bool
	if err := f.base.s.DB.QueryRow(`SELECT count(*)=1 AND (SELECT count(*) FROM functions_executions)=2 AND (SELECT reserved_storage_bytes=2621440 AND queued=2 FROM functions_quotas WHERE project_id=$1) FROM functions_objects WHERE project_id=$1 AND kind='input'`, f.base.scope.Principal.ProjectID).Scan(&valid); err != nil || !valid {
		t.Fatal("double input charge or missing reservation", valid, err)
	}
}
func TestNativeTriggerEventAndSignedHTTPRendererRemainUnavailable(t *testing.T) {
	for _, kind := range []string{"event", "signed_http"} {
		t.Run(kind, func(t *testing.T) {
			f := setupTrigger(t, `null`)
			if _, err := f.base.s.DB.Exec(`UPDATE functions_triggers SET type=$2,event_type=CASE WHEN $2='event' THEN 'database.document.created' ELSE NULL END WHERE id=$1`, f.tid, kind); err != nil {
				t.Fatal(err)
			}
			if _, err := f.tick(); err == nil {
				t.Fatal("unsupported producer rendered")
			}
			f.clean(t)
		})
	}
}
func TestNativeTriggerInputContainsNoPlaintextOnDisk(t *testing.T) {
	f := setupTrigger(t, `{"marker":"distinct-trigger-private-marker"}`)
	if _, err := f.tick(); err != nil {
		t.Fatal(err)
	}
	files := 0
	if err := filepath.WalkDir(f.base.root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		defer clear(raw)
		files++
		if bytes.Contains(raw, []byte("distinct-trigger-private-marker")) {
			t.Fatal("input plaintext present in actual private gateway files")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if files == 0 {
		t.Fatal("actual encrypted object missing")
	}
}

// This wrapper simulates corrupted producer metadata at the actual private
// native bridge, never an alternate admission implementation.
type triggerRequestMutation struct {
	next   triggers.Admission
	mutate func(*triggers.AdmissionRequest)
}

func (m triggerRequestMutation) Admit(ctx context.Context, tx *sql.Tx, r triggers.AdmissionRequest) (execution.Execution, error) {
	m.mutate(&r)
	return m.next.Admit(ctx, tx, r)
}
func TestNativeTriggerPinnedProducerMetadataAndCurrentScopeAreRechecked(t *testing.T) {
	changes := map[string]func(*triggers.AdmissionRequest){
		"project":     func(r *triggers.AdmissionRequest) { r.Trigger.ProjectID = uuid.New() },
		"function":    func(r *triggers.AdmissionRequest) { r.Trigger.FunctionID = uuid.New() },
		"environment": func(r *triggers.AdmissionRequest) { r.Trigger.Environment = "production" },
		"revision":    func(r *triggers.AdmissionRequest) { r.Trigger.Revision++ },
		"template":    func(r *triggers.AdmissionRequest) { r.Trigger.InputTemplate = json.RawMessage(`{"forged":true}`) },
		"delivery":    func(r *triggers.AdmissionRequest) { r.DeliveryID = uuid.New() },
		"event":       func(r *triggers.AdmissionRequest) { r.Event.EventID = uuid.New() },
		"depth":       func(r *triggers.AdmissionRequest) { r.Event.Depth = 1 },
		"occurrence":  func(r *triggers.AdmissionRequest) { next := r.ScheduledAt.Add(time.Minute); r.ScheduledAt = &next },
		"origin":      func(r *triggers.AdmissionRequest) { id := uuid.New(); r.Event.OriginExecutionID = &id },
	}
	for name, mutate := range changes {
		t.Run(name, func(t *testing.T) {
			f := setupTrigger(t, `null`)
			f.store.Admission = triggerRequestMutation{next: f.store.Admission, mutate: mutate}
			if _, err := f.tick(); err == nil {
				t.Fatal("forged native metadata accepted")
			}
			if f.mac.calls != 0 {
				t.Fatal("forged producer reached cipher policy")
			}
			f.clean(t)
		})
	}
	for _, mutation := range []string{`UPDATE functions_functions SET enabled=false,state='disabled' WHERE id=$1`, `UPDATE functions_configurations SET environment_variables='{"TAMPERED":"yes"}' WHERE function_id=$1`} {
		t.Run("current-scope"+mutation[:15], func(t *testing.T) {
			f := setupTrigger(t, `null`)
			if _, err := f.base.s.DB.Exec(mutation, f.base.scope.FunctionID); err != nil {
				t.Fatal(err)
			}
			if _, err := f.tick(); err == nil {
				t.Fatal("revoked/current corrupt scope accepted")
			}
			if f.mac.calls != 0 {
				t.Fatal("scope denial decrypted input")
			}
			f.clean(t)
		})
	}
}
func TestNativeTriggerUnusedCallerGrantDoesNotInventApplicationActor(t *testing.T) {
	f := setupTrigger(t, `null`)
	grant := management.Grant{Service: "database", Actions: []string{"database.document.get"}, Resources: []string{"database/collections/items/documents/id"}, Mode: "caller", MaxCalls: 5, Limits: management.GrantLimits{MaxBytes: 1024}}
	f.config.Grants = []management.Grant{grant}
	f.updateConfig(t)
	actions, _ := json.Marshal(grant.Actions)
	resources, _ := json.Marshal(grant.Resources)
	if _, err := f.base.s.DB.Exec(`INSERT INTO functions_grants(project_id,environment,configuration_id,service,actions,resources,mode,limits) VALUES($1,'development',$2,'database',$3,$4,'caller','{"max_calls":5,"max_bytes":1024}')`, f.base.scope.Principal.ProjectID, f.base.configuration, actions, resources); err != nil {
		t.Fatal(err)
	}
	if ok, err := f.tick(); err != nil || !ok {
		t.Fatal("compute-only literal trigger denied by unused caller grant", ok, err)
	}
	var exact bool
	if err := f.base.s.DB.QueryRow(`SELECT e.actor_type='trigger' AND e.actor_key_id IS NULL AND e.subject_id IS NULL AND g.mode='caller' FROM functions_executions e JOIN functions_deployments d ON d.id=e.deployment_id JOIN functions_grants g ON g.configuration_id=d.configuration_id`).Scan(&exact); err != nil || !exact {
		t.Fatal("caller identity/configuration fabricated", exact, err)
	}
	if err := security.Authorize("database.document.get", grant.Resources[0], "", "caller", 0, []security.Grant{{Service: grant.Service, Actions: grant.Actions, Resources: grant.Resources, Mode: grant.Mode, MaxCalls: grant.MaxCalls}}); !errors.Is(err, security.ErrActorRequired) {
		t.Fatal("caller privilege escalated", err)
	}
}
func TestNativeTriggerLiteralBoundsDenyBeforeCipher(t *testing.T) {
	for _, value := range []string{`"` + strings.Repeat("x", 256<<10) + `"`, strings.Repeat("[", 33) + "0" + strings.Repeat("]", 33)} {
		t.Run("bounded", func(t *testing.T) {
			f := setupTrigger(t, value)
			if _, err := f.tick(); err == nil {
				t.Fatal("unbounded template accepted")
			}
			if f.mac.calls != 0 {
				t.Fatal("bad template reached MAC policy")
			}
			f.clean(t)
		})
	}
}

func seedNativeTriggerSecret(t *testing.T, f *triggerFixture) uuid.UUID {
	t.Helper()
	sid, vid := uuid.New(), uuid.New()
	project := f.base.scope.Principal.ProjectID
	keys, err := management.NewDedicatedKeys("trigger-secret-test", bytes.Repeat([]byte{91}, 32), bytes.Repeat([]byte{92}, 32))
	if err != nil {
		t.Fatal(err)
	}
	cipher, wrapped, nonce, err := keys.Seal(context.Background(), security.SecretBinding{ProjectID: project, Environment: "development", SecretID: sid, Version: 1, KeyID: keys.KeyID()}, []byte("SYNTHETIC trigger reference value"))
	if err != nil {
		t.Fatal(err)
	}
	defer clear(cipher)
	defer clear(wrapped)
	defer clear(nonce)
	for _, step := range []struct {
		q    string
		args []any
	}{
		{`INSERT INTO functions_secrets(id,project_id,environment,name) VALUES($1,$2,'development','TRIGGER_SECRET')`, []any{sid, project}},
		{`INSERT INTO functions_secret_versions(id,project_id,environment,secret_id,number,ciphertext,wrapped_key,key_id,nonce) VALUES($1,$2,'development',$3,1,$4,$5,$6,$7)`, []any{vid, project, sid, cipher, wrapped, keys.KeyID(), nonce}},
		{`UPDATE functions_secrets SET active_version_id=$2 WHERE id=$1`, []any{sid, vid}},
		{`INSERT INTO functions_secret_refs(project_id,environment,configuration_id,secret_id,version_id,name) VALUES($1,'development',$2,$3,$4,'TRIGGER_SECRET')`, []any{project, f.base.configuration, sid, vid}},
	} {
		if _, err = f.base.s.DB.Exec(step.q, step.args...); err != nil {
			t.Fatal(err)
		}
	}
	f.config.Secrets = []management.SecretBinding{{Name: "TRIGGER_SECRET", SecretID: sid, VersionID: vid}}
	f.updateConfig(t)
	return vid
}
func TestNativeTriggerRetainedSecretReferenceAndEnvelopeCannotChangeDuringIO(t *testing.T) {
	t.Run("actual-compatible-encrypted-reference", func(t *testing.T) {
		f := setupTrigger(t, `null`)
		seedNativeTriggerSecret(t, f)
		if ok, err := f.tick(); err != nil || !ok {
			t.Fatal("compatible secret reference denied", ok, err)
		}
	})
	t.Run("already-revoked", func(t *testing.T) {
		f := setupTrigger(t, `null`)
		vid := seedNativeTriggerSecret(t, f)
		if _, err := f.base.s.DB.Exec(`UPDATE functions_secret_versions SET revoked=true WHERE id=$1`, vid); err != nil {
			t.Fatal(err)
		}
		if _, err := f.tick(); err == nil {
			t.Fatal("revoked reference accepted")
		}
		if f.mac.calls != 0 {
			t.Fatal("revoked secret reached cipher")
		}
		f.clean(t)
	})
	for _, op := range []string{"put", "open"} {
		for _, mutation := range []string{`revoked=true`, `ciphertext=set_byte(ciphertext,0,(get_byte(ciphertext,0)+1)%256)`, `nonce=set_byte(nonce,0,(get_byte(nonce,0)+1)%256)`, `wrapped_key=set_byte(wrapped_key,0,(get_byte(wrapped_key,0)+1)%256)`, `key_id=key_id||'-changed'`} {
			t.Run(op+"/"+mutation[:8], func(t *testing.T) {
				f := setupTrigger(t, `null`)
				vid := seedNativeTriggerSecret(t, f)
				g := &triggerGatewayHook{Gateway: f.inputs.Objects.Gateway, op: op}
				g.hook = func(ctx context.Context, s buildplane.ObjectSpec) error {
					a, ok := CurrentAccess(ctx)
					if !ok {
						return ErrUnavailable
					}
					_, err := a.Transaction.ExecContext(ctx, `UPDATE functions_secret_versions SET `+mutation+` WHERE id=$1`, vid)
					return err
				}
				f.inputs.Objects.Gateway = g
				if op == "open" {
					if ok, err := f.tick(); err != nil || !ok || g.opened.Load() != 0 {
						t.Fatal("creating tick opened its new input", ok, err, g.opened.Load())
					}
					return
				}
				if _, err := f.tick(); err == nil {
					t.Fatal("native secret envelope changed during input IO")
				}
				f.clean(t)
			})
		}
	}
}

func TestNativeTriggerLargeValidRetainedProofFitsSnapshotWithoutHexDuplication(t *testing.T) {
	f := setupTrigger(t, `null`)
	project := f.base.scope.Principal.ProjectID
	var build, source uuid.UUID
	if err := f.base.s.DB.QueryRow(`INSERT INTO functions_builds(project_id,environment,function_id,source_id,runtime_id,state,deadline_at) SELECT b.project_id,b.environment,b.function_id,b.source_id,b.runtime_id,'succeeded',clock_timestamp()+interval '1 hour' FROM functions_deployments d JOIN functions_versions v ON v.id=d.version_id JOIN functions_builds b ON b.id=v.build_id WHERE d.id=$1 RETURNING id,source_id`, f.base.deployment).Scan(&build, &source); err != nil {
		t.Fatal(err)
	}
	entry := []byte("// trusted synthetic fixture only; never executed\n")
	m := artifact.Manifest{Protocol: "superso.functions/1", ProjectID: project.String(), Environment: "development", FunctionID: f.base.scope.FunctionID.String(), SourceID: source.String(), BuildID: build.String(), RuntimeID: "custody-fixture", RuntimeImageDigest: strings.Repeat("0", 64), AdapterDigest: strings.Repeat("1", 64), OS: "linux", Arch: "arm64", EntryPoint: "handler.mjs", Files: []artifact.FileRecord{{Path: "handler.mjs", SHA256: digest(entry), SizeBytes: int64(len(entry))}}, SBOMSHA256: digest([]byte("synthetic SBOM")), ProvenanceSHA256: digest([]byte("synthetic provenance"))}
	initial, _ := json.Marshal(m)
	length := len(initial)
	for n := 0; n < artifact.MaxEntries-1; n++ {
		record := artifact.FileRecord{Path: "modules/" + strings.Repeat("<", 80) + fmt.Sprintf("/file%04d.mjs", n), SHA256: digest(nil), SizeBytes: 0}
		encoded, _ := json.Marshal(record)
		if length+len(encoded)+1 > artifact.MaxManifestBytes-1024 {
			break
		}
		m.Files = append(m.Files, record)
		length += len(encoded) + 1
	}
	raw, err := artifact.CanonicalManifest(m)
	if err != nil || len(raw) < artifact.MaxManifestBytes-2048 {
		t.Fatal("valid near-limit manifest", len(raw), err)
	}
	var archive bytes.Buffer
	writer := zip.NewWriter(&archive)
	for _, record := range m.Files {
		w, err := writer.Create(record.Path)
		if err != nil {
			t.Fatal(err)
		}
		var value []byte
		if record.Path == "handler.mjs" {
			value = entry
		}
		if _, err = w.Write(value); err != nil {
			t.Fatal(err)
		}
	}
	if err = writer.Close(); err != nil {
		t.Fatal(err)
	}
	parsed, err := artifact.ValidateZIP(archive.Bytes())
	if err != nil {
		t.Fatal("healthy static archive", err)
	}
	if err = artifact.VerifyFiles(m, parsed); err != nil {
		t.Fatal(err)
	}
	pub, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	const keyID = "trigger-large-proof-test"
	signature, err := artifact.Sign(raw, digest(archive.Bytes()), keyID, key)
	if err != nil || artifact.Verify(raw, digest(archive.Bytes()), keyID, signature, pub) != nil {
		t.Fatal("real retained signature", err)
	}
	object := uuid.New()
	manifestSHA := digest(raw)
	objectKey := keyID
	ctx := context.Background()
	tx, err := f.base.s.DB.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	ledger := accounting.Ledger{}
	sc := accounting.Scope{ProjectID: project, Environment: "development"}
	obj := accounting.Object{ID: object, Kind: "artifact", SHA256: digest(archive.Bytes()), StorageKey: strings.Join([]string{"private", project.String(), "development", "artifact", digest(archive.Bytes()), object.String()}, "/"), SizeBytes: int64(archive.Len()), State: "verified", ManifestSHA256: &manifestSHA, SigningKeyID: &objectKey}
	if err = ledger.InsertUncharged(ctx, tx, sc, obj); err != nil {
		t.Fatal(err)
	}
	hold, err := ledger.ReserveDirect(ctx, tx, sc, obj.SizeBytes)
	if err != nil {
		t.Fatal(err)
	}
	if err = f.inputs.Objects.put(ctx, tx, objectSpec(sc, obj), archive.Bytes()); err != nil {
		t.Fatal(err)
	}
	if err = ledger.ChargeDirect(ctx, tx, hold, object); err != nil {
		t.Fatal(err)
	}
	var version uuid.UUID
	if err = tx.QueryRow(`INSERT INTO functions_versions(project_id,environment,function_id,build_id,runtime_id,object_id,number,manifest,signed_manifest,manifest_key_id,manifest_signature) SELECT $1,'development',$2,$3,runtime_id,$4,2,convert_from($5::bytea,'UTF8')::jsonb,$5,$6,$7 FROM functions_builds WHERE id=$3 RETURNING id`, project, f.base.scope.FunctionID, build, object, raw, keyID, signature).Scan(&version); err != nil {
		t.Fatal(err)
	}
	var deployment uuid.UUID
	if err = tx.QueryRow(`INSERT INTO functions_deployments(project_id,environment,function_id,version_id,configuration_id,state,activation_generation) SELECT project_id,environment,function_id,$2,configuration_id,'active',2 FROM functions_deployments WHERE id=$1 RETURNING id`, f.base.deployment, version).Scan(&deployment); err != nil {
		t.Fatal(err)
	}
	if _, err = tx.Exec(`UPDATE functions_deployments SET state='superseded' WHERE id=$1`, f.base.deployment); err != nil {
		t.Fatal(err)
	}
	if _, err = tx.Exec(`UPDATE functions_functions SET active_deployment_id=$2,generation=2 WHERE id=$1`, f.base.scope.FunctionID, deployment); err != nil {
		t.Fatal(err)
	}
	if err = tx.Commit(); err != nil {
		t.Fatal(err)
	}
	f.base.deployment = deployment
	var oldRepresentationTooLarge bool
	if err = f.base.s.DB.QueryRow(`SELECT octet_length(to_jsonb(v)::text)>2097152 AND octet_length(signed_manifest)>1046528 FROM functions_versions v WHERE id=$1`, version).Scan(&oldRepresentationTooLarge); err != nil || !oldRepresentationTooLarge {
		t.Fatal("fixture did not reproduce duplicated proof bound", oldRepresentationTooLarge, err)
	}
	if ok, err := f.tick(); err != nil || !ok {
		t.Fatal("healthy retained proof blocked by snapshot representation", ok, err)
	}
}
