package management_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"strings"
	"superso.io/core/internal/database"
	coremigrations "superso.io/core/internal/migrations"
	adminmigrations "superso.io/core/internal/modules/admin/migrations"
	apikeymigrations "superso.io/core/internal/modules/apikey/migrations"
	fncursor "superso.io/core/internal/modules/functions/cursor"
	"superso.io/core/internal/modules/functions/management"
	functionsmigrations "superso.io/core/internal/modules/functions/migrations"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	"superso.io/core/internal/modules/functions/security"
	projectmigrations "superso.io/core/internal/modules/project/migrations"
	"sync"
	"testing"
)

type fixture struct {
	db                *database.DB
	store             *management.Store
	p                 management.Principal
	function, runtime uuid.UUID
	wrap              []byte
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
	owner := id(`INSERT INTO admins(username,email,password_hash,full_name) VALUES('management','management@example.invalid','fixture','Fixture') RETURNING id`)
	project := id(`INSERT INTO projects(developer_id,name,slug) VALUES($1,'Fixture','fixture') RETURNING id`, owner)
	runtime := id(`INSERT INTO functions_runtimes(runtime_key,language,toolchain_version,image_digest,adapter_digest,os,arch,protocol,capabilities,status,family) VALUES('js-fixture','javascript','fixture',repeat('0',64),repeat('1',64),'linux','arm64','superso.functions/1','{}','qualified','node') RETURNING id`)
	function := id(`INSERT INTO functions_functions(project_id,environment,name,runtime_id,state) VALUES($1,'development','fixture',$2,'draft') RETURNING id`, project, runtime)
	wrap, mac := make([]byte, 32), make([]byte, 32)
	if _, e := rand.Read(wrap); e != nil {
		t.Fatal(e)
	}
	if _, e := rand.Read(mac); e != nil {
		t.Fatal(e)
	}
	custody, e := management.NewDedicatedKeys("fixture-only-key", wrap, mac)
	if e != nil {
		t.Fatal(e)
	}
	signer, e := fncursor.New(make([]byte, 32))
	if e != nil {
		t.Fatal(e)
	}
	return fixture{db: db, store: &management.Store{DB: db.DB, Custody: custody, Cursors: signer}, p: management.Principal{ProjectID: project, DeveloperID: owner}, function: function, runtime: runtime, wrap: wrap}
}
func request() management.ConfigurationCreate {
	return management.ConfigurationCreate{EnvironmentVariables: map[string]string{"GREETING": "hello"}, Secrets: []management.SecretBinding{}, Grants: []management.Grant{}, Limits: management.ResourceLimits{MemoryMiB: 256, CPUMillis: 500, DeadlineSeconds: 30, TmpMiB: 64}, InvocationPolicy: management.InvocationPolicy{Mode: "authenticated", AllowedKeyIDs: []uuid.UUID{}, MaxPerMinute: 60}, RetryPolicy: management.RetryPolicy{Mode: "none", MaxAttempts: 1, SideEffects: "none"}}
}
func sameJSON(t *testing.T, a, b any) {
	t.Helper()
	left, e := json.Marshal(a)
	if e != nil {
		t.Fatal(e)
	}
	right, e := json.Marshal(b)
	if e != nil {
		t.Fatal(e)
	}
	if !bytes.Equal(left, right) {
		t.Fatal("public immutable projections differ")
	}
}

func TestWriteOnlySecretsImmutableConfigurationAndRevocation(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	value := []byte("fixture-sensitive-value-never-returned-or-audited")
	without := management.Store{DB: f.db.DB}
	if _, e := without.CreateSecret(ctx, f.p, uuid.New(), "TOKEN", value); !errors.Is(e, management.ErrUnavailable) {
		t.Fatalf("missing custody did not deny: %v", e)
	}
	key := uuid.New()
	secret, e := f.store.CreateSecret(ctx, f.p, key, "TOKEN", value)
	if e != nil {
		t.Fatal(e)
	}
	again, e := f.store.CreateSecret(ctx, f.p, key, "TOKEN", value)
	if e != nil {
		t.Fatal(e)
	}
	sameJSON(t, secret, again)
	if _, e = f.store.CreateSecret(ctx, f.p, key, "TOKEN", []byte("different-fixture-value")); !errors.Is(e, management.ErrConflict) {
		t.Fatalf("secret key/body conflict: %v", e)
	}
	versions, e := f.store.ListSecretVersions(ctx, f.p, secret.ID, management.ListOptions{})
	if e != nil || len(versions.Items) != 1 {
		t.Fatalf("initial versions=%d err=%v", len(versions.Items), e)
	}
	first := versions.Items[0]
	var ciphertext, wrapped, nonce []byte
	var keyID string
	if e = f.db.QueryRow(`SELECT ciphertext,wrapped_key,nonce,key_id FROM functions_secret_versions WHERE id=$1`, first.ID).Scan(&ciphertext, &wrapped, &nonce, &keyID); e != nil {
		t.Fatal(e)
	}
	if bytes.Contains(ciphertext, value) || bytes.Contains(wrapped, value) {
		t.Fatal("plaintext in encrypted columns")
	}
	// Verify actual authenticated envelope encryption, including independent wrap AAD.
	binding := security.SecretBinding{ProjectID: f.p.ProjectID, Environment: "development", SecretID: secret.ID, Version: first.Number, KeyID: keyID}
	wrapBinding := binding
	wrapBinding.KeyID = "wrap:" + keyID
	dataKey, e := security.OpenSecret(f.wrap, wrapped, wrapBinding)
	if e != nil {
		t.Fatal("wrapped data key did not authenticate")
	}
	defer clear(dataKey)
	blob := append(append([]byte{1}, nonce...), ciphertext...)
	decoded, e := security.OpenSecret(dataKey, blob, binding)
	if e != nil || !bytes.Equal(decoded, value) {
		t.Fatal("secret ciphertext did not authenticate")
	}
	clear(decoded)
	wrongBinding := binding
	wrongBinding.ProjectID = uuid.New()
	if _, e = security.OpenSecret(dataKey, blob, wrongBinding); e == nil {
		t.Fatal("ciphertext crossed tenant AAD")
	}
	rotateKey := uuid.New()
	second, e := f.store.RotateSecret(ctx, f.p, rotateKey, secret.ID, []byte("replacement-fixture-value"))
	if e != nil || second.Number != 2 {
		t.Fatalf("rotation number=%d err=%v", second.Number, e)
	}
	replayed, e := f.store.RotateSecret(ctx, f.p, rotateKey, secret.ID, []byte("replacement-fixture-value"))
	if e != nil {
		t.Fatal(e)
	}
	sameJSON(t, second, replayed)
	req := request()
	req.Secrets = []management.SecretBinding{{Name: "FUNCTION_TOKEN", SecretID: secret.ID, VersionID: first.ID}}
	configKey := uuid.New()
	config, e := f.store.CreateConfiguration(ctx, f.p, configKey, f.function, req)
	if e != nil || config.Revision != 1 {
		t.Fatalf("configuration revision=%d err=%v", config.Revision, e)
	}
	replay, e := f.store.CreateConfiguration(ctx, f.p, configKey, f.function, req)
	if e != nil {
		t.Fatal(e)
	}
	sameJSON(t, config, replay)
	req.EnvironmentVariables["GREETING"] = "updated"
	next, e := f.store.CreateConfiguration(ctx, f.p, uuid.New(), f.function, req)
	if e != nil || next.Revision != 2 {
		t.Fatalf("new configuration: revision=%d err=%v", next.Revision, e)
	}
	retained, e := f.store.GetConfiguration(ctx, f.p, f.function, config.ID)
	if e != nil {
		t.Fatal(e)
	}
	sameJSON(t, config, retained)
	if retained.Secrets[0].VersionID != first.ID {
		t.Fatal("rotation changed pinned secret version")
	}
	var original []byte
	if e = f.db.QueryRow(`SELECT ciphertext FROM functions_secret_versions WHERE id=$1`, first.ID).Scan(&original); e != nil || !bytes.Equal(original, ciphertext) {
		t.Fatal("rotation changed immutable ciphertext")
	}
	// Construct real persisted references for emergency revocation. No source runs.
	id := func(q string, args ...any) uuid.UUID {
		t.Helper()
		var id uuid.UUID
		if e := f.db.QueryRow(q, args...).Scan(&id); e != nil {
			t.Fatal(e)
		}
		return id
	}
	object := id(`INSERT INTO functions_objects(project_id,environment,kind,storage_key,sha256,size_bytes,state) VALUES($1,'development','artifact','fixture-artifact',repeat('2',64),1,'verified') RETURNING id`, f.p.ProjectID)
	source := id(`INSERT INTO functions_sources(project_id,environment,function_id,object_id,manifest,state) VALUES($1,'development',$2,$3,'{}','validated') RETURNING id`, f.p.ProjectID, f.function, object)
	build := id(`INSERT INTO functions_builds(project_id,environment,function_id,source_id,runtime_id,state,deadline_at) VALUES($1,'development',$2,$3,$4,'succeeded',now()+interval '1 hour') RETURNING id`, f.p.ProjectID, f.function, source, f.runtime)
	version := id(`INSERT INTO functions_versions(project_id,environment,function_id,build_id,runtime_id,object_id,number,manifest) VALUES($1,'development',$2,$3,$4,$5,1,'{}') RETURNING id`, f.p.ProjectID, f.function, build, f.runtime, object)
	deployment := id(`INSERT INTO functions_deployments(project_id,environment,function_id,version_id,configuration_id,state,activation_generation) VALUES($1,'development',$2,$3,$4,'active',1) RETURNING id`, f.p.ProjectID, f.function, version, config.ID)
	if _, e = f.db.Exec(`UPDATE functions_functions SET active_deployment_id=$2,enabled=true,state='enabled',generation=1 WHERE id=$1`, f.function, deployment); e != nil {
		t.Fatal(e)
	}
	execution := id(`INSERT INTO functions_executions(project_id,environment,function_id,deployment_id,actor_type,state,deadline_at) VALUES($1,'development',$2,$3,'owner','running',now()+interval '1 hour') RETURNING id`, f.p.ProjectID, f.function, deployment)
	if _, e = f.store.DeleteSecret(ctx, f.p, uuid.New(), secret.ID); !errors.Is(e, management.ErrConflict) {
		t.Fatalf("referenced secret delete: %v", e)
	}
	// Revocation requires no custody availability; it uses only safe metadata.
	revokeKey := uuid.New()
	ack, e := without.RevokeSecretVersion(ctx, f.p, revokeKey, secret.ID, first.ID, "fixture revoke")
	if e != nil || !ack.Accepted {
		t.Fatalf("revoke: %+v %v", ack, e)
	}
	if _, e = without.RevokeSecretVersion(ctx, f.p, revokeKey, secret.ID, first.ID, "fixture revoke"); e != nil {
		t.Fatal(e)
	}
	var epoch int
	var canceled bool
	if e = f.db.QueryRow(`SELECT f.policy_epoch,e.cancel_requested_at IS NOT NULL FROM functions_functions f JOIN functions_executions e ON e.function_id=f.id WHERE e.id=$1`, execution).Scan(&epoch, &canceled); e != nil || epoch != 1 || !canceled {
		t.Fatalf("revoke fence epoch=%d canceled=%t err=%v", epoch, canceled, e)
	}
	if _, e = f.store.CreateConfiguration(ctx, f.p, uuid.New(), f.function, req); !errors.Is(e, management.ErrInvalid) {
		t.Fatalf("revoked reference accepted: %v", e)
	}
	secretAfter, e := f.store.GetSecret(ctx, f.p, secret.ID)
	if e != nil || secretAfter.ActiveVersionID == nil || *secretAfter.ActiveVersionID != second.ID {
		t.Fatal("revoking old version changed newer active version")
	}
	wrong := f.p
	wrong.DeveloperID = uuid.New()
	if _, e = f.store.GetSecret(ctx, wrong, secret.ID); !errors.Is(e, management.ErrNotFound) {
		t.Fatalf("foreign owner metadata: %v", e)
	}
	// Public metadata, audit, idempotency replies and hashes contain no raw value.
	for _, projection := range []any{secret, first, second, config, retained, secretAfter} {
		b, _ := json.Marshal(projection)
		if bytes.Contains(b, value) || bytes.Contains(b, []byte("ciphertext")) || bytes.Contains(b, []byte("wrapped_key")) || bytes.Contains(b, []byte("nonce")) {
			t.Fatal("sensitive field in public projection")
		}
	}
	var metadata string
	if e = f.db.QueryRow(`SELECT coalesce(string_agg(metadata::text,''),'') FROM functions_audit`).Scan(&metadata); e != nil {
		t.Fatal(e)
	}
	if strings.Contains(metadata, string(value)) {
		t.Fatal("secret value in audit")
	}
	if e = f.db.QueryRow(`SELECT coalesce(string_agg(response_metadata::text||request_hash,''),'') FROM functions_idempotency`).Scan(&metadata); e != nil {
		t.Fatal(e)
	}
	if strings.Contains(metadata, string(value)) {
		t.Fatal("secret value in cached reply")
	}
	unused, e := f.store.CreateSecret(ctx, f.p, uuid.New(), "UNUSED", []byte("unreferenced-fixture"))
	if e != nil {
		t.Fatal(e)
	}
	deleteKey := uuid.New()
	operation, e := without.DeleteSecret(ctx, f.p, deleteKey, unused.ID)
	if e != nil || operation.State != "pending" || operation.Kind != "secret_delete" {
		t.Fatalf("pending delete: %+v %v", operation, e)
	}
	sameOperation, e := without.DeleteSecret(ctx, f.p, deleteKey, unused.ID)
	if e != nil {
		t.Fatal(e)
	}
	sameJSON(t, operation, sameOperation)
	if _, e = f.store.GetSecret(ctx, f.p, unused.ID); !errors.Is(e, management.ErrNotFound) {
		t.Fatalf("deleted secret visible: %v", e)
	}
}

func TestConfigurationBoundsPaginationAndConcurrentRevisions(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	req := request()
	var wg sync.WaitGroup
	revisions := make(chan int64, 4)
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			config, e := f.store.CreateConfiguration(ctx, f.p, uuid.New(), f.function, req)
			if e != nil {
				t.Errorf("concurrent config: %v", e)
				return
			}
			revisions <- config.Revision
		}()
	}
	wg.Wait()
	close(revisions)
	seen := map[int64]bool{}
	for revision := range revisions {
		seen[revision] = true
	}
	if len(seen) != 4 {
		t.Fatalf("unique revisions=%d", len(seen))
	}
	first, e := f.store.ListConfigurations(ctx, f.p, f.function, management.ListOptions{Limit: 1})
	if e != nil || len(first.Items) != 1 || !first.Page.HasMore || first.Page.NextCursor == nil {
		t.Fatalf("first page %+v %v", first.Page, e)
	}
	next, e := f.store.ListConfigurations(ctx, f.p, f.function, management.ListOptions{Limit: 1, Cursor: *first.Page.NextCursor})
	if e != nil || next.Items[0].ID == first.Items[0].ID {
		t.Fatalf("keyset page: %v", e)
	}
	if _, e = f.store.ListConfigurations(ctx, f.p, f.function, management.ListOptions{Limit: 1, Cursor: *first.Page.NextCursor, Sort: "created_at"}); !errors.Is(e, management.ErrInvalid) {
		t.Fatalf("cursor rebound: %v", e)
	}
	cases := []struct {
		name string
		edit func(*management.ConfigurationCreate)
		want error
	}{
		{"reserved env", func(r *management.ConfigurationCreate) { r.EnvironmentVariables["SUPERSO_TOKEN"] = "x" }, management.ErrInvalid},
		{"encoded env bytes", func(r *management.ConfigurationCreate) {
			for _, k := range []string{"AA", "BB", "CC", "DD", "EE"} {
				r.EnvironmentVariables[k] = strings.Repeat("\n", 4000)
			}
		}, management.ErrInvalid},
		{"NUL env value", func(r *management.ConfigurationCreate) { r.EnvironmentVariables["BAD"] = "embedded\x00NUL" }, management.ErrInvalid},
		{"unicode bytes", func(r *management.ConfigurationCreate) {
			r.EnvironmentVariables["UNICODE"] = strings.Repeat("界", 2000)
		}, management.ErrInvalid},
		{"anonymous", func(r *management.ConfigurationCreate) { r.InvocationPolicy.Mode = "anonymous" }, management.ErrUnavailable},
		{"server no allowlist", func(r *management.ConfigurationCreate) { r.InvocationPolicy.Mode = "server" }, management.ErrInvalid},
		{"memory cap", func(r *management.ConfigurationCreate) { r.Limits.MemoryMiB = 513 }, management.ErrInvalid},
		{"future capability", func(r *management.ConfigurationCreate) {
			r.Grants = []management.Grant{{Service: "payment", Actions: []string{"payment.charge"}, Resources: []string{"payment/gateways/x"}, Mode: "service", MaxCalls: 1}}
		}, management.ErrUnavailable},
		{"unqualified ceiling", func(r *management.ConfigurationCreate) {
			r.Grants = []management.Grant{{Service: "database", Actions: []string{"database.document.get"}, Resources: []string{"database/collections/posts"}, Mode: "caller", MaxCalls: 1}}
		}, management.ErrUnavailable},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			candidate := request()
			tc.edit(&candidate)
			if _, e := f.store.CreateConfiguration(ctx, f.p, uuid.New(), f.function, candidate); !errors.Is(e, tc.want) {
				t.Fatalf("want %v got %v", tc.want, e)
			}
		})
	}
	// Aggregate plaintext size is derived from authenticated envelope byte lengths;
	// creating a configuration never retrieves/decrypts a secret value.
	aggregate := request()
	for _, name := range []string{"ONE", "TWO", "THREE", "FOUR", "FIVE"} {
		secret, e := f.store.CreateSecret(ctx, f.p, uuid.New(), name, bytes.Repeat([]byte{'x'}, 16384))
		if e != nil {
			t.Fatal(e)
		}
		aggregate.Secrets = append(aggregate.Secrets, management.SecretBinding{Name: name, SecretID: secret.ID, VersionID: *secret.ActiveVersionID})
	}
	if _, e = f.store.CreateConfiguration(ctx, f.p, uuid.New(), f.function, aggregate); !errors.Is(e, management.ErrInvalid) {
		t.Fatalf("aggregate secret cap: %v", e)
	}
	aggregate.Secrets = aggregate.Secrets[:4]
	if _, e = f.store.CreateConfiguration(ctx, f.p, uuid.New(), f.function, aggregate); e != nil {
		t.Fatalf("exact aggregate boundary: %v", e)
	}
	if _, e = f.store.CreateSecret(ctx, f.p, uuid.New(), "UNICODE", []byte(strings.Repeat("界", 6000))); !errors.Is(e, management.ErrInvalid) {
		t.Fatalf("individual byte cap: %v", e)
	}
	secrets, e := f.store.ListSecrets(ctx, f.p, management.ListOptions{Limit: 2})
	if e != nil || len(secrets.Items) != 2 || !secrets.Page.HasMore {
		t.Fatalf("secret page %v", e)
	}
	other, e := f.store.ListSecrets(ctx, f.p, management.ListOptions{Limit: 2, Cursor: *secrets.Page.NextCursor})
	if e != nil || other.Items[0].ID == secrets.Items[0].ID {
		t.Fatalf("secret page next: %v", e)
	}
	if _, e = f.store.ListSecrets(ctx, f.p, management.ListOptions{Search: "\x00"}); !errors.Is(e, management.ErrInvalid) {
		t.Fatalf("NUL search should fail validation: %v", e)
	}
	// A foreign project with valid metadata cannot pin this project's version.
	var foreign uuid.UUID
	if e = f.db.QueryRow(`INSERT INTO projects(developer_id,name,slug) VALUES($1,'Foreign','foreign') RETURNING id`, f.p.DeveloperID).Scan(&foreign); e != nil {
		t.Fatal(e)
	}
	var foreignFunction uuid.UUID
	if e = f.db.QueryRow(`INSERT INTO functions_functions(project_id,environment,name,runtime_id,state) VALUES($1,'development','foreign',$2,'draft') RETURNING id`, foreign, f.runtime).Scan(&foreignFunction); e != nil {
		t.Fatal(e)
	}
	otherPrincipal := management.Principal{ProjectID: foreign, DeveloperID: f.p.DeveloperID}
	cross := request()
	cross.Secrets = aggregate.Secrets[:1]
	if _, e = f.store.CreateConfiguration(ctx, otherPrincipal, uuid.New(), foreignFunction, cross); !errors.Is(e, management.ErrInvalid) {
		t.Fatalf("cross-project pin: %v", e)
	}
}

func TestStrictConfigurationDecoding(t *testing.T) {
	good, _ := json.Marshal(request())
	if _, e := management.DecodeConfiguration(good); e != nil {
		t.Fatal(e)
	}
	for _, bad := range []string{`{}`, strings.Replace(string(good), `"environment_variables":{"GREETING":"hello"}`, `"environment_variables":{"GREETING":null}`, 1), strings.Replace(string(good), `"tmp_mib":64`, `"tmp_mib":64,"tmp_mib":64`, 1), strings.Replace(string(good), `"grants":[]`, `"grants":[{"service":"database","actions":["database.document.get"],"resources":["database/collections/posts"],"mode":"caller","limits":{"max_bytes":0}}]`, 1)} {
		if _, e := management.DecodeConfiguration([]byte(bad)); e == nil {
			t.Fatal("malformed configuration accepted")
		}
	}
}

var _ management.GrantValidator = func(context.Context, *sql.Tx, management.Principal, string, []management.Grant) error {
	return management.ErrUnavailable
}

func TestConfigurationKeyAllowlistAndQualifiedGrantHook(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	var keyID uuid.UUID
	if e := f.db.QueryRow(`INSERT INTO api_keys(project_id,name,created_by,key_prefix,key_hash,permissions,trusted_server) VALUES($1,'Fixture',$2,'fixture','fixture-key-hash','["write","functions:invoke"]',false) RETURNING id`, f.p.ProjectID, f.p.DeveloperID).Scan(&keyID); e != nil {
		t.Fatal(e)
	}
	req := request()
	req.InvocationPolicy.Mode = "server"
	req.InvocationPolicy.AllowedKeyIDs = []uuid.UUID{keyID}
	if _, e := f.store.CreateConfiguration(ctx, f.p, uuid.New(), f.function, req); !errors.Is(e, management.ErrInvalid) {
		t.Fatalf("ordinary key used in server policy: %v", e)
	}
	if _, e := f.db.Exec(`UPDATE api_keys SET trusted_server=true WHERE id=$1`, keyID); e != nil {
		t.Fatal(e)
	}
	if _, e := f.store.CreateConfiguration(ctx, f.p, uuid.New(), f.function, req); e != nil {
		t.Fatalf("explicit server-only allowlist: %v", e)
	}
	if _, e := f.db.Exec(`UPDATE api_keys SET permissions='["write"]' WHERE id=$1`, keyID); e != nil {
		t.Fatal(e)
	}
	if _, e := f.store.CreateConfiguration(ctx, f.p, uuid.New(), f.function, req); !errors.Is(e, management.ErrInvalid) {
		t.Fatalf("legacy write without exact scope: %v", e)
	}
	if _, e := f.db.Exec(`UPDATE api_keys SET permissions='["write","functions:invoke"]',is_active=false WHERE id=$1`, keyID); e != nil {
		t.Fatal(e)
	}
	if _, e := f.store.CreateConfiguration(ctx, f.p, uuid.New(), f.function, req); !errors.Is(e, management.ErrInvalid) {
		t.Fatalf("revoked allowlist key: %v", e)
	}
	// This hook verifies only a static fixture predicate, not real service ceilings.
	calls := 0
	f.store.ValidateGrants = func(_ context.Context, _ *sql.Tx, p management.Principal, env string, grants []management.Grant) error {
		calls++
		if p != f.p || env != "development" || len(grants) != 1 || grants[0].Resources[0] != "database/collections/posts" {
			return management.ErrUnavailable
		}
		return nil
	}
	req = request()
	req.Grants = []management.Grant{{Service: "database", Actions: []string{"database.document.get"}, Resources: []string{"database/collections/posts"}, Mode: "caller", MaxCalls: 3, Limits: management.GrantLimits{MaxBytes: 1024}}}
	config, e := f.store.CreateConfiguration(ctx, f.p, uuid.New(), f.function, req)
	if e != nil || calls != 1 {
		t.Fatalf("fixture grant validation calls=%d err=%v", calls, e)
	}
	got, e := f.store.GetConfiguration(ctx, f.p, f.function, config.ID)
	if e != nil {
		t.Fatal(e)
	}
	sameJSON(t, config, got)
	// Unsupported service/action combinations cannot reach even an accepting hook.
	req.Grants[0].Actions = []string{"payment.charge"}
	if _, e = f.store.CreateConfiguration(ctx, f.p, uuid.New(), f.function, req); !errors.Is(e, management.ErrInvalid) || calls != 1 {
		t.Fatalf("prefix mismatch reached qualified hook calls=%d err=%v", calls, e)
	}
}

type countingCustody struct {
	inner                         management.Custody
	macCalls, sealCalls, keyCalls int
}

func (c *countingCustody) KeyID() string { c.keyCalls++; return c.inner.KeyID() }
func (c *countingCustody) RequestMAC(ctx context.Context, b []byte) (string, error) {
	c.macCalls++
	return c.inner.RequestMAC(ctx, b)
}
func (c *countingCustody) Seal(ctx context.Context, b security.SecretBinding, value []byte) ([]byte, []byte, []byte, error) {
	c.sealCalls++
	return c.inner.Seal(ctx, b, value)
}
func TestProjectAuthorizationPrecedesSecretCustody(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	counter := &countingCustody{inner: f.store.Custody}
	f.store.Custody = counter
	foreign := f.p
	foreign.DeveloperID = uuid.New()
	if _, e := f.store.CreateSecret(ctx, foreign, uuid.New(), "DENIED", []byte("fixture-only-value")); !errors.Is(e, management.ErrNotFound) {
		t.Fatalf("foreign owner: %v", e)
	}
	if counter.macCalls != 0 || counter.sealCalls != 0 || counter.keyCalls != 0 {
		t.Fatal("foreign request reached custody")
	}
	missing := management.Store{DB: f.db.DB}
	if _, e := missing.CreateSecret(ctx, foreign, uuid.New(), "DENIED", []byte("fixture-only-value")); !errors.Is(e, management.ErrNotFound) {
		t.Fatalf("missing custody masked foreign owner: %v", e)
	}
	if _, e := missing.CreateSecret(ctx, f.p, uuid.New(), "UNAVAILABLE", []byte("fixture-only-value")); !errors.Is(e, management.ErrUnavailable) {
		t.Fatalf("authorized missing custody: %v", e)
	}
	if _, e := f.store.CreateSecret(ctx, f.p, uuid.New(), "AUTHORIZED", []byte("fixture-only-value")); e != nil {
		t.Fatal(e)
	}
	if counter.macCalls != 1 || counter.sealCalls != 1 || counter.keyCalls != 1 {
		t.Fatalf("authorized custody counts MAC=%d seal=%d key=%d", counter.macCalls, counter.sealCalls, counter.keyCalls)
	}
}
