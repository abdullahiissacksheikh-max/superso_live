package custody

import (
	"bytes"
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"superso.io/core/internal/database"
	core "superso.io/core/internal/migrations"
	keymigrations "superso.io/core/internal/modules/apikey/migrations"
	keyrepo "superso.io/core/internal/modules/apikey/repository"
	extmiddleware "superso.io/core/internal/modules/extauth/middleware"
	"superso.io/core/internal/modules/functions/accounting"
	"superso.io/core/internal/modules/functions/application"
	"superso.io/core/internal/modules/functions/execution"
	"superso.io/core/internal/modules/functions/nativeauth"
	"superso.io/core/internal/modules/functions/waiter"
	"superso.io/core/internal/modules/functions/workerengine"
)

// This is a deliberately SIMULATED physical worker. Real native SQL/cipher,
// API-key authentication, HTTP, SDK transport and accounting are exercised.
// It never executes a tenant handler, compiler, adapter, dependency or VM.
type sdkPipelineQualification struct{ resultQualification }

func (sdkPipelineQualification) Job(ctx context.Context, tx *sql.Tx, _ workerengine.Peer, j workerengine.Job) error {
	var held bool
	e := tx.QueryRowContext(ctx, `SELECT o.sha256=$2 FROM functions_executions e JOIN functions_objects o ON o.id=e.input_object_id WHERE e.id=$1`, j.ExecutionID, digest([]byte(`{"hold":true}`))).Scan(&held)
	if e != nil || held {
		return workerengine.ErrUnavailable
	}
	return nil
}

func TestOfficialCandidateDualSDKNativeCipherPipeline(t *testing.T) {
	f := setupResult(t)
	db := f.s.DB
	ctx, cancel := context.WithTimeout(context.Background(), 180*time.Second)
	defer cancel()
	// Remove the setup's synthetic queued execution using actual native cancel.
	s := &execution.Store{DB: db, Authority: retryCipherQualification{}, InputPublisher: f.s}
	if _, e := s.Cancel(ctx, f.scope.Principal, f.execution.ID, uuid.New(), "fixture setup cleanup"); e != nil {
		t.Fatal(e)
	}
	if e := core.NewRunner(&database.DB{DB: db}).Run(ctx, keymigrations.All); e != nil {
		t.Fatal(e)
	}
	rawKey := make([]byte, 32)
	if _, e := rand.Read(rawKey); e != nil {
		t.Fatal(e)
	}
	apiKey := "superso_dev_" + hex.EncodeToString(rawKey)
	clear(rawKey)
	var keyID uuid.UUID
	e := db.QueryRow(`INSERT INTO api_keys(project_id,name,created_by,key_prefix,key_hash,permissions,trusted_server) VALUES($1,'Isolated candidate',$2,'superso_dev_', $3,'["read","write","functions:invoke","functions:read-execution"]',true) RETURNING id`, f.scope.Principal.ProjectID, f.scope.Principal.OwnerID, digest([]byte(apiKey))).Scan(&keyID)
	if e != nil {
		t.Fatal(e)
	}
	flutterRaw := make([]byte, 32)
	if _, e = rand.Read(flutterRaw); e != nil {
		t.Fatal(e)
	}
	flutterKey := "superso_dev_" + hex.EncodeToString(flutterRaw)
	clear(flutterRaw)
	var flutterKeyID uuid.UUID
	if e = db.QueryRow(`INSERT INTO api_keys(project_id,name,created_by,key_prefix,key_hash,permissions,trusted_server) VALUES($1,'Isolated Flutter candidate',$2,'superso_dev_', $3,'["read","write","functions:invoke","functions:read-execution"]',true) RETURNING id`, f.scope.Principal.ProjectID, f.scope.Principal.OwnerID, digest([]byte(flutterKey))).Scan(&flutterKeyID); e != nil {
		t.Fatal(e)
	}
	var foreignProject uuid.UUID
	if e = db.QueryRow(`INSERT INTO projects(developer_id,name,slug) VALUES($1,'Isolated foreign candidate','foreign-candidate') RETURNING id`, f.scope.Principal.OwnerID).Scan(&foreignProject); e != nil {
		t.Fatal(e)
	}
	foreignRaw := make([]byte, 32)
	if _, e = rand.Read(foreignRaw); e != nil {
		t.Fatal(e)
	}
	foreignKey := "superso_dev_" + hex.EncodeToString(foreignRaw)
	clear(foreignRaw)
	if _, e = db.Exec(`INSERT INTO api_keys(project_id,name,created_by,key_prefix,key_hash,permissions,trusted_server) VALUES($1,'Foreign candidate',$2,'superso_dev_',$3,'["read","write","functions:invoke","functions:read-execution"]',true)`, foreignProject, f.scope.Principal.OwnerID, digest([]byte(foreignKey))); e != nil {
		t.Fatal(e)
	}
	// Independent actors preserve the real three-admission subject burst cap.
	policy, _ := json.Marshal(map[string]any{"mode": "server", "allowed_key_ids": []uuid.UUID{keyID, flutterKeyID}, "max_per_minute": 60})
	if _, e = db.Exec(`UPDATE functions_configurations SET invocation_policy=$2 WHERE id=$1`, f.configuration, policy); e != nil {
		t.Fatal(e)
	}
	// Explicit metadata-only artifact fixture; not an artifact qualification claim.
	var object uuid.UUID
	if e = db.QueryRow(`SELECT v.object_id FROM functions_versions v JOIN functions_deployments d ON d.version_id=v.id WHERE d.id=$1`, f.deployment).Scan(&object); e != nil {
		t.Fatal(e)
	}
	tx, e := db.BeginTx(ctx, nil)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = tx.Exec(`UPDATE functions_objects SET storage_charge_state='uncharged',storage_charged_bytes=0 WHERE id=$1`, object); e != nil {
		tx.Rollback()
		t.Fatal(e)
	}
	ledger := accounting.Ledger{}
	hold, e := ledger.ReserveDirect(ctx, tx, accounting.Scope{ProjectID: f.scope.Principal.ProjectID, Environment: "development"}, 0)
	if e == nil {
		e = ledger.ChargeDirect(ctx, tx, hold, object)
	}
	if e != nil {
		tx.Rollback()
		t.Fatal(e)
	}
	if e = tx.Commit(); e != nil {
		t.Fatal(e)
	}
	f.engine.Qualifications = sdkPipelineQualification{}
	app := fiber.New(fiber.Config{DisableStartupMessage: true})
	api := app.Group("/v1")
	repo := keyrepo.NewAPIKeyRepository(&database.DB{DB: db})
	invoke, read := extmiddleware.APIKeyMiddleware(repo, "functions:invoke"), extmiddleware.APIKeyMiddleware(repo, "functions:read-execution")
	api.Use("/functions", func(c *fiber.Ctx) error {
		if c.Method() == "GET" {
			return read(c)
		}
		return invoke(c)
	})
	application.Register(api, application.Handler{Service: s, Actors: nativeauth.Resolver{DB: db}, Waiter: waiter.Polling{Service: s, Interval: 100 * time.Millisecond}, Results: f.results})
	listener, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	address := "http://" + listener.Addr().String() + "/v1"
	serverDone := make(chan error, 1)
	go func() { serverDone <- app.Listener(listener) }()
	defer func() { app.Shutdown(); <-serverDone }()
	workerCtx, stopWorker := context.WithCancel(ctx)
	workerDone := make(chan error, 1)
	go func() {
		ticker := time.NewTicker(20 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-workerCtx.Done():
				workerDone <- nil
				return
			case <-ticker.C:
				lease, err := f.engine.Claim(workerCtx, f.peer, workerengine.ClaimRequest{Pool: "execution", ClaimRequestID: uuid.New(), RuntimeIDs: []string{"custody-fixture"}})
				if err != nil {
					if workerCtx.Err() != nil {
						workerDone <- nil
						return
					}
					workerDone <- err
					return
				}
				if lease == nil {
					continue
				}
				finish := workerengine.Finish{Proof: workerengine.Proof{LeaseID: lease.LeaseID, LeaseToken: lease.LeaseToken, Generation: lease.Generation}, Kind: "execution", Outcome: "succeeded", Output: json.RawMessage(`{"fixture":true}`), DurationMS: 100, CPUMS: 25, ColdStartMS: 10, PeakMemoryBytes: 4096}
				if _, err = f.engine.Complete(workerCtx, f.peer, lease.JobID, finish); err != nil {
					workerDone <- err
					return
				}
			}
		}
	}()
	defer func() {
		stopWorker()
		if e := <-workerDone; e != nil {
			t.Error("simulated physical worker", e)
		}
	}()
	root, e := filepath.Abs("../../../../../")
	if e != nil {
		t.Fatal(e)
	}
	work, e := os.MkdirTemp(filepath.Join(root, ".run", "functions"), "external-npm-native-")
	if e != nil {
		t.Fatal(e)
	}
	// Retained isolated candidate artifacts/evidence; no source-package output is overwritten.
	candidate := filepath.Join(work, "candidate")
	external := filepath.Join(work, "external")
	for _, p := range []string{filepath.Join(candidate, "dist"), external} {
		if e = os.MkdirAll(p, 0700); e != nil {
			t.Fatal(e)
		}
	}
	for _, name := range []string{"npm-user.conf", "npm-global.conf"} {
		if e = os.WriteFile(filepath.Join(work, name), nil, 0600); e != nil {
			t.Fatal(e)
		}
	}
	command := func(dir, name string, args ...string) []byte {
		t.Helper()
		c := exec.CommandContext(ctx, name, args...)
		c.Dir = dir
		c.Env = []string{"PATH=" + os.Getenv("PATH"), "TMPDIR=" + work, "npm_config_cache=" + filepath.Join(work, "npm-cache"), "npm_config_userconfig=" + filepath.Join(work, "npm-user.conf"), "npm_config_globalconfig=" + filepath.Join(work, "npm-global.conf")}
		b, e := c.CombinedOutput()
		if e != nil {
			os.WriteFile(filepath.Join(work, filepath.Base(name)+"-failure.log"), b, 0600)
			t.Fatalf("trusted candidate command %s failed: %v (details retained locally)", name, e)
		}
		return b
	}
	command(root, filepath.Join(root, "supersosdk", "node_modules", ".bin", "tsc"), "-p", filepath.Join(root, "supersosdk", "tsconfig.json"), "--outDir", filepath.Join(candidate, "dist"))
	manifest, e := os.ReadFile(filepath.Join(root, "supersosdk", "package.json"))
	if e != nil {
		t.Fatal(e)
	}
	var pkg map[string]any
	if e = json.Unmarshal(manifest, &pkg); e != nil {
		t.Fatal(e)
	}
	delete(pkg, "scripts")
	manifest, _ = json.Marshal(pkg)
	if e = os.WriteFile(filepath.Join(candidate, "package.json"), manifest, 0600); e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(filepath.Join(candidate, "dist", "package.json"), []byte(`{"type":"module"}`), 0600); e != nil {
		t.Fatal(e)
	}
	var packed []struct {
		Filename string `json:"filename"`
	}
	if e = json.Unmarshal(command(candidate, "npm", "pack", "--ignore-scripts", "--offline", "--json"), &packed); e != nil || len(packed) != 1 || filepath.Base(packed[0].Filename) != packed[0].Filename {
		t.Fatal("candidate package metadata invalid")
	}
	archive := filepath.Join(candidate, packed[0].Filename)
	if e = os.WriteFile(filepath.Join(external, "package.json"), []byte(`{"private":true,"type":"module"}`), 0600); e != nil {
		t.Fatal(e)
	}
	command(external, "npm", "install", "--ignore-scripts", "--offline", "--no-audit", "--no-fund", archive)
	script, e := os.ReadFile(filepath.Join(root, "local", "engineering-tools", "functions-sdk-candidate.mjs"))
	if e != nil {
		t.Fatal(e)
	}
	appFile := filepath.Join(external, "app.mjs")
	if e = os.WriteFile(appFile, script, 0600); e != nil {
		t.Fatal(e)
	}
	input, _ := json.Marshal(map[string]string{"baseUrl": address, "apiKey": apiKey, "foreignApiKey": foreignKey, "functionId": f.scope.FunctionID.String(), "entrypoint": filepath.Join(external, "node_modules", "supersosdk", "dist", "index.js")})
	defer clear(input)
	c := exec.CommandContext(ctx, "node", appFile)
	c.Dir = external
	c.Env = []string{"PATH=" + os.Getenv("PATH")}
	c.Stdin = bytes.NewReader(input)
	var output bytes.Buffer
	c.Stdout = &output
	c.Stderr = io.Discard
	err := c.Run()
	if err != nil {
		t.Fatal("external candidate SDK assertions failed (credentials and raw errors suppressed)", err)
	}
	var result struct {
		Checks    int  `json:"checks"`
		Published bool `json:"published"`
	}
	if e = json.Unmarshal(output.Bytes(), &result); e != nil || result.Checks != 8 || result.Published {
		t.Fatal("invalid candidate report")
	}
	flutterInput, _ := json.Marshal(map[string]string{"baseUrl": address, "apiKey": flutterKey, "foreignApiKey": foreignKey, "functionId": f.scope.FunctionID.String()})
	defer clear(flutterInput)
	flutterSHA := runFlutterCandidate(t, ctx, root, work, flutterInput)
	clear(input)
	artifact, e := os.ReadFile(archive)
	if e != nil {
		t.Fatal(e)
	}
	report, _ := json.MarshalIndent(map[string]any{"npm_scenarios": 8, "flutter_scenarios": 8, "artifact_sha256": digest(artifact), "flutter_artifact_sha256": flutterSHA, "candidate_version": pkg["version"], "physical_worker": "SIMULATED: trusted fixture outcome only", "scope": "native local API+PostgreSQL+AES custody+official candidate package", "published": false, "shared_staging_verified": false}, "", "  ")
	if e = os.WriteFile(filepath.Join(work, "REPORT.json"), report, 0600); e != nil {
		t.Fatal(e)
	}
	t.Log("candidate report", strings.TrimPrefix(work, root+string(os.PathSeparator)))
}
