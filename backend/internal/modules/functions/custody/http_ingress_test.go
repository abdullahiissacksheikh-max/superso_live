package custody

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"github.com/google/uuid"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"superso.io/core/internal/modules/functions/execution"
	h "superso.io/core/internal/modules/functions/httpingress"
	"superso.io/core/internal/modules/functions/management"
	"superso.io/core/internal/modules/functions/security"
	"superso.io/core/internal/modules/functions/triggerauthority"
	w "superso.io/core/internal/modules/functions/workerengine"
	"superso.io/core/internal/modules/functions/workerlogs"
	"superso.io/core/internal/modules/functions/workersecrets"
	"sync/atomic"
	"testing"
	"time"
)

type testHTTPPolicy struct {
	db      *sql.DB
	deny    bool
	corrupt bool
}

func (p *testHTTPPolicy) Database() *sql.DB { return p.db }
func (p *testHTTPPolicy) QualifyHTTP(ctx context.Context, tx *sql.Tx, proof execution.HTTPProof, a execution.DeploymentAuthority, replay bool) error {
	if p.deny || a.DeploymentID != proof.DeploymentID || a.ConfigurationID != proof.ConfigurationID || a.DeadlineAt != proof.Deadline {
		return ErrUnavailable
	}
	if p.corrupt && proof.MAC != "" && !replay {
		_, e := tx.ExecContext(ctx, "UPDATE functions_triggers SET revision=revision+1 WHERE id=$1", proof.Scope.TriggerID)
		return e
	}
	return nil
}
func TestHTTPNativeAdmissionAndReplay(t *testing.T) {
	artifact, ver, _ := assignmentKnownVersion(t)
	db := artifact.s.DB
	applyTriggerProofFixture(t, db)
	config := assignmentConfig(t, artifact)
	var dep uuid.UUID
	if e := db.QueryRow("INSERT INTO functions_deployments(project_id,environment,function_id,version_id,configuration_id,state,activation_generation) VALUES($1,'development',$2,$3,$4,'active',2) RETURNING id", artifact.scope.Principal.ProjectID, artifact.scope.FunctionID, ver, config).Scan(&dep); e != nil {
		t.Fatal(e)
	}
	if _, e := db.Exec("UPDATE functions_functions SET active_deployment_id=$2,generation=2 WHERE id=$1", artifact.scope.FunctionID, dep); e != nil {
		t.Fatal(e)
	}
	x := &triggerFixture{base: artifact.fixture, config: assignmentBaseConfiguration()}
	x.base.configuration = config
	b, e := os.ReadFile("../migrations/012_http_admission_proof.sql")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = db.Exec(string(b)); e != nil {
		t.Fatal(e)
	}
	x.config.Grants = []management.Grant{{Service: "ai", Actions: []string{"ai.chat"}, Resources: []string{"ai/chat"}, Mode: "service", MaxCalls: 100, Limits: management.GrantLimits{MaxBytes: 4096}}}
	if _, err := db.Exec(`INSERT INTO functions_grants(project_id,environment,configuration_id,service,actions,resources,mode,limits) VALUES($1,'development',$2,'ai','["ai.chat"]','["ai/chat"]','service','{"max_calls":100,"max_bytes":4096}')`, x.base.scope.Principal.ProjectID, config); err != nil {
		t.Fatal(err)
	}
	guestVersion := seedNativeTriggerSecret(t, x)
	project := x.base.scope.Principal.ProjectID
	signingSecret, version := uuid.New(), uuid.New()
	keys, err := management.NewDedicatedKeys("http-auth-fixture", bytes.Repeat([]byte{91}, 32), bytes.Repeat([]byte{51}, 32))
	if err != nil {
		t.Fatal(err)
	}
	signingBody := bytes.Repeat([]byte{33}, 48)
	cipher, wrapped, nonce, err := keys.Seal(context.Background(), security.SecretBinding{ProjectID: project, Environment: "development", SecretID: signingSecret, Version: 1, KeyID: keys.KeyID()}, signingBody)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec("INSERT INTO functions_secrets(id,project_id,environment,name) VALUES($1,$2,'development','HTTP_SIGNATURE')", signingSecret, project); err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec("INSERT INTO functions_secret_versions(id,project_id,environment,secret_id,number,ciphertext,wrapped_key,key_id,nonce) VALUES($1,$2,'development',$3,1,$4,$5,$6,$7)", version, project, signingSecret, cipher, wrapped, keys.KeyID(), nonce); err != nil {
		t.Fatal(err)
	}
	f := &httpAuthFixture{db: db, plain: signingBody, body: []byte(`{"event_type":"test","data":{"n":1}}`)}
	if e = db.QueryRow(`INSERT INTO functions_triggers(project_id,environment,function_id,name,type,enabled,revision,http_secret_version_id)VALUES($1,'development',$2,'httpauth','signed_http',true,2,$3)RETURNING id`, x.base.scope.Principal.ProjectID, x.base.scope.FunctionID, version).Scan(&f.trigger); e != nil {
		t.Fatal(e)
	}
	provider := &httpAuthProvider{db: db, key: bytes.Repeat([]byte{91}, 32)}
	f.auth, e = NewHTTPAuth(db, provider, provider)
	if e != nil {
		t.Fatal(e)
	}
	f.sign(t, 0)
	f.headers.Set("Content-Type", "application/json")
	policy := &testHTTPPolicy{db: db}
	s, e := NewHTTPIngress(f.auth, artifact.s.Objects, policy, "http-input", map[string][]byte{"http-input": bytes.Repeat([]byte{71}, 32)})
	if e != nil {
		t.Fatal(e)
	}
	budget, e := h.NewBodyBudget(1, h.MaxEventEnvelopeBytes+1)
	if e != nil {
		t.Fatal(e)
	}
	run := func() error {
		wait, err := s.Admit(context.Background(), budget, 20, f.trigger, f.headers, bytes.NewReader(f.body))
		if wait != 0 {
			t.Fatal("unexpected rate")
		}
		return err
	}
	count := func(want int) {
		var n int
		for _, q := range []string{"SELECT count(*) FROM functions_deliveries", "SELECT count(*) FROM functions_executions", "SELECT count(*) FROM functions_jobs WHERE kind='execution'", "SELECT count(*) FROM functions_reservations WHERE kind='execution'", "SELECT count(*) FROM functions_objects WHERE kind='input' AND storage_charge_state='charged'", "SELECT count(*) FROM functions_audit WHERE action='trigger.http.admit'"} {
			if e := db.QueryRow(q).Scan(&n); e != nil || n != want {
				t.Fatalf("%s count %v want %v %v", q, n, want, e)
			}
		}
	}
	policy.deny = true
	if run() == nil {
		t.Fatal("missing producer")
	}
	count(0)
	policy.deny = false
	policy.corrupt = true
	if run() == nil {
		t.Fatal("late drift")
	}
	count(0)
	policy.corrupt = false
	dir, err := os.MkdirTemp("/tmp", "h01-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	transport := h.Transport{Socket: filepath.Join(dir, "native.sock"), Connections: 2, Slots: 1, Attempts: 20, MaxBytes: h.MaxEventEnvelopeBytes + 1}
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	var revoked atomic.Bool
	control := func(context.Context) error {
		if revoked.Load() {
			return ErrUnavailable
		}
		return nil
	}
	// Lose the very first acknowledgement after the database commit and
	// before response delivery. Recreate both transport and admission service.
	func() {
		first, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		committed := make(chan error, 1)
		release := make(chan struct{})
		stopped, err := transport.Start(first, control, func(c context.Context, b *h.BodyBudget, n int, id uuid.UUID, headers http.Header, body io.Reader) (time.Duration, error) {
			wait, e := s.Admit(c, b, n, id, headers, body)
			committed <- e
			select {
			case <-release:
			case <-first.Done():
			}
			return wait, e
		})
		if err != nil {
			t.Fatal(err)
		}
		conn, err := net.DialTimeout("unix", transport.Socket, 2*time.Second)
		if err != nil {
			t.Fatal(err)
		}
		defer conn.Close()
		req, err := http.NewRequest("POST", "http://private/v1/functions/triggers/"+f.trigger.String()+"/events", bytes.NewReader(f.body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header = f.headers.Clone()
		if req.Write(conn) != nil {
			t.Fatal("first signed delivery")
		}
		select {
		case e := <-committed:
			if e != nil {
				t.Fatal("first admission", e)
			}
		case <-first.Done():
			t.Fatal("no admission witness")
		}
		count(1)
		if conn.Close() != nil || first.Err() != nil {
			t.Fatal("client close")
		}
		close(release)
		cancel()
		select {
		case e := <-stopped:
			if e != nil {
				t.Fatal("first drain", e)
			}
		case <-time.After(5 * time.Second):
			t.Fatal("first drain timeout")
		}
	}()
	f.auth, e = NewHTTPAuth(db, provider, provider)
	if e != nil {
		t.Fatal(e)
	}
	s, e = NewHTTPIngress(f.auth, artifact.s.Objects, policy, "http-input", map[string][]byte{"http-input": bytes.Repeat([]byte{71}, 32)})
	if e != nil {
		t.Fatal(e)
	}
	done, err := transport.Start(ctx, control, s.Admit)
	if err != nil {
		t.Fatal(err)
	}
	client := &http.Client{Timeout: 5 * time.Second, Transport: &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		return new(net.Dialer).DialContext(ctx, "unix", transport.Socket)
	}}}
	send := func(content string, body []byte, want int) {
		req, err := http.NewRequest("POST", "http://private/v1/functions/triggers/"+f.trigger.String()+"/events", bytes.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header = f.headers.Clone()
		req.Header.Set("Content-Type", content)
		resp, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		raw, err := io.ReadAll(resp.Body)
		if err != nil || resp.StatusCode != want || resp.Header.Get("Cache-Control") != "no-store" || want == 202 && string(raw) != `{"success":true,"data":{"accepted":true}}` {
			t.Fatal("response", resp.StatusCode, err)
		}
	}
	send("text/plain", f.body, 415)
	send("application/json", make([]byte, h.MaxEventEnvelopeBytes+1), 413)
	send("application/json", f.body, 202)
	send("application/json", f.body, 202)
	stop()
	if e := <-done; e != nil {
		t.Fatal(e)
	}
	if _, e := os.Lstat(transport.Socket); !os.IsNotExist(e) {
		t.Fatal("listener leaked")
	}
	count(1)
	if e = run(); e != nil {
		t.Fatal("replay", e)
	}
	count(1)
	policy.deny = true
	if run() == nil {
		t.Fatal("replay despite withdrawal")
	}
	policy.deny = false
	original := f.body
	f.body = append([]byte(" "), original...)
	if !errors.Is(run(), h.ErrUnauthenticated) {
		t.Fatal("signature")
	}
	m := hmac.New(sha256.New, f.plain)
	m.Write([]byte(f.headers.Get("X-Superso-Timestamp") + "." + f.headers.Get("X-Superso-Event-Id") + "."))
	m.Write(f.body)
	f.headers.Set("X-Superso-Signature", hex.EncodeToString(m.Sum(nil)))
	if !errors.Is(run(), ErrHTTPConflict) {
		t.Fatal("raw conflict")
	}
	ctx, stopAgain := context.WithCancel(context.Background())
	defer stopAgain()
	done, err = transport.Start(ctx, control, s.Admit)
	if err != nil {
		t.Fatal(err)
	}
	send("application/json", f.body, 409)
	revoked.Store(true)
	_, _ = client.Post("http://private/v1/functions/triggers/"+f.trigger.String()+"/events", "application/json", nil)
	select {
	case e := <-done:
		if e == nil {
			t.Fatal("authority loss")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("authority listener remained up")
	}
	if _, e := os.Lstat(transport.Socket); !os.IsNotExist(e) {
		t.Fatal("listener leaked")
	}
	for _, q := range []string{"UPDATE functions_deliveries SET http_admission_proof='{}'", "UPDATE functions_executions SET deadline_at=deadline_at+interval '1 hour'", "DELETE FROM functions_deliveries"} {
		if _, e = db.Exec(q); e == nil {
			t.Fatalf("guard %s", q)
		}
	}
	count(1)

	resolver, err := NewAssignments(db, artifact.s.Objects, artifact.closure.Buildplane.ArtifactKeys, &assignmentKeyPolicyFixture{})
	if err != nil {
		t.Fatal(err)
	}
	engine := artifact.closure.Engine
	engine.Assignments = resolver
	engine.PoolSlots = map[string]int{"build": 2, "execution": 2}
	engine.TriggerVerifier = &TriggerJobs{DB: db, HTTP: s}
	var worker uuid.UUID
	if e = db.QueryRow("INSERT INTO functions_workers(pool,certificate_fingerprint,capabilities) VALUES('execution',repeat('9',64),'{}') RETURNING id").Scan(&worker); e != nil {
		t.Fatal(e)
	}
	peer := w.Peer{ID: worker, Pool: "execution", CertificateFingerprint: strings.Repeat("9", 64)}
	lease, err := engine.Claim(context.Background(), peer, w.ClaimRequest{Pool: "execution", ClaimRequestID: uuid.New(), RuntimeIDs: []string{"custody-fixture"}})
	if err != nil || lease == nil {
		t.Fatal("claim", err)
	}
	get := func() (w.Assignment, error) {
		return engine.Assignment(context.Background(), peer, lease.JobID, artifactLeaseProof(lease))
	}
	verifier := engine.TriggerVerifier
	engine.TriggerVerifier = nil
	if out, e := get(); e == nil || len(out.Input) != 0 {
		t.Fatal("missing verifier after original claim")
	}
	engine.TriggerVerifier = verifier
	out, err := get()
	if err != nil || string(out.Input) != `{"data":{"n":1},"event_type":"test"}` || out.Context.SubjectID != nil {
		t.Fatal("signed event assignment", err)
	}
	secretCheck := &testHTTPSecretAuthority{}
	vault := &workersecrets.Store{Engine: engine, DB: db, Keys: secretCheck, Authority: secretCheck}
	resolve := func() (workersecrets.Material, error) {
		return vault.Resolve(context.Background(), peer, lease.JobID, artifactLeaseProof(lease))
	}
	mtl, err := resolve()
	if err != nil || len(mtl.Bindings) != 1 || mtl.Bindings[0].VersionID != guestVersion || !bytes.Equal(mtl.Bindings[0].Value, []byte("SYNTHETIC trigger reference value")) {
		t.Fatal("guest binding", err)
	}
	mtl.Destroy()
	var saved context.Context
	var native *sql.Tx
	var originalJob w.Job
	if e := engine.WithObjectAuthority(context.Background(), peer, lease.JobID, artifactLeaseProof(lease), func(ctx context.Context, tx *sql.Tx, j w.Job, l w.Lease) error {
		saved, native, originalJob = ctx, tx, j
		if !w.TriggerAuthorized(ctx, tx, j) || w.TriggerAuthorized(ctx, new(sql.Tx), j) {
			t.Fatal("authority binding")
		}
		j.ID = uuid.New()
		if w.TriggerAuthorized(ctx, tx, j) {
			t.Fatal("different job")
		}
		return nil
	}); e != nil {
		t.Fatal(e)
	}
	if w.TriggerAuthorized(saved, native, originalJob) {
		t.Fatal("expired authority")
	}
	verifyHTTPBroker(t, engine, artifact.s.Objects, peer, lease, policy)
	secretCheck.deny = true
	if mtl, e := resolve(); e == nil || len(mtl.Bindings) != 0 {
		t.Fatal("missing W11 authority")
	}
	secretCheck.deny = false
	if _, err = db.Exec("INSERT INTO functions_triggers(project_id,environment,function_id,name,type,enabled,revision,http_secret_version_id) VALUES($1,'development',$2,'collision','signed_http',true,1,$3)", project, x.base.scope.FunctionID, guestVersion); err != nil {
		t.Fatal(err)
	}
	if mtl, e := resolve(); e == nil || len(mtl.Bindings) != 0 {
		t.Fatal("signing secret released")
	}
	policy.deny = true
	if out, e := get(); e == nil || len(out.Input) != 0 {
		t.Fatal("revoked producer")
	}
	policy.deny = false
	if _, e = db.Exec("UPDATE functions_secret_versions SET revoked=true WHERE id=$1", version); e != nil {
		t.Fatal(e)
	}
	if out, e := get(); e == nil || len(out.Input) != 0 {
		t.Fatal("revoked secret")
	}
}

func TestScheduleJobNativeProducerGate(t *testing.T) {
	f, _, proof := admittedTriggerProof(t)
	db := f.base.s.DB
	producer := &proofProducerFixture{}
	verifier := &TriggerJobs{DB: db, Schedules: &triggerauthority.Checker{Producer: producer, Inputs: f.inputs}}
	j := w.Job{ActorType: "trigger", Kind: "execution", FunctionID: proof.FunctionID, ProjectID: proof.ProjectID, Environment: proof.Environment, ResourceID: proof.ExecutionID, ExecutionID: &proof.ExecutionID, DeploymentID: &proof.DeploymentID, ConfigurationID: &proof.ConfigurationID, DeadlineAt: proof.DeadlineAt, PolicyEpoch: proof.PolicyEpoch}
	if e := db.QueryRow("SELECT id FROM functions_jobs WHERE execution_id=$1", proof.ExecutionID).Scan(&j.ID); e != nil {
		t.Fatal(e)
	}
	tx, e := db.Begin()
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback()
	if e = verifier.AuthorizeJob(context.Background(), tx, j); e != nil {
		t.Fatal(e)
	}
	producer.deny = true
	if e = verifier.AuthorizeJob(context.Background(), tx, j); e == nil {
		t.Fatal("revoked schedule producer")
	}
}

type testHTTPSecretAuthority struct{ deny bool }

func (a *testHTTPSecretAuthority) Validate(ctx context.Context, tx *sql.Tx, s workerlogs.Scope) (string, error) {
	if a.deny || !w.TriggerAuthorized(ctx, tx, s.Job) {
		return "", ErrUnavailable
	}
	return strings.Repeat("3", 64), nil
}
func (a *testHTTPSecretAuthority) Retained(_ context.Context, id string) ([]byte, error) {
	if id != "trigger-secret-test" {
		return nil, ErrUnavailable
	}
	return bytes.Repeat([]byte{91}, 32), nil
}
