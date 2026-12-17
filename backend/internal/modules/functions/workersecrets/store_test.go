package workersecrets

import (
	"bytes"
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	core "superso.io/core/internal/migrations"
	admin "superso.io/core/internal/modules/admin/migrations"
	keysMigration "superso.io/core/internal/modules/apikey/migrations"
	authMigration "superso.io/core/internal/modules/auth/migrations"
	extMigration "superso.io/core/internal/modules/extauth/migrations"
	"superso.io/core/internal/modules/functions/management"
	fm "superso.io/core/internal/modules/functions/migrations"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	"superso.io/core/internal/modules/functions/security"
	"superso.io/core/internal/modules/functions/workerengine"
	"superso.io/core/internal/modules/functions/workerlogs"
	project "superso.io/core/internal/modules/project/migrations"
)

// Only dedicated management-compatible AEAD and native PostgreSQL lease custody
// run. Host/runtime/key custody qualification is explicitly SIMULATED. No actual
// provider key, tenant handler, guest, supervisor or external service executes.
type fixtureKeys struct {
	key    []byte
	calls  int
	denied bool
	rotate bool
}

func (k *fixtureKeys) Retained(ctx context.Context, id string) ([]byte, error) {
	k.calls++
	if k.denied || id != "retained-fixture" || ctx.Err() != nil {
		return nil, ErrUnavailable
	}
	key := bytes.Clone(k.key)
	if k.rotate && k.calls >= 2 {
		key[0] ^= 1
	}
	return key, nil
}

type fixtureAuthority struct {
	denied, mutateScope bool
	calls               int
	hook                func(context.Context, *sql.Tx, int) error
}

func (a *fixtureAuthority) Validate(ctx context.Context, tx *sql.Tx, s workerlogs.Scope) (string, error) {
	a.calls++
	if a.denied {
		return "", ErrUnavailable
	}
	if a.mutateScope && s.Job.ConfigurationID != nil {
		*s.Job.ConfigurationID = uuid.New()
	}
	if a.hook != nil {
		if err := a.hook(ctx, tx, a.calls); err != nil {
			return "", err
		}
	}
	return strings.Repeat("f", 64), nil
}

type fixtureQualification struct{}

func (fixtureQualification) Peer(context.Context, *sql.Tx, workerengine.Peer, []string) error {
	return nil
}
func (fixtureQualification) Job(context.Context, *sql.Tx, workerengine.Peer, workerengine.Job) error {
	return nil
}

type fixtureAssignment struct{}

func (fixtureAssignment) Resolve(_ context.Context, _ *sql.Tx, _ workerengine.Peer, j workerengine.Job) (workerengine.Assignment, error) {
	return workerengine.Assignment{JobID: j.ID, Kind: j.Kind, Runtime: j.Runtime, Context: workerengine.AssignmentContext{FunctionID: j.FunctionID, ProjectID: j.ProjectID, Environment: j.Environment}, ManifestSHA256: strings.Repeat("a", 64)}, nil
}

type fixture struct {
	store                                      *Store
	peer                                       workerengine.Peer
	lease                                      *workerengine.Lease
	project, function, config, secret, version uuid.UUID
	key, user                                  uuid.UUID
	keys                                       *fixtureKeys
	authority                                  *fixtureAuthority
	wrap                                       []byte
}

func setup(t *testing.T) fixture { return setupWithActor(t, false) }
func setupWithActor(t *testing.T, application bool) fixture {
	return setupWithOptions(t, application, true)
}
func setupWithOptions(t *testing.T, application, withSecret bool) fixture {
	t.Helper()
	db, _ := testutil.New(t)
	ctx := context.Background()
	for _, all := range [][]core.Migration{admin.All, project.All, fm.All} {
		if err := core.NewRunner(db).Run(ctx, all); err != nil {
			t.Fatal(err)
		}
	}
	id := func(q string, args ...any) uuid.UUID {
		t.Helper()
		var id uuid.UUID
		if err := db.QueryRow(q, args...).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	owner := id(`INSERT INTO admins(username,email,password_hash,full_name) VALUES('secrets','secrets@example.invalid','fixture','Fixture') RETURNING id`)
	pid := id(`INSERT INTO projects(developer_id,name,slug) VALUES($1,'Fixture','secrets') RETURNING id`, owner)
	runtime := id(`INSERT INTO functions_runtimes(runtime_key,language,toolchain_version,image_digest,adapter_digest,os,arch,protocol,capabilities,status,family) VALUES('secrets-fixture','javascript','fixture',repeat('0',64),repeat('1',64),'linux','arm64','superso.functions/1','{}','qualified','node') RETURNING id`)
	fn := id(`INSERT INTO functions_functions(project_id,environment,name,runtime_id,state) VALUES($1,'development','fixture',$2,'draft') RETURNING id`, pid, runtime)
	obj := id(`INSERT INTO functions_objects(project_id,environment,kind,storage_key,sha256,size_bytes,state) VALUES($1,'development','artifact','simulated-artifact',repeat('2',64),0,'verified') RETURNING id`, pid)
	source := id(`INSERT INTO functions_sources(project_id,environment,function_id,object_id,manifest,state) VALUES($1,'development',$2,$3,'{}','validated') RETURNING id`, pid, fn, obj)
	build := id(`INSERT INTO functions_builds(project_id,environment,function_id,source_id,runtime_id,state,deadline_at) VALUES($1,'development',$2,$3,$4,'succeeded',clock_timestamp()+interval '1 hour') RETURNING id`, pid, fn, source, runtime)
	ver := id(`INSERT INTO functions_versions(project_id,environment,function_id,build_id,runtime_id,object_id,number,manifest) VALUES($1,'development',$2,$3,$4,$5,1,'{}') RETURNING id`, pid, fn, build, runtime, obj)
	config := id(`INSERT INTO functions_configurations(project_id,environment,function_id,revision,environment_variables,limits,invocation_policy,content_hash) VALUES($1,'development',$2,1,'{"ENV_TOKEN":"not-a-secret"}','{"memory_mib":256,"cpu_millis":500,"deadline_seconds":30,"tmp_mib":64}','{"mode":"authenticated","allowed_key_ids":[],"max_per_minute":60}',repeat('3',64)) RETURNING id`, pid, fn)
	dep := id(`INSERT INTO functions_deployments(project_id,environment,function_id,version_id,configuration_id,state,activation_generation) VALUES($1,'development',$2,$3,$4,'active',1) RETURNING id`, pid, fn, ver, config)
	if _, err := db.Exec(`UPDATE functions_functions SET state='enabled',enabled=true,active_deployment_id=$2 WHERE id=$1`, fn, dep); err != nil {
		t.Fatal(err)
	}
	eid := id(`INSERT INTO functions_executions(project_id,environment,function_id,deployment_id,actor_type,state,deadline_at) VALUES($1,'development',$2,$3,'owner','queued',clock_timestamp()+interval '30 seconds') RETURNING id`, pid, fn, dep)
	id(`INSERT INTO functions_jobs(project_id,environment,kind,function_id,execution_id,state,available_at,deadline_at) SELECT project_id,environment,'execution',function_id,id,'queued',clock_timestamp(),deadline_at FROM functions_executions WHERE id=$1 RETURNING id`, eid)
	if _, err := db.Exec(`INSERT INTO functions_reservations(project_id,environment,execution_id,kind,budget,expires_at) SELECT project_id,environment,id,'execution','{"schema":"superso.functions.execution-reservation/1","storage_bytes":1310720,"cpu_ms":15000,"memory_mib_ms":7680000,"max_attempts":1}',deadline_at FROM functions_executions WHERE id=$1`, eid); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO functions_quotas(project_id,environment,revision,max_concurrency,max_queue,max_storage_bytes,policy,queued,reserved_storage_bytes) VALUES($1,'development',1,2,100,1073741824,'{}',1,1310720)`, pid); err != nil {
		t.Fatal(err)
	}
	wid := id(`INSERT INTO functions_workers(pool,certificate_fingerprint,capabilities) VALUES('execution',repeat('f',64),'{}') RETURNING id`)
	key := make([]byte, 32)
	rand.Read(key)
	cipher, err := workerengine.NewAESReplayCipher("secret-replay", map[string][]byte{"secret-replay": key})
	clear(key)
	if err != nil {
		t.Fatal(err)
	}
	engine := &workerengine.Store{DB: db.DB, Cipher: cipher, Qualifications: fixtureQualification{}, Assignments: fixtureAssignment{}, PoolSlots: map[string]int{"execution": 2}}
	peer := workerengine.Peer{ID: wid, Pool: "execution", CertificateFingerprint: strings.Repeat("f", 64)}
	keys := &fixtureKeys{key: bytes.Repeat([]byte{1}, 32)}
	authority := &fixtureAuthority{}
	f := fixture{store: &Store{DB: db.DB, Engine: engine, Keys: keys, Authority: authority}, peer: peer, project: pid, function: fn, config: config, keys: keys, authority: authority, wrap: keys.key}
	if withSecret {
		f.secret, f.version = f.addSecret(t, "VAULT_NAME", "TOKEN", []byte("synthetic-tenant-value-🙂"), 1)
	}
	if application {
		all := append([]core.Migration{}, keysMigration.All...)
		all = append(all, authMigration.All[:4]...)
		all = append(all, extMigration.All...)
		all = append(all, authMigration.All[4:]...)
		if err := core.NewRunner(db).Run(ctx, all); err != nil {
			t.Fatal(err)
		}
		f.key = id(`INSERT INTO api_keys(project_id,name,created_by,key_prefix,key_hash,permissions,trusted_server) VALUES($1,'W11 fixture',$2,'fixture',repeat('b',64),'["write","functions:invoke"]',false) RETURNING id`, pid, owner)
		f.user = id(`INSERT INTO auth_users(project_id,public_id,provider) VALUES($1,'usr_w11_fixture','email') RETURNING id`, pid)
		if _, err := db.Exec(`UPDATE functions_executions SET actor_type='application',actor_key_id=$2,subject_id=$3 WHERE id=$1`, eid, f.key, f.user.String()); err != nil {
			t.Fatal(err)
		}
	}
	f.lease, err = engine.Claim(ctx, peer, workerengine.ClaimRequest{Pool: "execution", ClaimRequestID: uuid.New(), RuntimeIDs: []string{"secrets-fixture"}})
	if err != nil || f.lease == nil {
		t.Fatal("native claim", err)
	}
	return f
}
func (f fixture) addSecret(t *testing.T, vaultName, alias string, plain []byte, number int64) (uuid.UUID, uuid.UUID) {
	t.Helper()
	db := f.store.DB
	var secret, version uuid.UUID
	if err := db.QueryRow(`INSERT INTO functions_secrets(project_id,environment,name) VALUES($1,'development',$2) RETURNING id`, f.project, vaultName).Scan(&secret); err != nil {
		t.Fatal(err)
	}
	sealer, err := management.NewDedicatedKeys("retained-fixture", f.wrap, bytes.Repeat([]byte{2}, 32))
	if err != nil {
		t.Fatal(err)
	}
	c, w, n, err := sealer.Seal(context.Background(), security.SecretBinding{ProjectID: f.project, Environment: "development", SecretID: secret, Version: number, KeyID: "retained-fixture"}, plain)
	if err != nil {
		t.Fatal(err)
	}
	if err = db.QueryRow(`INSERT INTO functions_secret_versions(project_id,environment,secret_id,number,ciphertext,wrapped_key,nonce,key_id) VALUES($1,'development',$2,$3,$4,$5,$6,'retained-fixture') RETURNING id`, f.project, secret, number, c, w, n).Scan(&version); err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(`INSERT INTO functions_secret_refs(project_id,environment,configuration_id,secret_id,version_id,name) VALUES($1,'development',$2,$3,$4,$5)`, f.project, f.config, secret, version, alias); err != nil {
		t.Fatal(err)
	}
	return secret, version
}
func (f fixture) resolve() (Material, error) {
	return f.store.Resolve(context.Background(), f.peer, f.lease.JobID, workerengine.Proof{LeaseID: f.lease.LeaseID, Generation: f.lease.Generation, LeaseToken: f.lease.LeaseToken})
}
func TestAssignedSecretsActualCipherPinnedAliasAndDestroy(t *testing.T) {
	f := setup(t)
	m, err := f.resolve()
	if err != nil || len(m.Bindings) != 1 || m.Bindings[0].Name != "TOKEN" || m.Bindings[0].VersionID != f.version || string(m.Bindings[0].Value) != "synthetic-tenant-value-🙂" {
		t.Fatal("qualified assigned secret resolution failed")
	}
	raw, err := json.Marshal(m)
	if err != nil || bytes.Contains(raw, []byte("synthetic-tenant-value")) || !bytes.Contains(raw, []byte(`"value_base64":"`)) {
		t.Fatal("base64-only canonical wire failed")
	}
	clear(raw)
	held := m.Bindings[0].Value
	m.Destroy()
	if len(m.Bindings) != 0 || !bytes.Equal(held, make([]byte, len(held))) {
		t.Fatal("secret memory not cleared")
	}
	// Vault active/latest pointer never redirects an immutable configuration ref.
	if _, err = f.store.DB.Exec(`UPDATE functions_secrets SET active_version_id=NULL WHERE id=$1`, f.secret); err != nil {
		t.Fatal(err)
	}
	m, err = f.resolve()
	if err != nil || m.Bindings[0].VersionID != f.version {
		t.Fatal("pinned version replaced by latest")
	}
	m.Destroy()
}
func TestAssignedSecretsRejectsRevocationTamperingAndCurrentAncestry(t *testing.T) {
	for _, mode := range []string{"secret-revoked", "version-revoked", "tampered-cipher", "tampered-wrap", "epoch", "foreign-peer", "wrong-token", "env-collision", "reserved-name", "missing-keys", "missing-authority", "denied-authority", "mutated-scope", "rotated-key"} {
		t.Run(mode, func(t *testing.T) {
			f := setup(t)
			q := ""
			var args []any
			switch mode {
			case "secret-revoked":
				q = `UPDATE functions_secrets SET revoked=true WHERE id=$1`
				args = []any{f.secret}
			case "version-revoked":
				q = `UPDATE functions_secret_versions SET revoked=true WHERE id=$1`
				args = []any{f.version}
			case "tampered-cipher":
				q = `UPDATE functions_secret_versions SET ciphertext=decode(repeat('00',30),'hex') WHERE id=$1`
				args = []any{f.version}
			case "tampered-wrap":
				q = `UPDATE functions_secret_versions SET wrapped_key=decode(repeat('00',61),'hex') WHERE id=$1`
				args = []any{f.version}
			case "epoch":
				q = `UPDATE functions_functions SET policy_epoch=policy_epoch+1 WHERE id=$1`
				args = []any{f.function}
			case "foreign-peer":
				f.peer.ID = uuid.New()
			case "wrong-token":
				f.lease.LeaseToken = strings.Repeat("z", 32)
			case "env-collision":
				q = `UPDATE functions_secret_refs SET name='ENV_TOKEN' WHERE configuration_id=$1`
				args = []any{f.config}
			case "reserved-name":
				q = `UPDATE functions_secret_refs SET name='SUPERSO_TOKEN' WHERE configuration_id=$1`
				args = []any{f.config}
			case "missing-keys":
				f.store.Keys = nil
			case "missing-authority":
				f.store.Authority = nil
			case "denied-authority":
				f.authority.denied = true
			case "mutated-scope":
				f.authority.mutateScope = true
			case "rotated-key":
				f.keys.rotate = true
			}
			if q != "" {
				if _, err := f.store.DB.Exec(q, args...); err != nil {
					t.Fatal(err)
				}
			}
			m, err := f.resolve()
			if err == nil || len(m.Bindings) != 0 {
				m.Destroy()
				t.Fatal("unqualified secret release accepted", mode)
			}
		})
	}
}
func TestAssignedSecretsPostIORevocationAndTimeoutNeverReturnBytes(t *testing.T) {
	for _, mode := range []string{"version", "config", "timeout"} {
		t.Run(mode, func(t *testing.T) {
			f := setup(t)
			f.authority.hook = func(ctx context.Context, tx *sql.Tx, n int) error {
				if n != 2 {
					return nil
				}
				switch mode {
				case "version":
					_, err := tx.ExecContext(ctx, `UPDATE functions_secret_versions SET revoked=true WHERE id=$1`, f.version)
					return err
				case "config":
					_, err := tx.ExecContext(ctx, `UPDATE functions_configurations SET content_hash=repeat('a',64) WHERE id=$1`, f.config)
					return err
				default:
					select {
					case <-ctx.Done():
						return ctx.Err()
					case <-time.After(1100 * time.Millisecond):
						return nil
					}
				}
			}
			m, err := f.resolve()
			if err == nil || len(m.Bindings) != 0 {
				m.Destroy()
				t.Fatal("postIO stale secret returned")
			}
			var revoked bool
			if mode == "version" {
				if err = f.store.DB.QueryRow(`SELECT revoked FROM functions_secret_versions WHERE id=$1`, f.version).Scan(&revoked); err != nil || revoked {
					t.Fatal("failed release mutated committed vault state")
				}
			}
		})
	}
}
func TestAssignedSecretsBoundedAggregateAndForbiddenPools(t *testing.T) {
	f := setup(t)
	for _, pool := range []string{"build", "readiness"} {
		peer := f.peer
		peer.Pool = pool
		if m, err := f.store.Resolve(context.Background(), peer, f.lease.JobID, workerengine.Proof{}); !errors.Is(err, workerengine.ErrDenied) || len(m.Bindings) != 0 {
			t.Fatal("nonexecution secret access")
		}
	}
	// Four 16KiB values plus the existing fixture exceed the 64KiB aggregate.
	for i, name := range []string{"ONE", "TWO", "THREE", "FOUR"} {
		f.addSecret(t, "VAULT_"+name, name, bytes.Repeat([]byte{byte('a' + i)}, 16384), 1)
	}
	if m, err := f.resolve(); err == nil || len(m.Bindings) != 0 {
		m.Destroy()
		t.Fatal("aggregate secret limit not enforced")
	}
}

func TestAssignedSecretsCurrentNativeApplicationIdentity(t *testing.T) {
	f := setupWithActor(t, true)
	m, err := f.resolve()
	if err != nil {
		t.Fatal("current native application actor denied")
	}
	m.Destroy()
	if _, err = f.store.DB.Exec(`UPDATE auth_users SET disabled=true WHERE id=$1`, f.user); err != nil {
		t.Fatal(err)
	}
	if m, err = f.resolve(); err == nil || len(m.Bindings) != 0 {
		m.Destroy()
		t.Fatal("disabled subject secret access")
	}
	if _, err = f.store.DB.Exec(`UPDATE auth_users SET disabled=false WHERE id=$1`, f.user); err != nil {
		t.Fatal(err)
	}
	if _, err = f.store.DB.Exec(`UPDATE api_keys SET permissions='["read","functions:read-execution"]' WHERE id=$1`, f.key); err != nil {
		t.Fatal(err)
	}
	if m, err = f.resolve(); err == nil || len(m.Bindings) != 0 {
		m.Destroy()
		t.Fatal("read-only scope secret access")
	}
}

func TestAssignedSecretsQualificationCannotMutateNativePolicy(t *testing.T) {
	for _, mode := range []string{"first-config", "post-grant", "post-quota"} {
		t.Run(mode, func(t *testing.T) {
			f := setup(t)
			if mode == "post-grant" {
				if _, err := f.store.DB.Exec(`INSERT INTO functions_grants(project_id,environment,configuration_id,service,actions,resources,mode,limits) VALUES($1,'development',$2,'database','["database.read"]','["items"]','service','{"max_calls":10,"max_bytes":1024}')`, f.project, f.config); err != nil {
					t.Fatal(err)
				}
			}
			f.authority.hook = func(ctx context.Context, tx *sql.Tx, n int) error {
				if mode == "first-config" && n == 1 {
					_, err := tx.ExecContext(ctx, `UPDATE functions_configurations SET content_hash=repeat('a',64) WHERE id=$1`, f.config)
					return err
				}
				if n != 2 {
					return nil
				}
				if mode == "post-grant" {
					_, err := tx.ExecContext(ctx, `UPDATE functions_grants SET mode='caller' WHERE configuration_id=$1`, f.config)
					return err
				}
				if mode == "post-quota" {
					_, err := tx.ExecContext(ctx, `UPDATE functions_quotas SET reserved_storage_bytes=reserved_storage_bytes+1 WHERE project_id=$1`, f.project)
					return err
				}
				return nil
			}
			m, err := f.resolve()
			if err == nil || len(m.Bindings) != 0 {
				m.Destroy()
				t.Fatal("qualification callback altered native immutable authority")
			}
			if mode == "first-config" && f.keys.calls != 0 {
				t.Fatal("first callback mutation reached decryption")
			}
		})
	}
}

func TestAssignedSecretsEmptyConfigurationStillRequiresQualifiedProviders(t *testing.T) {
	f := setupWithOptions(t, false, false)
	m, err := f.resolve()
	if err != nil || m.Bindings == nil || len(m.Bindings) != 0 || f.keys.calls != 0 {
		t.Fatal("empty assigned material invalid")
	}
	m.Destroy()
	f.store.Authority = nil
	if m, err = f.resolve(); err == nil || len(m.Bindings) != 0 {
		t.Fatal("empty config bypassed qualification")
	}
}

func TestGuestSigningKeyCollisionDeniedForAllActors(t *testing.T) {
	for _, application := range []bool{false, true} {
		f := setupWithActor(t, application)
		if _, err := f.store.DB.Exec("INSERT INTO functions_triggers(project_id,environment,function_id,name,type,enabled,revision,http_secret_version_id) VALUES($1,'development',$2,'collision','signed_http',true,1,$3)", f.project, f.function, f.version); err != nil {
			t.Fatal(err)
		}
		if m, e := f.resolve(); e == nil || len(m.Bindings) != 0 || f.authority.calls != 0 {
			t.Fatal("signing family release")
		}
	}
}
