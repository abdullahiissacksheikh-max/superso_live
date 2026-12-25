package custody

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	coremigrations "superso.io/core/internal/migrations"
	adminmigrations "superso.io/core/internal/modules/admin/migrations"
	"superso.io/core/internal/modules/functions/execution"
	"superso.io/core/internal/modules/functions/gateway"
	functionsmigrations "superso.io/core/internal/modules/functions/migrations"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	projectmigrations "superso.io/core/internal/modules/project/migrations"
)

// These fixtures use actual AES-GCM gateway files and PostgreSQL. Host/key/
// physical-quota qualification is SIMULATED; no tenant/runtime is executed.
type fixturePolicy struct {
	key    ed25519.PrivateKey
	denied atomic.Bool
	// committedOnly, when set, simulates the independent observer's production
	// rule (without the staging-only in-flight relaxation): stat/open is
	// authorized only for an object whose row is committed, as seen from a
	// separate connection. refused counts such refusals.
	committedOnly atomic.Pointer[sql.DB]
	refused       atomic.Int64
}

func (p *fixturePolicy) Attest(ctx context.Context, op string, s gateway.ObjectSpec, h gateway.Host) (gateway.Signed, error) {
	a, ok := CurrentAccess(ctx)
	if !ok || a.Object != s || a.Operation != op || p.denied.Load() {
		return gateway.Signed{}, ErrUnavailable
	}
	if db := p.committedOnly.Load(); db != nil && (op == "open" || op == "stat") {
		var committed bool
		if db.QueryRowContext(context.Background(), `SELECT EXISTS(SELECT 1 FROM functions_objects WHERE id=$1)`, s.ID).Scan(&committed) != nil || !committed {
			p.refused.Add(1)
			return gateway.Signed{}, ErrUnavailable
		}
	}
	b, _ := json.Marshal(s)
	now := time.Now()
	raw, _ := json.Marshal(gateway.PolicyClaim{ObjectSHA256: digest(b), Operation: op, Host: h, EvidenceSHA256: digest([]byte("simulated-host-policy")), IssuedAt: now, ExpiresAt: now.Add(time.Minute), MaxStoredBytes: 1 << 30, MinFreeBytes: 1, MaxObjects: 1000})
	return gateway.Signed{KeyID: "fixture-policy", Payload: raw, Signature: ed25519.Sign(p.key, append([]byte("superso.functions.private-object-policy/1\x00"), raw...))}, nil
}

type fixtureKeyPolicy struct{ revoked atomic.Bool }

func (p *fixtureKeyPolicy) Allow(context.Context, string, gateway.ObjectSpec, string) error {
	if p.revoked.Load() {
		return ErrUnavailable
	}
	return nil
}

type fixtureMACPolicy struct{ denied atomic.Bool }

func (p *fixtureMACPolicy) AllowInputMAC(context.Context, *sql.Tx, execution.InputScope, string) error {
	if p.denied.Load() {
		return ErrUnavailable
	}
	return nil
}

type fixturePhysicalQuota struct{}

func (fixturePhysicalQuota) Reserve(_ context.Context, s gateway.ObjectSpec, _ int64) (string, error) {
	return s.ID.String(), nil
}
func (fixturePhysicalQuota) Published(context.Context, string, gateway.ObjectSpec) error { return nil }
func (fixturePhysicalQuota) Aborted(context.Context, string, gateway.ObjectSpec) error   { return nil }
func (fixturePhysicalQuota) Erased(context.Context, gateway.ObjectSpec) error            { return nil }
func (fixturePhysicalQuota) Reconcile(context.Context, gateway.ObjectSpec, bool) error   { return nil }

type fixture struct {
	s                         *Inputs
	scope                     execution.InputScope
	deployment, configuration uuid.UUID
	keys                      *fixtureKeyPolicy
	mac                       *fixtureMACPolicy
	policy                    *fixturePolicy
	root                      string
}

func setup(t *testing.T) fixture {
	t.Helper()
	return setupWithFunctionMigrations(t, functionsmigrations.All)
}

// Explicit pre-upgrade fixtures may select an older migration boundary before
// establishing truthful historical rows. They must apply current extensions
// before testing current reads; production registration is never changed.
func setupWithFunctionMigrations(t *testing.T, functions []coremigrations.Migration) fixture {
	t.Helper()
	db, _ := testutil.New(t)
	ctx := context.Background()
	for _, m := range [][]coremigrations.Migration{adminmigrations.All, projectmigrations.All, functions} {
		if e := coremigrations.NewRunner(db).Run(ctx, m); e != nil {
			t.Fatal(e)
		}
	}
	id := func(q string, args ...any) uuid.UUID {
		t.Helper()
		var v uuid.UUID
		if e := db.QueryRow(q, args...).Scan(&v); e != nil {
			t.Fatal(e)
		}
		return v
	}
	owner := id(`INSERT INTO admins(username,email,password_hash,full_name) VALUES('custody','custody@example.invalid','fixture','Fixture') RETURNING id`)
	project := id(`INSERT INTO projects(developer_id,name,slug) VALUES($1,'Fixture','custody') RETURNING id`, owner)
	runtime := id(`INSERT INTO functions_runtimes(runtime_key,language,toolchain_version,image_digest,adapter_digest,os,arch,protocol,capabilities,status,family) VALUES('custody-fixture','javascript','fixture',repeat('0',64),repeat('1',64),'linux','arm64','superso.functions/1','{}','qualified','node') RETURNING id`)
	function := id(`INSERT INTO functions_functions(project_id,environment,name,runtime_id,state) VALUES($1,'development','fixture',$2,'draft') RETURNING id`, project, runtime)
	object := id(`INSERT INTO functions_objects(project_id,environment,kind,storage_key,sha256,size_bytes,state) VALUES($1,'development','artifact','fixture-artifact',repeat('2',64),0,'verified') RETURNING id`, project)
	source := id(`INSERT INTO functions_sources(project_id,environment,function_id,object_id,manifest,state) VALUES($1,'development',$2,$3,'{}','validated') RETURNING id`, project, function, object)
	build := id(`INSERT INTO functions_builds(project_id,environment,function_id,source_id,runtime_id,state,deadline_at) VALUES($1,'development',$2,$3,$4,'succeeded',now()+interval '1 hour') RETURNING id`, project, function, source, runtime)
	version := id(`INSERT INTO functions_versions(project_id,environment,function_id,build_id,runtime_id,object_id,number,manifest) VALUES($1,'development',$2,$3,$4,$5,1,'{}') RETURNING id`, project, function, build, runtime, object)
	config := id(`INSERT INTO functions_configurations(project_id,environment,function_id,revision,environment_variables,limits,invocation_policy,content_hash) VALUES($1,'development',$2,1,'{}','{"memory_mib":256,"cpu_millis":500,"deadline_seconds":30,"tmp_mib":64}','{"mode":"owner"}',repeat('3',64)) RETURNING id`, project, function)
	deployment := id(`INSERT INTO functions_deployments(project_id,environment,function_id,version_id,configuration_id,state,activation_generation) VALUES($1,'development',$2,$3,$4,'active',1) RETURNING id`, project, function, version, config)
	if _, e := db.Exec(`UPDATE functions_functions SET state='enabled',enabled=true,active_deployment_id=$2,generation=1 WHERE id=$1`, function, deployment); e != nil {
		t.Fatal(e)
	}
	if _, e := db.Exec(`INSERT INTO functions_quotas(project_id,environment,revision,max_concurrency,max_queue,max_storage_bytes,policy) VALUES($1,'development',1,2,100,1073741824,'{}')`, project); e != nil {
		t.Fatal(e)
	}
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	ppub, ppriv, _ := ed25519.GenerateKey(rand.Reader)
	jpub, jpriv, _ := ed25519.GenerateKey(rand.Reader)
	keys := &fixtureKeyPolicy{}
	key := make([]byte, 32)
	rand.Read(key)
	vault, e := gateway.NewAESVault("fixture-wrap", map[string][]byte{"fixture-wrap": key}, keys)
	clear(key)
	if e != nil {
		t.Fatal(e)
	}
	signer, _ := gateway.NewEdSigner("fixture-object", priv, keys)
	js, _ := gateway.NewEdSigner("fixture-journal", jpriv, keys)
	policy := &fixturePolicy{key: ppriv}
	root := t.TempDir()
	journal := t.TempDir()
	os.Chmod(root, 0700)
	os.Chmod(journal, 0700)
	gw, e := gateway.New(gateway.Options{Directory: root, RevocationDirectory: journal, Policy: policy, PolicyKeys: map[string]ed25519.PublicKey{"fixture-policy": ppub}, Vault: vault, Signer: signer, SignerKeys: map[string]ed25519.PublicKey{"fixture-object": pub}, Quota: fixturePhysicalQuota{}, JournalSigner: js, JournalKeys: map[string]ed25519.PublicKey{"fixture-journal": jpub}})
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { gw.Close() })
	mac := &fixtureMACPolicy{}
	key = make([]byte, 32)
	rand.Read(key)
	ring, e := NewMACKeys("fixture-v1", map[string][]byte{"fixture-v1": key}, mac)
	clear(key)
	if e != nil {
		t.Fatal(e)
	}
	return fixture{s: &Inputs{DB: db.DB, Objects: &Objects{Gateway: gw, ReceiptKeys: map[string]ed25519.PublicKey{"fixture-object": pub}}, MAC: ring}, scope: execution.InputScope{Principal: execution.Principal{ProjectID: project, OwnerID: owner, Environment: "development"}, FunctionID: function}, deployment: deployment, configuration: config, keys: keys, mac: mac, policy: policy, root: root}
}
func (f fixture) publish(t *testing.T, tx *sql.Tx, body []byte) (execution.AuthorizedInput, error) {
	t.Helper()
	ctx := context.Background()
	fp, e := f.s.Fingerprint(ctx, tx, f.scope, "", body)
	if e != nil {
		return execution.AuthorizedInput{}, e
	}
	plan, e := f.s.Plan(ctx, tx, f.scope, digest(body), int64(len(body)))
	if e != nil {
		return execution.AuthorizedInput{}, e
	}
	a := execution.AuthorizedInput{Scope: f.scope, ObjectID: plan.ObjectID, DeploymentID: f.deployment, ConfigurationID: f.configuration, PolicyEpoch: 0, IdempotencyKey: uuid.New(), Fingerprint: fp, InputSHA256: digest(body), PlaintextBytes: len(body), NewBytes: plan.NewBytes, DeadlineAt: time.Now().Add(time.Minute)}
	_, e = f.s.Publish(ctx, tx, a, body)
	return a, e
}
func TestEncryptedInputRoundTripAndDedup(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	body := []byte(`{"private":"trusted-cipher-fixture","value":9007199254740993}`)
	tx, e := f.s.DB.BeginTx(ctx, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback()
	a, e := f.publish(t, tx, body)
	if e != nil {
		t.Fatal(e)
	}
	if e = tx.Commit(); e != nil {
		t.Fatal(e)
	}
	tx, _ = f.s.DB.BeginTx(ctx, nil)
	defer tx.Rollback()
	again, e := f.publish(t, tx, body)
	if e != nil {
		t.Fatal(e)
	}
	if again.ObjectID != a.ObjectID || again.NewBytes != 0 {
		t.Fatal("dedup changed identity or charge")
	}
	if e = tx.Commit(); e != nil {
		t.Fatal(e)
	}
	var used, count int64
	if e = f.s.DB.QueryRow(`SELECT storage_bytes,(SELECT count(*) FROM functions_objects WHERE kind='input') FROM functions_quotas WHERE project_id=$1`, f.scope.Principal.ProjectID).Scan(&used, &count); e != nil || used != int64(len(body)) || count != 1 {
		t.Fatalf("ledger mismatch: %v", e)
	}
	if e = filepath.Walk(f.root, func(p string, i os.FileInfo, e error) error {
		if e != nil {
			return e
		}
		if i.Mode().IsRegular() {
			b, e := os.ReadFile(p)
			if e != nil {
				return e
			}
			if bytes.Contains(b, []byte("trusted-cipher-fixture")) {
				t.Error("plaintext persisted")
			}
		}
		return nil
	}); e != nil {
		t.Fatal(e)
	}
}
func TestEncryptedInputRollbackAndRevocation(t *testing.T) {
	for _, mode := range []string{"rollback", "wrapping-revoked", "MAC-revoked", "wrong-project", "wrong-receipt-key", "host-policy-revoked"} {
		t.Run(mode, func(t *testing.T) {
			f := setup(t)
			ctx := context.Background()
			tx, _ := f.s.DB.BeginTx(ctx, nil)
			body := []byte(`{"v":1}`)
			a, e := f.publish(t, tx, body)
			if e != nil {
				t.Fatal(e)
			}
			if mode == "rollback" {
				tx.Rollback()
				var count int
				f.s.DB.QueryRow(`SELECT count(*) FROM functions_objects WHERE kind='input'`).Scan(&count)
				if count != 0 {
					t.Fatal("rollback retained logical object")
				}
				return
			}
			if e = tx.Commit(); e != nil {
				t.Fatal(e)
			}
			switch mode {
			case "wrapping-revoked":
				f.keys.revoked.Store(true)
			case "MAC-revoked":
				f.mac.denied.Store(true)
			case "wrong-project":
				f.scope.Principal.ProjectID = uuid.New()
			case "wrong-receipt-key":
				pub, _, _ := ed25519.GenerateKey(rand.Reader)
				f.s.Objects.ReceiptKeys = map[string]ed25519.PublicKey{"fixture-object": pub}
			case "host-policy-revoked":
				f.policy.denied.Store(true)
			}
			tx, _ = f.s.DB.BeginTx(ctx, nil)
			defer tx.Rollback()
			if _, e = f.s.VerifyInputAtKey(ctx, tx, f.scope, a.ObjectID, a.Fingerprint.KeyID); e == nil {
				t.Fatal("unavailable authority accepted")
			}
		})
	}
}
func TestInputMACNumbersAndRetainedKeys(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	tx, _ := f.s.DB.BeginTx(ctx, nil)
	defer tx.Rollback()
	fp, e := f.s.Fingerprint(ctx, tx, f.scope, "", []byte(`{"x":9007199254740993,"a":1}`))
	if e != nil {
		t.Fatal(e)
	}
	same, e := f.s.Fingerprint(ctx, tx, f.scope, "", []byte(`{ "a":1, "x":9007199254740993 }`))
	if e != nil || fp != same {
		t.Fatal("canonical ordering mismatch")
	}
	different, e := f.s.Fingerprint(ctx, tx, f.scope, "", []byte(`{"x":9007199254740992,"a":1}`))
	if e != nil || different.MAC == fp.MAC {
		t.Fatal("integer precision collapsed")
	}
	old := append([]byte(nil), f.s.MAC.keys["fixture-v1"]...)
	newKey := make([]byte, 32)
	rand.Read(newKey)
	ring, e := NewMACKeys("fixture-v2", map[string][]byte{"fixture-v1": old, "fixture-v2": newKey}, f.mac)
	clear(old)
	clear(newKey)
	if e != nil {
		t.Fatal(e)
	}
	f.s.MAC = ring
	same, e = f.s.Fingerprint(ctx, tx, f.scope, "fixture-v1", []byte(`{"a":1,"x":9007199254740993}`))
	if e != nil || same != fp {
		t.Fatal("retained-key replay failed")
	}
	if _, e = f.s.Fingerprint(ctx, tx, f.scope, "absent-key", []byte(`null`)); e == nil {
		t.Fatal("missing retained key accepted")
	}
}
