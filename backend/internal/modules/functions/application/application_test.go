package application_test

import (
	"bytes"
	"compress/gzip"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"io"
	"net/http/httptest"
	"strings"
	"superso.io/core/internal/database"
	coremigrations "superso.io/core/internal/migrations"
	adminmigrations "superso.io/core/internal/modules/admin/migrations"
	apikeymigrations "superso.io/core/internal/modules/apikey/migrations"
	"superso.io/core/internal/modules/functions/accounting"
	"superso.io/core/internal/modules/functions/application"
	"superso.io/core/internal/modules/functions/execution"
	functionsmigrations "superso.io/core/internal/modules/functions/migrations"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	projectmigrations "superso.io/core/internal/modules/project/migrations"
	"testing"
	"time"
)

// These trusted fixture hooks qualify static test metadata only. They do not
// prove actual JWT subjects, encrypted input, signed artifacts or real runtimes.
type fixtureAuthority struct {
	deny  bool
	delay time.Duration
}

func (a *fixtureAuthority) Authorize(_ context.Context, _ *sql.Tx, p execution.Principal, _ string) error {
	if a.deny || p.SubjectID == "unverified" {
		return errors.New("fixture subject denied")
	}
	return nil
}
func (a *fixtureAuthority) Qualify(_ context.Context, _ *sql.Tx, _ execution.Principal, d execution.DeploymentAuthority) error {
	if a.delay > 0 {
		time.Sleep(a.delay)
	}
	if a.deny || d.RuntimeKey != "execution-fixture" || d.Configuration.Limits.MemoryMiB != 256 || d.Configuration.Grants == nil || d.Configuration.Secrets == nil {
		return errors.New("fixture qualification denied")
	}
	return nil
}

type fixtureInputs struct{ deny bool }

func (i *fixtureInputs) VerifyInput(context.Context, *sql.Tx, execution.Principal, uuid.UUID) (execution.VerifiedInput, error) {
	if i.deny {
		return execution.VerifiedInput{}, errors.New("fixture custody unavailable")
	}
	return execution.VerifiedInput{RequestFingerprint: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", PlaintextBytes: 2}, nil
}

type fixture struct {
	db                                   *database.DB
	store                                execution.Store
	p                                    execution.Principal
	function, input, deployment, runtime uuid.UUID
	authority                            *fixtureAuthority
	inputs                               *fixtureInputs
}

func setup(t *testing.T) fixture {
	t.Helper()
	db, _ := testutil.New(t)
	ctx := context.Background()
	for _, all := range [][]coremigrations.Migration{adminmigrations.All, projectmigrations.All, apikeymigrations.All, functionsmigrations.All} {
		if e := coremigrations.NewRunner(db).Run(ctx, all); e != nil {
			t.Fatal(e)
		}
	}
	id := func(q string, args ...any) uuid.UUID {
		t.Helper()
		var id uuid.UUID
		if e := db.QueryRow(q, args...).Scan(&id); e != nil {
			t.Fatal(e)
		}
		return id
	}
	owner := id(`INSERT INTO admins(username,email,password_hash,full_name) VALUES('execution','execution@example.invalid','fixture','Fixture') RETURNING id`)
	project := id(`INSERT INTO projects(developer_id,name,slug) VALUES($1,'Fixture','fixture') RETURNING id`, owner)
	key := id(`INSERT INTO api_keys(project_id,name,created_by,key_prefix,key_hash,permissions) VALUES($1,'Fixture',$2,'fixture','fixture-hash','["write","functions:invoke","functions:read-execution"]') RETURNING id`, project, owner)
	runtime := id(`INSERT INTO functions_runtimes(runtime_key,language,toolchain_version,image_digest,adapter_digest,os,arch,protocol,capabilities,status,family) VALUES('execution-fixture','javascript','fixture',repeat('0',64),repeat('1',64),'linux','arm64','superso.functions/1','{}','qualified','node') RETURNING id`)
	function := id(`INSERT INTO functions_functions(project_id,environment,name,runtime_id,state) VALUES($1,'development','fixture',$2,'draft') RETURNING id`, project, runtime)
	object := id(`INSERT INTO functions_objects(project_id,environment,kind,storage_key,sha256,size_bytes,state) VALUES($1,'development','artifact','fixture-artifact',repeat('2',64),0,'verified') RETURNING id`, project)
	source := id(`INSERT INTO functions_sources(project_id,environment,function_id,object_id,manifest,state) VALUES($1,'development',$2,$3,'{}','validated') RETURNING id`, project, function, object)
	build := id(`INSERT INTO functions_builds(project_id,environment,function_id,source_id,runtime_id,state,deadline_at) VALUES($1,'development',$2,$3,$4,'succeeded',now()+interval '1 hour') RETURNING id`, project, function, source, runtime)
	version := id(`INSERT INTO functions_versions(project_id,environment,function_id,build_id,runtime_id,object_id,number,manifest) VALUES($1,'development',$2,$3,$4,$5,1,'{}') RETURNING id`, project, function, build, runtime, object)
	config := id(`INSERT INTO functions_configurations(project_id,environment,function_id,revision,environment_variables,limits,invocation_policy,content_hash) VALUES($1,'development',$2,1,'{}','{"memory_mib":256,"cpu_millis":500,"deadline_seconds":30,"tmp_mib":64}','{"mode":"authenticated","allowed_key_ids":[],"max_per_minute":60}',repeat('3',64)) RETURNING id`, project, function)
	deployment := id(`INSERT INTO functions_deployments(project_id,environment,function_id,version_id,configuration_id,state,activation_generation) VALUES($1,'development',$2,$3,$4,'active',1) RETURNING id`, project, function, version, config)
	if _, e := db.Exec(`UPDATE functions_functions SET state='enabled',enabled=true,active_deployment_id=$2,generation=1 WHERE id=$1`, function, deployment); e != nil {
		t.Fatal(e)
	}
	input := id(`INSERT INTO functions_objects(project_id,environment,kind,storage_key,sha256,size_bytes,state,storage_charge_state,storage_charged_bytes) VALUES($1,'development','input','fixture-input',repeat('4',64),2,'verified','uncharged',0) RETURNING id`, project)
	if _, e := db.Exec(`INSERT INTO functions_quotas(project_id,environment,revision,max_concurrency,max_queue,max_storage_bytes,policy) VALUES($1,'development',1,2,100,1073741824,'{}')`, project); e != nil {
		t.Fatal(e)
	}
	// Real native ledger transition for the synthetic object's retained bytes.
	// This fixture does not qualify encryption or physical custody.
	tx, e := db.BeginTx(ctx, nil)
	if e != nil {
		t.Fatal(e)
	}
	l := accounting.Ledger{}
	hold, e := l.ReserveDirect(ctx, tx, accounting.Scope{ProjectID: project, Environment: "development"}, 2)
	if e != nil {
		tx.Rollback()
		t.Fatal(e)
	}
	if e = l.ChargeDirect(ctx, tx, hold, input); e != nil {
		tx.Rollback()
		t.Fatal(e)
	}
	if e = tx.Commit(); e != nil {
		t.Fatal(e)
	}
	// Explicit native zero-byte charge for SIMULATED artifact metadata only.
	if _, e := db.Exec(`UPDATE functions_objects SET storage_charge_state='uncharged',storage_charged_bytes=0 WHERE id=$1`, object); e != nil {
		t.Fatal(e)
	}
	artifactTx, e := db.BeginTx(ctx, nil)
	if e != nil {
		t.Fatal(e)
	}
	artifactLedger := accounting.Ledger{}
	artifactHold, e := artifactLedger.ReserveDirect(ctx, artifactTx, accounting.Scope{ProjectID: project, Environment: "development"}, 0)
	if e == nil {
		e = artifactLedger.ChargeDirect(ctx, artifactTx, artifactHold, object)
	}
	if e != nil {
		artifactTx.Rollback()
		t.Fatal(e)
	}
	if e = artifactTx.Commit(); e != nil {
		t.Fatal(e)
	}
	authority := &fixtureAuthority{}
	inputs := &fixtureInputs{}
	return fixture{db: db, p: execution.Principal{ProjectID: project, KeyID: key, Environment: "development", SubjectID: "alice"}, store: execution.Store{DB: db.DB, Authority: authority, Inputs: inputs, InputPublisher: &fixtureCustody{db: db.DB}}, function: function, input: input, deployment: deployment, runtime: runtime, authority: authority, inputs: inputs}
}
func (f fixture) request() execution.Admission {
	return execution.Admission{FunctionID: f.function, InputObjectID: f.input, IdempotencyKey: uuid.New(), Mode: "async"}
}

type fixtureActors struct{ p execution.Principal }

func (a fixtureActors) Resolve(c *fiber.Ctx, _ string) (execution.Principal, error) {
	p := a.p
	if s := c.Get("X-Test-Subject"); s != "" {
		p.SubjectID = s
	}
	return p, nil
}

type fixtureCustody struct {
	db                    *sql.DB
	active                string
	fail, failAfterCharge bool
	last                  []byte
	object                uuid.UUID
	calls                 int
}

func (i *fixtureCustody) PutInput(_ context.Context, _ execution.Principal, _ uuid.UUID, _ uuid.UUID, input json.RawMessage) (uuid.UUID, error) {
	i.calls++
	if !json.Valid(input) {
		return uuid.Nil, errors.New("fixture invalid")
	}
	return i.object, nil
}

type fixtureResults struct {
	calls             int
	expired, mismatch bool
	output            json.RawMessage
	operations        []string
}

func (r *fixtureResults) Read(_ context.Context, _ execution.Principal, e execution.Execution, operation string) (application.Result, error) {
	r.calls++
	r.operations = append(r.operations, operation)
	if r.expired {
		return application.Result{}, application.ErrExpired
	}
	result := application.Result{ExecutionID: e.ID, State: e.State, ExpiresAt: time.Now().Add(time.Hour)}
	if r.mismatch {
		result.ExecutionID = uuid.New()
	}
	if e.State == "succeeded" {
		result.Output = r.output
	} else {
		result.Error = &application.ResultError{Code: "USER_ERROR", Message: "Fixture failure"}
	}
	return result, nil
}

type fixtureWaiter struct {
	db        *database.DB
	state     string
	seenBound bool
}

func (w *fixtureWaiter) Wait(ctx context.Context, _ execution.Principal, id uuid.UUID) error {
	deadline, ok := ctx.Deadline()
	w.seenBound = ok && time.Until(deadline) <= 20*time.Second && time.Until(deadline) > 0
	if w.state == "" {
		return application.ErrPending
	}
	_, err := w.db.ExecContext(ctx, `UPDATE functions_executions SET state=$2,terminal_at=clock_timestamp(),updated_at=clock_timestamp() WHERE id=$1`, id, w.state)
	return err
}
func app(f fixture) (*fiber.App, *fixtureCustody, *fixtureResults, *fixtureWaiter) {
	inputs := &fixtureCustody{object: f.input, db: f.db.DB}
	f.store.InputPublisher = inputs
	results := &fixtureResults{output: json.RawMessage("null")}
	waiter := &fixtureWaiter{db: f.db}
	a := fiber.New(fiber.Config{BodyLimit: 1 << 20})
	application.Register(a.Group("/v1"), application.Handler{Service: &f.store, Actors: fixtureActors{f.p}, Inputs: inputs, Results: results, Waiter: waiter})
	return a, inputs, results, waiter
}
func requestHTTP(t *testing.T, a *fiber.App, method, path, body string, headers map[string]string) (int, map[string]any) {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if method == "POST" {
		req.Header.Set("Idempotency-Key", uuid.NewString())
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	res, err := a.Test(req, -1)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	var decoded map[string]any
	if json.Unmarshal(raw, &decoded) != nil {
		t.Fatalf("invalid response %s", raw)
	}
	if res.Header.Get("Cache-Control") != "no-store" {
		t.Fatal("response cacheable")
	}
	return res.StatusCode, decoded
}
func errorCode(body map[string]any) string {
	e, _ := body["error"].(map[string]any)
	code, _ := e["code"].(string)
	return code
}
func TestFourCanonicalRoutesPersistAsyncAndEnforceActorOwnership(t *testing.T) {
	f := setup(t)
	a, inputs, results, _ := app(f)
	path := "/v1/functions/" + f.function.String() + "/invoke"
	key := uuid.NewString()
	status, body := requestHTTP(t, a, "POST", path, `{"input":null,"mode":"async"}`, map[string]string{"Idempotency-Key": key})
	if status != 202 {
		t.Fatalf("admission %d %+v", status, body)
	}
	data := body["data"].(map[string]any)
	id := data["execution"].(map[string]any)["id"].(string)
	if status, _ = requestHTTP(t, a, "POST", path, `{"input":null,"mode":"async"}`, map[string]string{"Idempotency-Key": key}); status != 202 {
		t.Fatal(status)
	}
	var count int
	if err := f.db.QueryRow(`SELECT count(*) FROM functions_executions`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("replay duplicated execution %d %v", count, err)
	}
	base := "/v1/functions/executions/" + id
	if status, _ = requestHTTP(t, a, "GET", base, "", nil); status != 200 {
		t.Fatal(status)
	}
	if status, body = requestHTTP(t, a, "GET", base+"/result", "", nil); status != 409 || errorCode(body) != "RESULT_NOT_READY" {
		t.Fatalf("pending %d %+v", status, body)
	}
	for _, path := range []string{base, base + "/result"} {
		if status, _ = requestHTTP(t, a, "GET", path, "", map[string]string{"X-Test-Subject": "other"}); status != 404 {
			t.Fatalf("foreign subject %d", status)
		}
	}
	if status, _ = requestHTTP(t, a, "POST", base+"/cancel", `{"reason":"foreign"}`, map[string]string{"X-Test-Subject": "other"}); status != 404 {
		t.Fatal(status)
	}
	if results.calls != 0 {
		t.Fatal("foreign/nonterminal request touched result custody")
	}
	if status, body = requestHTTP(t, a, "POST", base+"/cancel", `{"reason":"fixture"}`, nil); status != 202 || body["data"].(map[string]any)["state"] != "canceled" {
		t.Fatalf("cancel %d %+v", status, body)
	}
	if inputs.calls != 1 {
		t.Fatal("custody invocation mismatch")
	}
}
func TestSyncOnlyCompletesPersistedTerminalWithMatchingTypedResult(t *testing.T) {
	for _, state := range []string{"succeeded", "failed", ""} {
		t.Run(state, func(t *testing.T) {
			f := setup(t)
			a, _, results, waiter := app(f)
			waiter.state = state
			status, body := requestHTTP(t, a, "POST", "/v1/functions/"+f.function.String()+"/invoke", `{"input":{},"mode":"sync"}`, nil)
			if !waiter.seenBound {
				t.Fatal("sync waiter not bounded20seconds")
			}
			if state == "" {
				if status != 202 || results.calls != 0 {
					t.Fatalf("false completion %d %+v", status, body)
				}
				return
			}
			if status != 200 {
				t.Fatalf("terminal %d %+v", status, body)
			}
			data := body["data"].(map[string]any)
			result := data["result"].(map[string]any)
			if data["kind"] != "completed" || result["state"] != state {
				t.Fatal(data)
			}
			if state == "succeeded" {
				if value, exists := result["output"]; !exists || value != nil {
					t.Fatal("explicit null result missing")
				}
				if _, exists := result["error"]; exists {
					t.Fatal("success has error")
				}
			} else {
				if _, exists := result["output"]; exists {
					t.Fatal("failure has output")
				}
				if result["error"].(map[string]any)["code"] != "USER_ERROR" {
					t.Fatal(result)
				}
			}
		})
	}
}
func TestMissingQualifiedAdaptersDenyBeforeAdmission(t *testing.T) {
	f := setup(t)
	for _, name := range []string{"actor", "input", "waiter", "result"} {
		t.Run(name, func(t *testing.T) {
			f.store.InputPublisher = &fixtureCustody{db: f.db.DB}
			h := application.Handler{Service: &f.store, Actors: fixtureActors{f.p}, Inputs: &fixtureCustody{object: f.input}, Results: &fixtureResults{}, Waiter: &fixtureWaiter{db: f.db}}
			switch name {
			case "actor":
				h.Actors = nil
			case "input":
				h.Inputs = nil
				f.store.InputPublisher = nil
			case "waiter":
				h.Waiter = nil
			case "result":
				h.Results = nil
			}
			a := fiber.New()
			application.Register(a.Group("/v1"), h)
			status, _ := requestHTTP(t, a, "POST", "/v1/functions/"+f.function.String()+"/invoke", `{"input":{},"mode":"sync"}`, nil)
			if status != 503 {
				t.Fatal(status)
			}
		})
	}
	var count int
	if err := f.db.QueryRow(`SELECT count(*) FROM functions_executions`).Scan(&count); err != nil || count != 0 {
		t.Fatal("missing gates admitted execution")
	}
}
func TestStrictWireBodiesAndCaps(t *testing.T) {
	f := setup(t)
	a, inputs, _, _ := app(f)
	path := "/v1/functions/" + f.function.String() + "/invoke"
	for _, body := range []string{`{"input":{},"mode":"async","Mode":"async"}`, `{"input":{},"mode":"async","mode":"sync"}`, `{"input":{},"mode":null}`, `{"input":1e999,"mode":"async"}`, `{"mode":"async"}`, `{"input":{},"mode":"async","extra":1}`} {
		if status, _ := requestHTTP(t, a, "POST", path, body, nil); status != 400 {
			t.Fatalf("accepted malformed body %d", status)
		}
	}
	if status, _ := requestHTTP(t, a, "POST", path, `{"input":"`+strings.Repeat("a", 256<<10)+`","mode":"async"}`, nil); status != 413 {
		t.Fatal(status)
	}
	if status, _ := requestHTTP(t, a, "POST", path, `{"input":{},"mode":"async"}`, map[string]string{"Content-Encoding": "gzip"}); status != 415 {
		t.Fatal(status)
	}
	if status, _ := requestHTTP(t, a, "POST", path, `{"input":{},"mode":"async"}`, map[string]string{"Idempotency-Key": ""}); status != 400 {
		t.Fatal(status)
	}
	if status, _ := requestHTTP(t, a, "POST", path+"?api_key=forbidden", `{"input":{},"mode":"async"}`, nil); status != 400 {
		t.Fatal(status)
	}
	if status, _ := requestHTTP(t, a, "POST", path, strings.Repeat(" ", 321<<10), nil); status != 413 {
		t.Fatal(status)
	}
	if inputs.calls != 0 {
		t.Fatal("malformed input reached custody")
	}
}
func TestResultExpiryAndMismatchedCustodyFailClosed(t *testing.T) {
	f := setup(t)
	out, err := f.store.Admit(context.Background(), f.p, f.request())
	if err != nil {
		t.Fatal(err)
	}
	if _, err = f.db.Exec(`UPDATE functions_executions SET state='succeeded',terminal_at=clock_timestamp() WHERE id=$1`, out.Execution.ID); err != nil {
		t.Fatal(err)
	}
	a, _, results, _ := app(f)
	path := "/v1/functions/executions/" + out.Execution.ID.String() + "/result"
	results.expired = true
	if status, body := requestHTTP(t, a, "GET", path, "", nil); status != 410 || errorCode(body) != "RESULT_EXPIRED" {
		t.Fatalf("expiry %d %+v", status, body)
	}
	results.expired = false
	results.mismatch = true
	if status, _ := requestHTTP(t, a, "GET", path, "", nil); status != 503 {
		t.Fatalf("mismatched result %d", status)
	}
	results.mismatch = false
	results.output = bytes.Repeat([]byte("x"), 256<<10+1)
	if status, _ := requestHTTP(t, a, "GET", path, "", nil); status != 503 {
		t.Fatal(status)
	}
}

func TestEncodedAllocationBombRejectedBeforeAnyBodyDecode(t *testing.T) {
	f := setup(t)
	a, inputs, results, _ := app(f)
	var compressed bytes.Buffer
	z := gzip.NewWriter(&compressed)
	if _, err := z.Write(bytes.Repeat([]byte("x"), 1<<20)); err != nil {
		t.Fatal(err)
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	for _, encoding := range []string{"gzip", "identity", "br"} {
		status, body := requestHTTP(t, a, "POST", "/v1/functions/"+f.function.String()+"/invoke", compressed.String(), map[string]string{"Content-Encoding": encoding})
		if status != 415 || errorCode(body) != "UNSUPPORTED_MEDIA_TYPE" {
			t.Fatalf("decoded encoded body before rejecting: %d %+v", status, body)
		}
	}
	if inputs.calls != 0 || results.calls != 0 {
		t.Fatal("encoded body reached private custody")
	}
}

func TestSyncExpiredResultReturnsAcceptedHandleWithoutCompletedPayload(t *testing.T) {
	f := setup(t)
	a, _, results, waiter := app(f)
	waiter.state = "succeeded"
	results.expired = true
	status, body := requestHTTP(t, a, "POST", "/v1/functions/"+f.function.String()+"/invoke", `{"input":{},"mode":"sync"}`, nil)
	if status != 202 {
		t.Fatalf("A01 returned unsupported expiry status %d %+v", status, body)
	}
	data := body["data"].(map[string]any)
	e := data["execution"].(map[string]any)
	if data["kind"] != "accepted" || e["state"] != "succeeded" {
		t.Fatalf("lost durable terminal handle %+v", data)
	}
	if _, exists := data["result"]; exists {
		t.Fatal("fabricated completed payload for expired result")
	}
	path := "/v1/functions/executions/" + e["id"].(string) + "/result"
	if status, body = requestHTTP(t, a, "GET", path, "", nil); status != 410 || errorCode(body) != "RESULT_EXPIRED" {
		t.Fatalf("A03 expiry changed %d %+v", status, body)
	}
}

func TestInvokeOnlyKeyCanCompleteOrRemainAcceptedWithoutExecutionReadScope(t *testing.T) {
	for _, state := range []string{"", "succeeded"} {
		t.Run(state, func(t *testing.T) {
			f := setup(t)
			if _, err := f.db.Exec(`UPDATE api_keys SET permissions='["write","functions:invoke"]' WHERE id=$1`, f.p.KeyID); err != nil {
				t.Fatal(err)
			}
			a, _, results, waiter := app(f)
			waiter.state = state
			status, body := requestHTTP(t, a, "POST", "/v1/functions/"+f.function.String()+"/invoke", `{"input":{},"mode":"sync"}`, nil)
			want := 202
			if state != "" {
				want = 200
			}
			if status != want {
				t.Fatalf("invoke-only key lost invocation authority %d %+v", status, body)
			}
			data := body["data"].(map[string]any)
			id := data["execution"].(map[string]any)["id"].(string)
			if state != "" && (len(results.operations) != 1 || results.operations[0] != "A01") {
				t.Fatal("sync result used wrong scope")
			}
			before := results.calls
			for _, suffix := range []string{"", "/result"} {
				if status, _ = requestHTTP(t, a, "GET", "/v1/functions/executions/"+id+suffix, "", nil); status != 403 {
					t.Fatalf("read scope widened by invocation method: %d", status)
				}
			}
			if results.calls != before {
				t.Fatal("unauthorized A03 reached result custody")
			}
		})
	}
}

func TestMissingTransactionalPublisherNeverFallsBackToLegacyCustody(t *testing.T) {
	f := setup(t)
	f.store.InputPublisher = nil
	legacy := &fixtureCustody{object: f.input, db: f.db.DB}
	a := fiber.New()
	application.Register(a.Group("/v1"), application.Handler{Service: &f.store, Actors: fixtureActors{f.p}, Inputs: legacy})
	status, _ := requestHTTP(t, a, "POST", "/v1/functions/"+f.function.String()+"/invoke", `{"input":null,"mode":"async"}`, nil)
	if status != 503 || legacy.calls != 0 {
		t.Fatal("legacy custody fallback invoked", status, legacy.calls)
	}
	var n int
	f.db.QueryRow(`SELECT count(*) FROM functions_executions`).Scan(&n)
	if n != 0 {
		t.Fatal("missing transactional publisher admitted work")
	}
}
