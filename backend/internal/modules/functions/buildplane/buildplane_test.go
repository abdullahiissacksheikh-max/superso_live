package buildplane

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	core "superso.io/core/internal/migrations"
	admin "superso.io/core/internal/modules/admin/migrations"
	"superso.io/core/internal/modules/functions/accounting"
	"superso.io/core/internal/modules/functions/artifact"
	"superso.io/core/internal/modules/functions/buildpolicy"
	migrations "superso.io/core/internal/modules/functions/migrations"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	"superso.io/core/internal/modules/functions/persistence"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
	project "superso.io/core/internal/modules/project/migrations"
)

// fakeGateway/attestor simulate already-qualified external services with fixture
// signing keys and synthetic bytes only. This is not an encrypted storage,
// dependency, runtime, host-isolation or operational qualification.
type fakeGateway struct {
	mu                                     sync.Mutex
	key                                    ed25519.PrivateKey
	objects                                map[uuid.UUID][]byte
	puts, opens                            int
	tamperBytes, wrongTenant, badSignature bool
}

func sign(t *testing.T, key ed25519.PrivateKey, purpose string, value any) Signed {
	t.Helper()
	b, e := json.Marshal(value)
	if e != nil {
		t.Fatal(e)
	}
	return Signed{KeyID: "fixture-key", Payload: b, Signature: ed25519.Sign(key, append([]byte(purpose+"\x00"), b...))}
}
func (g *fakeGateway) receipt(spec ObjectSpec) Signed {
	if spec.StorageKey == "" {
		spec.StorageKey = "private/" + spec.ProjectID.String() + "/" + spec.ID.String()
	}
	if g.wrongTenant {
		spec.ProjectID = uuid.New()
	}
	r := ObjectReceipt{Object: spec, EncryptionProtocol: "superso.functions.envelope-aes256gcm/1", EvidenceSHA256: digest([]byte("synthetic gateway evidence only")), IssuedAt: time.Now().Add(-time.Second), ExpiresAt: time.Now().Add(30 * time.Minute)}
	b, _ := json.Marshal(r)
	s := Signed{KeyID: "fixture-key", Payload: b, Signature: ed25519.Sign(g.key, append([]byte("superso.functions.private-object/1\x00"), b...))}
	if g.badSignature {
		s.Signature[0] ^= 1
	}
	return s
}
func (g *fakeGateway) Put(_ context.Context, spec ObjectSpec, reader io.Reader) (Signed, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.puts++
	b, e := io.ReadAll(reader)
	if e != nil || digest(b) != spec.SHA256 || int64(len(b)) != spec.SizeBytes {
		return Signed{}, ErrIntegrity
	}
	g.objects[spec.ID] = bytes.Clone(b)
	return g.receipt(spec), nil
}
func (g *fakeGateway) Stat(_ context.Context, spec ObjectSpec) (Signed, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if _, ok := g.objects[spec.ID]; !ok {
		return Signed{}, ErrUnavailable
	}
	return g.receipt(spec), nil
}
func (g *fakeGateway) Open(_ context.Context, spec ObjectSpec) (io.ReadCloser, Signed, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.opens++
	b, ok := g.objects[spec.ID]
	if !ok {
		return nil, Signed{}, ErrUnavailable
	}
	b = bytes.Clone(b)
	if g.tamperBytes {
		b[0] ^= 1
	}
	return io.NopCloser(bytes.NewReader(b)), g.receipt(spec), nil
}

type fakePolicy struct {
	key                   ed25519.PrivateKey
	admission             string
	projectMax, globalMax int
	badProfile            bool
}

func (p *fakePolicy) Attest(_ context.Context, r Runtime) (Signed, error) {
	offline := offlineFixturePolicy(r)
	h, _ := buildpolicy.ProfileSHA256(offline)
	if p.badProfile {
		h = digest([]byte("wrong profile"))
	}
	q := RuntimePolicy{RuntimeID: r.ID, RuntimeKey: r.Key, ImageDigest: r.ImageDigest, AdapterDigest: r.AdapterDigest, Language: r.Language, Family: r.Family, OS: r.OS, Arch: r.Arch, ProfileSHA256: h, EvidenceSHA256: digest([]byte("synthetic isolated pipeline evidence only")), AdmissionPolicySHA256: p.admission, IssuedAt: time.Now().Add(-time.Second), ExpiresAt: time.Now().Add(30 * time.Minute), MaxProjectPendingBuilds: p.projectMax, MaxGlobalPendingBuilds: p.globalMax}
	b, _ := json.Marshal(OfflineRuntimePolicy{OfflinePolicySchema, q, offline})
	return Signed{KeyID: "fixture-key", Payload: b, Signature: ed25519.Sign(p.key, append([]byte(OfflinePolicySchema+"\x00"), b...))}, nil
}

func offlineFixturePolicy(r Runtime) buildpolicy.Policy {
	engine, _ := buildpolicy.PolicySHA256(r.Language, r.Arch)
	tools := map[string]string{}
	steps, _ := buildpolicy.Steps(r.Language)
	for _, step := range steps {
		tools[step.Argv[0]] = digest([]byte("SIMULATED qualified tool " + step.Argv[0]))
	}
	templates := map[string]string{}
	for _, name := range buildpolicy.RequiredTemplates(r.Language) {
		templates[name] = digest([]byte("SIMULATED pinned template " + name))
	}
	return buildpolicy.Policy{Schema: buildpolicy.PolicySchemaV2, RuntimeID: r.Key, Language: r.Language, OS: r.OS, Arch: r.Arch, BudgetSchema: buildpolicy.BudgetV3, EnginePolicySHA256: engine, TargetRuntimeImageSHA256: r.ImageDigest, TargetAdapterSHA256: r.AdapterDigest, BuildRootSHA256: digest([]byte("SIMULATED build root")), BuilderSHA256: digest([]byte("SIMULATED builder")), Tools: tools, Templates: templates, CacheInventorySHA256: digest([]byte("SIMULATED cache")), EvidenceSHA256: digest([]byte("SIMULATED operator evidence")), NotBefore: time.Now().Add(-time.Minute), ExpiresAt: time.Now().Add(time.Hour)}
}

type fixture struct {
	s        *Store
	g        *fakeGateway
	policy   *fakePolicy
	p        Principal
	function uuid.UUID
	runtime  uuid.UUID
	manifest fnruntime.SourceManifest
	archive  []byte
}

func setup(t *testing.T) *fixture {
	t.Helper()
	db, _ := testutil.New(t)
	ctx := context.Background()
	all := append(append(append([]core.Migration{}, admin.All...), project.All...), migrations.All...)
	if e := core.NewRunner(db).Run(ctx, all); e != nil {
		t.Fatal(e)
	}
	id := func(q string, args ...any) uuid.UUID {
		t.Helper()
		var id uuid.UUID
		if e := db.QueryRow(q, args...).Scan(&id); e != nil {
			t.Fatal(e)
		}
		return id
	}
	owner := id(`INSERT INTO admins(email,password_hash,full_name,username) VALUES('buildplane@example.invalid','fixture','Fixture','buildplane') RETURNING id`)
	pid := id(`INSERT INTO projects(developer_id,name,slug) VALUES($1,'Buildplane','buildplane') RETURNING id`, owner)
	runtime := id(`INSERT INTO functions_runtimes(runtime_key,language,family,toolchain_version,image_digest,adapter_digest,os,arch,protocol,capabilities,status) VALUES('node-js-fixture','javascript','node','fixture',repeat('a',64),repeat('b',64),'linux','arm64','superso.functions/1','[]','qualified') RETURNING id`)
	function := id(`INSERT INTO functions_functions(project_id,environment,name,runtime_id,state) VALUES($1,'development','fixture',$2,'draft') RETURNING id`, pid, runtime)
	gatewayPublic, gatewayPrivate, e := ed25519.GenerateKey(rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	policyPublic, policyPrivate, e := ed25519.GenerateKey(rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	g := &fakeGateway{key: gatewayPrivate, objects: map[uuid.UUID][]byte{}}
	admission, _ := AdmissionPolicySHA256(2, 1000)
	policy := &fakePolicy{key: policyPrivate, admission: admission, projectMax: 2, globalMax: 1000}
	f := &fixture{s: &Store{DB: db.DB, Gateway: g, GatewayKeys: map[string]ed25519.PublicKey{"fixture-key": gatewayPublic}, Policies: policy, PolicyKeys: map[string]ed25519.PublicKey{"fixture-key": policyPublic}, AdmissionPolicySHA256: policy.admission}, g: g, policy: policy, p: Principal{ProjectID: pid, DeveloperID: owner}, function: function, runtime: runtime, manifest: fnruntime.SourceManifest{RuntimeID: "node-js-fixture", EntryPoint: "handler.mjs", DependencyManifest: "package.json", Lockfile: "package-lock.json", Protocol: fnruntime.Protocol}}
	f.archive = archive(t, f.manifest, false)
	return f
}
func archive(t *testing.T, m fnruntime.SourceManifest, missingLock bool) []byte {
	t.Helper()
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	manifest, _ := json.Marshal(m)
	files := map[string][]byte{"manifest.json": manifest, "handler.mjs": []byte("export async function handler(input) { return input; }"), "package.json": []byte(`{"name":"fixture","version":"1.0.0","type":"module"}`), "package-lock.json": []byte(`{"name":"fixture","version":"1.0.0","lockfileVersion":3,"packages":{"":{"name":"fixture","version":"1.0.0"}}}`)}
	if missingLock {
		delete(files, "package-lock.json")
	}
	for name, data := range files {
		h := &zip.FileHeader{Name: name, Method: zip.Store}
		h.SetMode(0600)
		w, e := z.CreateHeader(h)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = w.Write(data); e != nil {
			t.Fatal(e)
		}
	}
	if e := z.Close(); e != nil {
		t.Fatal(e)
	}
	return b.Bytes()
}
func (f *fixture) upload(t *testing.T) Source {
	t.Helper()
	s, e := f.s.UploadSource(context.Background(), f.p, f.function, uuid.New(), f.manifest, f.archive, digest(f.archive))
	if e != nil {
		t.Fatal(e)
	}
	return s
}
func (f *fixture) validated(t *testing.T) Source {
	t.Helper()
	s := f.upload(t)
	v, e := f.s.ValidateSource(context.Background(), f.p, f.function, s.ID, uuid.New())
	if e != nil || !v.Valid || len(v.Diagnostics) != 0 {
		t.Fatalf("validation=%+v err=%v", v, e)
	}
	return s
}

func (f *fixture) anotherProject(t *testing.T) (Principal, uuid.UUID) {
	t.Helper()
	var pid, fid uuid.UUID
	if e := f.s.DB.QueryRow(`INSERT INTO projects(developer_id,name,slug) VALUES($1,'Other buildplane',$2) RETURNING id`, f.p.DeveloperID, "other-"+uuid.NewString()).Scan(&pid); e != nil {
		t.Fatal(e)
	}
	if e := f.s.DB.QueryRow(`INSERT INTO functions_functions(project_id,environment,name,runtime_id,state) VALUES($1,'development','other',$2,'draft') RETURNING id`, pid, f.runtime).Scan(&fid); e != nil {
		t.Fatal(e)
	}
	return Principal{ProjectID: pid, DeveloperID: f.p.DeveloperID}, fid
}

func TestSourceAdmissionReplayValidationAndOriginalBytes(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	key := uuid.New()
	var first Source
	for i := 0; i < 2; i++ {
		s, e := f.s.UploadSource(ctx, f.p, f.function, key, f.manifest, f.archive, digest(f.archive))
		if e != nil || s.State != "quarantined" {
			t.Fatal(s, e)
		}
		if i == 0 {
			first = s
		} else if s.ID != first.ID {
			t.Fatal("replay created new revision")
		}
	}
	if f.g.puts != 1 {
		t.Fatal("gateway upload repeated")
	}
	same, e := f.s.UploadSource(ctx, f.p, f.function, uuid.New(), f.manifest, f.archive, digest(f.archive))
	if e != nil || same.ID != first.ID || f.g.puts != 1 {
		t.Fatal("same digest duplicated custody", e)
	}
	var stored, reserved int64
	if e = f.s.DB.QueryRow(`SELECT storage_bytes,reserved_storage_bytes FROM functions_quotas WHERE project_id=$1`, f.p.ProjectID).Scan(&stored, &reserved); e != nil || stored != int64(len(f.archive)) || reserved != 0 {
		t.Fatalf("quota=%d/%d %v", stored, reserved, e)
	}
	validation, e := f.s.ValidateSource(ctx, f.p, f.function, first.ID, uuid.New())
	if e != nil || !validation.Valid {
		t.Fatal(validation, e)
	}
	got, sha, e := f.s.DownloadSource(ctx, f.p, f.function, first.ID)
	if e != nil || !bytes.Equal(got, f.archive) || sha != digest(f.archive) {
		t.Fatal("M62 did not preserve original bytes", e)
	}
	changed := f.manifest
	changed.EntryPoint = "other.mjs"
	changedArchive := archive(t, changed, false)
	if _, e = f.s.UploadSource(ctx, f.p, f.function, key, changed, changedArchive, digest(changedArchive)); !errors.Is(e, ErrConflict) {
		t.Fatal("changed upload did not return idempotency conflict", e)
	}
	var versions int
	f.s.DB.QueryRow(`SELECT count(*) FROM functions_versions`).Scan(&versions)
	if versions != 0 {
		t.Fatal("validation fabricated a version")
	}
}
func TestSourceFailsClosedAndDoesNotExecuteOrLeak(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	without := *f.s
	without.Gateway = nil
	if _, e := without.UploadSource(ctx, f.p, f.function, uuid.New(), f.manifest, f.archive, digest(f.archive)); !errors.Is(e, ErrUnavailable) {
		t.Fatal("missing gateway", e)
	}
	f.policy.badProfile = true
	if _, e := f.s.UploadSource(ctx, f.p, f.function, uuid.New(), f.manifest, f.archive, digest(f.archive)); !errors.Is(e, ErrRuntimeUnsupported) {
		t.Fatal("unqualified profile", e)
	}
	f.policy.badProfile = false
	f.g.badSignature = true
	if _, e := f.s.UploadSource(ctx, f.p, f.function, uuid.New(), f.manifest, f.archive, digest(f.archive)); e == nil {
		t.Fatal("unsigned object ack accepted")
	}
	f.g.badSignature = false
	var count int
	if e := f.s.DB.QueryRow(`SELECT count(*) FROM functions_sources`).Scan(&count); e != nil || count != 0 {
		t.Fatal("failed upload metadata committed", e)
	}
	source := f.upload(t)
	before := f.g.opens
	if _, _, e := f.s.DownloadSource(ctx, Principal{ProjectID: f.p.ProjectID, DeveloperID: uuid.New()}, f.function, source.ID); !errors.Is(e, ErrNotFound) || f.g.opens != before {
		t.Fatal("foreign owner reached private gateway", e)
	}
	foreign, foreignFunction := f.anotherProject(t)
	if _, _, e := f.s.DownloadSource(ctx, foreign, foreignFunction, source.ID); !errors.Is(e, ErrNotFound) || f.g.opens != before {
		t.Fatal("valid foreign ancestry reached private source", e)
	}
	if _, e := f.s.CreateBuild(ctx, foreign, foreignFunction, source.ID, uuid.New()); !errors.Is(e, ErrNotFound) {
		t.Fatal("valid foreign source ancestry admitted", e)
	}
	f.g.wrongTenant = true
	if _, _, e := f.s.DownloadSource(ctx, f.p, f.function, source.ID); !errors.Is(e, ErrIntegrity) {
		t.Fatal("foreign receipt accepted", e)
	}
	f.g.wrongTenant = false
	f.g.tamperBytes = true
	if _, e := f.s.ValidateSource(ctx, f.p, f.function, source.ID, uuid.New()); !errors.Is(e, ErrIntegrity) {
		t.Fatal("tampered source accepted", e)
	}
	var state string
	f.s.DB.QueryRow(`SELECT state FROM functions_sources WHERE id=$1`, source.ID).Scan(&state)
	if state != "quarantined" {
		t.Fatal("corruption promoted source")
	}
}

func TestGlobalAdmissionAndStorageBounds(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	source := f.validated(t)
	foreign, foreignFunction := f.anotherProject(t)
	second, e := f.s.UploadSource(ctx, foreign, foreignFunction, uuid.New(), f.manifest, f.archive, digest(f.archive))
	if e != nil {
		t.Fatal(e)
	}
	if v, e := f.s.ValidateSource(ctx, foreign, foreignFunction, second.ID, uuid.New()); e != nil || !v.Valid {
		t.Fatal(e)
	}
	f.policy.globalMax = 1
	admission, _ := AdmissionPolicySHA256(2, 1)
	f.policy.admission = admission
	f.s.AdmissionPolicySHA256 = admission
	errs := make(chan error, 2)
	var wg sync.WaitGroup
	for _, req := range []struct {
		p    Principal
		f, s uuid.UUID
	}{{f.p, f.function, source.ID}, {foreign, foreignFunction, second.ID}} {
		req := req
		wg.Add(1)
		go func() { defer wg.Done(); _, e := f.s.CreateBuild(ctx, req.p, req.f, req.s, uuid.New()); errs <- e }()
	}
	wg.Wait()
	close(errs)
	success, quota := 0, 0
	for e := range errs {
		if e == nil {
			success++
		} else if errors.Is(e, ErrQuota) {
			quota++
		} else {
			t.Fatal(e)
		}
	}
	if success != 1 || quota != 1 {
		t.Fatalf("global admission success=%d quota=%d", success, quota)
	}
	var n int
	var reserved int64
	f.s.DB.QueryRow(`SELECT count(*) FROM functions_jobs`).Scan(&n)
	f.s.DB.QueryRow(`SELECT sum(reserved_storage_bytes) FROM functions_quotas`).Scan(&reserved)
	if n != 1 || reserved != buildStorageReservation {
		t.Fatal("global cap over-admitted or reservation leaked")
	}
}

func TestSourceStorageQuotaRejectsBeforeGatewayAndSafeReplayMetadata(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	f.upload(t)
	if _, e := f.s.DB.Exec(`UPDATE functions_quotas SET max_storage_bytes=1048576 WHERE project_id=$1`, f.p.ProjectID); e != nil {
		t.Fatal(e)
	}
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	manifest, _ := json.Marshal(f.manifest)
	for name, data := range map[string][]byte{"manifest.json": manifest, "handler.mjs": bytes.Repeat([]byte("x"), 2<<20)} {
		h := &zip.FileHeader{Name: name, Method: zip.Store}
		h.SetMode(0600)
		w, e := z.CreateHeader(h)
		if e != nil {
			t.Fatal(e)
		}
		w.Write(data)
	}
	z.Close()
	before := f.g.puts
	if _, e := f.s.UploadSource(ctx, f.p, f.function, uuid.New(), f.manifest, b.Bytes(), digest(b.Bytes())); !errors.Is(e, ErrQuota) || f.g.puts != before {
		t.Fatal("overquota object reached private gateway", e)
	}
	var leaked bool
	if e := f.s.DB.QueryRow(`SELECT EXISTS(SELECT 1 FROM functions_idempotency WHERE response_metadata::text LIKE '%private/%' OR response_metadata::text LIKE '%export async%' OR response_metadata::text LIKE '%ciphertext%')`).Scan(&leaked); e != nil || leaked {
		t.Fatal("private bytes or locator in replay", e)
	}
	if e := f.s.DB.QueryRow(`SELECT EXISTS(SELECT 1 FROM functions_audit WHERE metadata::text!='{}')`).Scan(&leaked); e != nil || leaked {
		t.Fatal("unexpected source bytes in audit", e)
	}
}

func TestCreationClockFollowsProjectLockForCatalogSnapshots(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	blockedCall := func(start func() error) time.Time {
		t.Helper()
		tx, e := f.s.DB.BeginTx(ctx, nil)
		if e != nil {
			t.Fatal(e)
		}
		defer tx.Rollback()
		if _, e = tx.Exec(`SELECT id FROM projects WHERE id=$1 FOR UPDATE`, f.p.ProjectID); e != nil {
			t.Fatal(e)
		}
		done := make(chan error, 1)
		go func() { done <- start() }()
		deadline := time.Now().Add(3 * time.Second)
		waiting := false
		for time.Now().Before(deadline) {
			if e = f.s.DB.QueryRow(`SELECT EXISTS(SELECT 1 FROM pg_stat_activity WHERE wait_event_type='Lock' AND query LIKE 'SELECT environment::text,status=%' AND pid<>pg_backend_pid())`).Scan(&waiting); e != nil {
				t.Fatal(e)
			}
			if waiting {
				break
			}
			time.Sleep(5 * time.Millisecond)
		}
		if !waiting {
			t.Fatal("did not observe blocked source/build mutation")
		}
		var cutoff time.Time
		if e = f.s.DB.QueryRow(`SELECT clock_timestamp()`).Scan(&cutoff); e != nil {
			t.Fatal(e)
		}
		if e = tx.Commit(); e != nil {
			t.Fatal(e)
		}
		select {
		case e = <-done:
			if e != nil {
				t.Fatal(e)
			}
		case <-time.After(3 * time.Second):
			t.Fatal("mutation did not complete after lock release")
		}
		return cutoff
	}
	var source Source
	cutoff := blockedCall(func() error {
		var e error
		source, e = f.s.UploadSource(ctx, f.p, f.function, uuid.New(), f.manifest, f.archive, digest(f.archive))
		return e
	})
	if !source.CreatedAt.After(cutoff) {
		t.Fatal("source was backdated into earlier catalog snapshot")
	}
	if v, e := f.s.ValidateSource(ctx, f.p, f.function, source.ID, uuid.New()); e != nil || !v.Valid {
		t.Fatal(e)
	}
	var build Build
	cutoff = blockedCall(func() error {
		var e error
		build, e = f.s.CreateBuild(ctx, f.p, f.function, source.ID, uuid.New())
		return e
	})
	if !build.CreatedAt.After(cutoff) {
		t.Fatal("build was backdated into earlier catalog snapshot")
	}
}
func TestMissingLockRemainsRejectedAndCannotBuild(t *testing.T) {
	f := setup(t)
	f.archive = archive(t, f.manifest, true)
	source := f.upload(t)
	validation, e := f.s.ValidateSource(context.Background(), f.p, f.function, source.ID, uuid.New())
	if e != nil || validation.Valid || len(validation.Diagnostics) != 1 {
		t.Fatal(validation, e)
	}
	if _, e = f.s.CreateBuild(context.Background(), f.p, f.function, source.ID, uuid.New()); !errors.Is(e, ErrConflict) {
		t.Fatal("invalid source admitted", e)
	}
}
func TestDurableBuildReplayQuotaCancelRetryAndNoVersion(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	source := f.validated(t)
	key := uuid.New()
	var wg sync.WaitGroup
	ids := make(chan uuid.UUID, 8)
	errs := make(chan error, 8)
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			b, e := f.s.CreateBuild(ctx, f.p, f.function, source.ID, key)
			ids <- b.ID
			errs <- e
		}()
	}
	wg.Wait()
	close(ids)
	close(errs)
	var first uuid.UUID
	for e := range errs {
		if e != nil {
			t.Fatal(e)
		}
	}
	for id := range ids {
		if first == uuid.Nil {
			first = id
		}
		if id != first {
			t.Fatal("duplicate durable build")
		}
	}
	for _, table := range []string{"functions_builds", "functions_jobs", "functions_reservations"} {
		var n int
		if e := f.s.DB.QueryRow(`SELECT count(*) FROM ` + table).Scan(&n); e != nil || n != 1 {
			t.Fatalf("%s rows=%d %v", table, n, e)
		}
	}
	second, e := f.s.CreateBuild(ctx, f.p, f.function, source.ID, uuid.New())
	if e != nil {
		t.Fatal(e)
	}
	if _, e = f.s.CreateBuild(ctx, f.p, f.function, source.ID, uuid.New()); !errors.Is(e, ErrQuota) {
		t.Fatal("project pending cap", e)
	}
	var reserved int64
	f.s.DB.QueryRow(`SELECT reserved_storage_bytes FROM functions_quotas WHERE project_id=$1`, f.p.ProjectID).Scan(&reserved)
	if reserved != 2*buildStorageReservation {
		t.Fatal("artifact reservations missing", reserved)
	}
	// Emergency cancellation remains possible without gateway/qualification keys.
	emergency := Store{DB: f.s.DB}
	cancelKey := uuid.New()
	canceled, e := emergency.CancelBuild(ctx, f.p, f.function, first, cancelKey, "owner canceled")
	if e != nil || canceled.State != "canceled" || !canceled.CancelRequested {
		t.Fatal(canceled, e)
	}
	if _, e = emergency.CancelBuild(ctx, f.p, f.function, first, cancelKey, "owner canceled"); e != nil {
		t.Fatal(e)
	}
	f.s.DB.QueryRow(`SELECT reserved_storage_bytes FROM functions_quotas WHERE project_id=$1`, f.p.ProjectID).Scan(&reserved)
	if reserved != buildStorageReservation {
		t.Fatal("queued cancel did not settle exactly once")
	}
	if _, e = f.s.RetryBuild(ctx, f.p, f.function, first, uuid.New(), false); !errors.Is(e, ErrInvalid) {
		t.Fatal("retry accepted missing duplicate-risk acknowledgment")
	}
	retried, e := f.s.RetryBuild(ctx, f.p, f.function, first, uuid.New(), true)
	if e != nil || retried.ID == first || retried.SourceID != source.ID || retried.State != "queued" {
		t.Fatal(retried, e)
	}
	var retryOf uuid.UUID
	if e = f.s.DB.QueryRow(`SELECT retry_of FROM functions_builds WHERE id=$1`, retried.ID).Scan(&retryOf); e != nil || retryOf != first {
		t.Fatal("retry lost ancestry")
	}
	if _, e = f.s.RetryBuild(ctx, f.p, f.function, second.ID, uuid.New(), true); !errors.Is(e, ErrConflict) {
		t.Fatal("nonterminal retry accepted")
	}
	var versions int
	f.s.DB.QueryRow(`SELECT count(*) FROM functions_versions`).Scan(&versions)
	if versions != 0 {
		t.Fatal("admission fabricated successful version")
	}
}
func TestBuildRevocationTenantDenialAndRunningCancelHold(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	source := f.validated(t)
	if _, e := f.s.CreateBuild(ctx, Principal{ProjectID: uuid.New(), DeveloperID: f.p.DeveloperID}, f.function, source.ID, uuid.New()); !errors.Is(e, ErrNotFound) {
		t.Fatal("foreign project admitted", e)
	}
	if _, e := f.s.DB.Exec(`UPDATE functions_runtimes SET status='revoked' WHERE id=$1`, f.runtime); e != nil {
		t.Fatal(e)
	}
	if _, e := f.s.CreateBuild(ctx, f.p, f.function, source.ID, uuid.New()); !errors.Is(e, ErrRuntimeUnsupported) {
		t.Fatal("revoked runtime admitted", e)
	}
	f.s.DB.Exec(`UPDATE functions_runtimes SET status='qualified' WHERE id=$1`, f.runtime)
	build, e := f.s.CreateBuild(ctx, f.p, f.function, source.ID, uuid.New())
	if e != nil {
		t.Fatal(e)
	}
	// Persisted leased state is a synthetic worker fixture, not a sandbox launch.
	if _, e = f.s.DB.Exec(`UPDATE functions_builds SET state='leased' WHERE id=$1`, build.ID); e != nil {
		t.Fatal(e)
	}
	if _, e = f.s.DB.Exec(`UPDATE functions_jobs SET state='leased' WHERE build_id=$1`, build.ID); e != nil {
		t.Fatal(e)
	}
	canceled, e := f.s.CancelBuild(ctx, f.p, f.function, build.ID, uuid.New(), "stop")
	if e != nil || canceled.State != "leased" || !canceled.CancelRequested {
		t.Fatal("running work falsely terminalized", canceled, e)
	}
	var reserved int64
	f.s.DB.QueryRow(`SELECT reserved_storage_bytes FROM functions_quotas WHERE project_id=$1`, f.p.ProjectID).Scan(&reserved)
	if reserved != buildStorageReservation {
		t.Fatal("unproven teardown released reservation")
	}
	if _, e = f.s.RetryBuild(ctx, f.p, f.function, build.ID, uuid.New(), true); !errors.Is(e, ErrConflict) {
		t.Fatal("canceled-but-live work retried")
	}
}

func (f *fixture) verifierKey(t *testing.T) ed25519.PrivateKey {
	t.Helper()
	public, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	// Same ID in independent namespaces exercises key material separation.
	f.s.VerifierKeys = map[string]ed25519.PublicKey{"fixture-key": public}
	return private
}

type fakeArtifactVerifier struct {
	verifierKey                                   ed25519.PrivateKey
	f                                             *fixture
	source                                        Source
	artifactKey                                   ed25519.PrivateKey
	wrongLease, wrongSource, badManifestSignature bool
}

func (v *fakeArtifactVerifier) Verify(_ context.Context, c BuildCompletion, id uuid.UUID) (ArtifactCandidate, error) {
	// Deliberately synthetic evidence: neither blob, file list, SBOM nor provenance
	// was produced by a compiler, microVM or real encrypted gateway in this test.
	blob := []byte("SIMULATED sealed artifact bytes " + c.BuildID.String())
	spec := ObjectSpec{ID: id, ProjectID: c.ProjectID, Environment: c.Environment, Kind: "artifact", SHA256: digest(blob), SizeBytes: int64(len(blob)), StorageKey: "private/" + c.ProjectID.String() + "/" + id.String()}
	manifest := artifact.Manifest{Protocol: fnruntime.Protocol, ProjectID: c.ProjectID.String(), Environment: c.Environment, FunctionID: c.FunctionID.String(), SourceID: v.source.ID.String(), BuildID: c.BuildID.String(), RuntimeID: v.source.Manifest.RuntimeID, RuntimeImageDigest: bytesToHex('a'), AdapterDigest: bytesToHex('b'), OS: "linux", Arch: "arm64", EntryPoint: "runner", Files: []artifact.FileRecord{{Path: "runner", SHA256: digest([]byte("SIMULATED runner")), SizeBytes: 16}}, SBOMSHA256: digest([]byte("SIMULATED SBOM")), ProvenanceSHA256: digest([]byte("SIMULATED provenance"))}
	if v.wrongSource {
		manifest.SourceID = uuid.NewString()
	}
	raw, e := artifact.CanonicalManifest(manifest)
	if e != nil {
		return ArtifactCandidate{}, e
	}
	signature, e := artifact.Sign(raw, spec.SHA256, "fixture-artifact", v.artifactKey)
	if e != nil {
		return ArtifactCandidate{}, e
	}
	if v.badManifestSignature {
		signature[0] ^= 1
	}
	files, _ := json.Marshal(manifest.Files)
	sourceManifest, _ := json.Marshal(v.source.Manifest)
	profile, _ := buildpolicy.ProfileSHA256(offlineFixturePolicy(Runtime{Key: v.source.Manifest.RuntimeID, Language: "javascript", OS: "linux", Arch: "arm64", ImageDigest: bytesToHex('a'), AdapterDigest: bytesToHex('b')}))
	verified := ArtifactVerification{ProjectID: c.ProjectID, FunctionID: c.FunctionID, BuildID: c.BuildID, SourceID: v.source.ID, JobID: c.JobID, LeaseID: c.LeaseID, WorkerID: c.WorkerID, Environment: c.Environment, Generation: c.Generation, PolicyEpoch: c.PolicyEpoch, ArtifactID: id, ArtifactSHA256: spec.SHA256, ManifestSHA256: digest(raw), SourceSHA256: v.source.SHA256, SourceManifestSHA256: digest(sourceManifest), BuildProfileSHA256: profile, VerifiedFilesSHA256: digest(files), EvidenceSHA256: digest([]byte("SIMULATED isolated-file-verification evidence only")), IssuedAt: time.Now().Add(-time.Second), ExpiresAt: time.Now().Add(20 * time.Minute)}
	if v.wrongLease {
		verified.LeaseID = uuid.New()
	}
	b, _ := json.Marshal(verified)
	return ArtifactCandidate{ObjectReceipt: v.f.g.receipt(spec), Verification: Signed{KeyID: "fixture-key", Payload: b, Signature: ed25519.Sign(v.verifierKey, append([]byte("superso.functions.verified-build-artifact/1\x00"), b...))}, Manifest: raw, ManifestKeyID: "fixture-artifact", ManifestSignature: signature}, nil
}
func bytesToHex(b byte) string { return string(bytes.Repeat([]byte{b}, 64)) }
func (f *fixture) simulatedClaim(t *testing.T, b Build) (BuildCompletion, persistence.LeaseIdentity, []byte) {
	t.Helper()
	ctx := context.Background()
	token := []byte("SIMULATED buildplane lease token at least32bytes")
	fingerprint := digest([]byte("SIMULATED peer certificate"))
	var worker, job, lease uuid.UUID
	if e := f.s.DB.QueryRow(`INSERT INTO functions_workers(pool,certificate_fingerprint,capabilities) VALUES('build',$1,'{}') RETURNING id`, fingerprint).Scan(&worker); e != nil {
		t.Fatal(e)
	}
	if e := f.s.DB.QueryRow(`UPDATE functions_jobs SET state='leased',worker_id=$2,generation=1,lease_expires_at=clock_timestamp()+interval '30 seconds' WHERE build_id=$1 RETURNING id`, b.ID, worker).Scan(&job); e != nil {
		t.Fatal(e)
	}
	if e := f.s.DB.QueryRow(`INSERT INTO functions_job_leases(project_id,environment,job_id,worker_id,generation,kind,claim_request_id,lease_token_hash,lease_expires_at,leased_at,state) VALUES($1,'development',$2,$3,1,'build',$4,$5,clock_timestamp()+interval '30 seconds',clock_timestamp(),'leased') RETURNING id`, f.p.ProjectID, job, worker, uuid.New(), digest(token)).Scan(&lease); e != nil {
		t.Fatal(e)
	}
	if _, e := f.s.DB.ExecContext(ctx, `UPDATE functions_jobs SET lease_id=$2 WHERE id=$1`, job, lease); e != nil {
		t.Fatal(e)
	}
	if _, e := f.s.DB.ExecContext(ctx, `UPDATE functions_builds SET state='leased' WHERE id=$1`, b.ID); e != nil {
		t.Fatal(e)
	}
	return BuildCompletion{ProjectID: f.p.ProjectID, FunctionID: f.function, BuildID: b.ID, JobID: job, LeaseID: lease, WorkerID: worker, Environment: "development", Generation: 1}, persistence.LeaseIdentity{ProjectID: f.p.ProjectID, FunctionID: f.function, JobID: job, LeaseID: lease, WorkerID: worker, Environment: "development", Kind: "build", CertificateFingerprint: fingerprint, Generation: 1}, token
}

func TestSimulatedArtifactVerificationGateAndTransactionalVersion(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	source := f.validated(t)
	b, e := f.s.CreateBuild(ctx, f.p, f.function, source.ID, uuid.New())
	if e != nil {
		t.Fatal(e)
	}
	completion, identity, token := f.simulatedClaim(t, b)
	artifactID := uuid.New()
	pub, key, e := ed25519.GenerateKey(rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	v := &fakeArtifactVerifier{f: f, source: source, artifactKey: key, verifierKey: f.verifierKey(t)}
	f.s.ArtifactKeys = map[string]ed25519.PublicKey{"fixture-artifact": pub}
	fenced := persistence.New(f.s.DB)
	// No real artifact verifier exists: the default must never publish a version.
	if e = fenced.WithLease(ctx, identity, token, func(tx *sql.Tx) error { _, e := f.s.CommitVersion(ctx, tx, completion, artifactID); return e }); !errors.Is(e, ErrUnavailable) {
		t.Fatal("missing artifact verifier accepted", e)
	}
	f.s.ArtifactVerifier = v
	for _, bad := range []string{"wrong physical lease", "wrong source", "bad manifest signature"} {
		t.Run(bad, func(t *testing.T) {
			v.wrongLease = bad == "wrong physical lease"
			v.wrongSource = bad == "wrong source"
			v.badManifestSignature = bad == "bad manifest signature"
			if e := fenced.WithLease(ctx, identity, token, func(tx *sql.Tx) error { _, e := f.s.CommitVersion(ctx, tx, completion, artifactID); return e }); !errors.Is(e, ErrIntegrity) {
				t.Fatal("invalid verification published", e)
			}
			var n int
			f.s.DB.QueryRow(`SELECT count(*) FROM functions_versions`).Scan(&n)
			if n != 0 {
				t.Fatal("failed proof created a version")
			}
		})
	}
	v.wrongLease = false
	v.wrongSource = false
	v.badManifestSignature = false
	// Model W07's durable quarantine metadata. Its bytes remain covered by the
	// outstanding100MiB reservation; final settlement charges the verified size.
	candidate, e := v.Verify(ctx, completion, artifactID)
	if e != nil {
		t.Fatal(e)
	}
	var receipt ObjectReceipt
	if e = json.Unmarshal(candidate.ObjectReceipt.Payload, &receipt); e != nil {
		t.Fatal(e)
	}
	fixtureTx, e := f.s.DB.BeginTx(ctx, nil)
	if e != nil {
		t.Fatal(e)
	}
	if e = (accounting.Ledger{}).InsertUncharged(ctx, fixtureTx, accounting.Scope{ProjectID: f.p.ProjectID, Environment: "development"}, accounting.Object{ID: artifactID, Kind: "artifact", StorageKey: receipt.Object.StorageKey, SHA256: receipt.Object.SHA256, SizeBytes: receipt.Object.SizeBytes, State: "quarantined"}); e != nil {
		fixtureTx.Rollback()
		t.Fatal(e)
	}
	if e = fixtureTx.Commit(); e != nil {
		t.Fatal(e)
	}
	var committed CommittedVersion
	if e = fenced.WithLease(ctx, identity, token, func(tx *sql.Tx) error {
		var e error
		committed, e = f.s.CommitVersion(ctx, tx, completion, artifactID)
		if e != nil {
			return e
		}
		if committed.VersionID == uuid.Nil || committed.Number != 1 || committed.UnchargedStorageBytes < 1 {
			return ErrIntegrity
		}
		// This is the private engine's settlement/terminal responsibility, represented
		// transactionally here; no worker process or function code is executed.
		var rid uuid.UUID
		if e = tx.QueryRow(`SELECT id FROM functions_reservations WHERE build_id=$1`, b.ID).Scan(&rid); e != nil {
			return e
		}
		ledger := accounting.Ledger{Reservations: BuildReservationValidator{}}
		scope := accounting.Scope{ProjectID: f.p.ProjectID, Environment: "development"}
		if _, e = ledger.ChargeReserved(ctx, tx, scope, rid, committed.StorageObjectIDs); e != nil {
			return e
		}
		if _, e = ledger.SettleReservation(ctx, tx, scope, rid); e != nil {
			return e
		}
		if _, e = tx.Exec(`UPDATE functions_builds SET state='succeeded' WHERE id=$1`, b.ID); e != nil {
			return e
		}
		if _, e = tx.Exec(`UPDATE functions_jobs SET state='terminal' WHERE id=$1`, completion.JobID); e != nil {
			return e
		}
		_, e = tx.Exec(`UPDATE functions_job_leases SET state='succeeded',finished_at=clock_timestamp() WHERE id=$1`, completion.LeaseID)
		return e
	}); e != nil {
		t.Fatal(e)
	}
	var n int
	if e = f.s.DB.QueryRow(`SELECT count(*) FROM functions_versions WHERE build_id=$1 AND object_id=$2`, b.ID, artifactID).Scan(&n); e != nil || n != 1 {
		t.Fatal("version missing", e)
	}
	var enabled bool
	var active *uuid.UUID
	if e = f.s.DB.QueryRow(`SELECT enabled,active_deployment_id FROM functions_functions WHERE id=$1`, f.function).Scan(&enabled, &active); e != nil || enabled || active != nil {
		t.Fatal("version creation changed deployment authority")
	}
	var reserved int64
	f.s.DB.QueryRow(`SELECT reserved_storage_bytes FROM functions_quotas WHERE project_id=$1`, f.p.ProjectID).Scan(&reserved)
	if reserved != 0 {
		t.Fatal("settlement did not release reserve")
	}
	var stored int64
	f.s.DB.QueryRow(`SELECT storage_bytes FROM functions_quotas WHERE project_id=$1`, f.p.ProjectID).Scan(&stored)
	if stored != int64(len(f.archive))+receipt.Object.SizeBytes {
		t.Fatal("artifact storage was not charged exactly once")
	}
}

func TestBuildRateHistoryIsDurableProjectwide(t *testing.T) {
	f := setup(t)
	consume := func(env string) error {
		tx, e := f.s.DB.BeginTx(context.Background(), nil)
		if e != nil {
			return e
		}
		defer tx.Rollback()
		if _, e = tx.Exec(`SELECT id FROM projects WHERE id=$1 FOR UPDATE`, f.p.ProjectID); e != nil {
			return e
		}
		if e = consumeBuildRate(context.Background(), tx, f.p, env); e != nil {
			return e
		}
		return tx.Commit()
	}
	for i := 0; i < 5; i++ {
		env := "development"
		if i%2 == 1 {
			env = "production"
		}
		if e := consume(env); e != nil {
			t.Fatal(e)
		}
	}
	e := consume("development")
	var limit *RateError
	if !errors.Is(e, ErrRate) || !errors.As(e, &limit) || limit.RetryAfterSeconds < 1 || limit.RetryAfterSeconds > 60 {
		t.Fatal("missing project rate", e)
	}
	var rows int
	if e := f.s.DB.QueryRow(`SELECT count(*) FROM functions_idempotency WHERE project_id=$1 AND operation='internal_build_rate'`, f.p.ProjectID).Scan(&rows); e != nil || rows != 1 {
		t.Fatal(rows, e)
	}
	old, _ := json.Marshal([]time.Time{time.Now().Add(-2 * time.Minute)})
	if _, e = f.s.DB.Exec(`UPDATE functions_idempotency SET response_metadata=$2 WHERE project_id=$1 AND operation='internal_build_rate'`, f.p.ProjectID, old); e != nil {
		t.Fatal(e)
	}
	if e = consume("development"); e != nil {
		t.Fatal(e)
	}
}

func TestManifestExactRequiredKeys(t *testing.T) {
	f := setup(t)
	raw, _ := json.Marshal(f.manifest)
	var fields map[string]json.RawMessage
	_ = json.Unmarshal(raw, &fields)
	for _, key := range []string{"protocol", "runtime_id", "entry_point", "dependency_manifest", "lockfile"} {
		old := fields[key]
		fields[key] = json.RawMessage("null")
		b, _ := json.Marshal(fields)
		if _, e := decodeManifest(b); !errors.Is(e, ErrInvalid) {
			t.Fatalf("accepted null %s", key)
		}
		delete(fields, key)
		b, _ = json.Marshal(fields)
		if _, e := decodeManifest(b); !errors.Is(e, ErrInvalid) {
			t.Fatalf("accepted absent %s", key)
		}
		fields[key] = old
	}
}

func TestBuildCancelNeverRefundsRollingRateAndReplayCostsOnce(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	source := f.validated(t)
	for i := 0; i < 5; i++ {
		key := uuid.New()
		b, e := f.s.CreateBuild(ctx, f.p, f.function, source.ID, key)
		if e != nil {
			t.Fatal(e)
		}
		replay, e := f.s.CreateBuild(ctx, f.p, f.function, source.ID, key)
		if e != nil || replay.ID != b.ID {
			t.Fatal(replay, e)
		}
		if _, e = f.s.CancelBuild(ctx, f.p, f.function, b.ID, uuid.New(), "fixture cancel"); e != nil {
			t.Fatal(e)
		}
	}
	if _, e := f.s.CreateBuild(ctx, f.p, f.function, source.ID, uuid.New()); !errors.Is(e, ErrRate) {
		t.Fatal("cancel reset rolling budget", e)
	}
	var builds int
	if e := f.s.DB.QueryRow(`SELECT count(*) FROM functions_builds WHERE project_id=$1`, f.p.ProjectID).Scan(&builds); e != nil || builds != 5 {
		t.Fatal(builds, e)
	}
}

func TestBuildRateCorruptionFailsClosed(t *testing.T) {
	for _, kind := range []string{"null", "empty", "future", "unordered", "schema", "status", "function"} {
		t.Run(kind, func(t *testing.T) {
			f := setup(t)
			ctx := context.Background()
			consume := func() error {
				tx, e := f.s.DB.BeginTx(ctx, nil)
				if e != nil {
					return e
				}
				defer tx.Rollback()
				if _, e = tx.Exec(`SELECT id FROM projects WHERE id=$1 FOR UPDATE`, f.p.ProjectID); e != nil {
					return e
				}
				if e = consumeBuildRate(ctx, tx, f.p, "development"); e != nil {
					return e
				}
				return tx.Commit()
			}
			if e := consume(); e != nil {
				t.Fatal(e)
			}
			var raw []byte
			switch kind {
			case "null":
				raw = []byte("null")
			case "empty":
				raw = []byte("[]")
			case "future":
				raw, _ = json.Marshal([]time.Time{time.Now().Add(time.Hour)})
			case "unordered":
				raw, _ = json.Marshal([]time.Time{time.Now().Add(-time.Second), time.Now().Add(-2 * time.Second)})
			case "schema":
				_, e := f.s.DB.Exec(`UPDATE functions_idempotency SET request_hash=$2 WHERE project_id=$1 AND operation='internal_build_rate'`, f.p.ProjectID, digest([]byte("wrong-schema")))
				if e != nil {
					t.Fatal(e)
				}
			case "status":
				_, e := f.s.DB.Exec(`UPDATE functions_idempotency SET response_status=202 WHERE project_id=$1 AND operation='internal_build_rate'`, f.p.ProjectID)
				if e != nil {
					t.Fatal(e)
				}
			case "function":
				_, e := f.s.DB.Exec(`UPDATE functions_idempotency SET function_id=$2 WHERE project_id=$1 AND operation='internal_build_rate'`, f.p.ProjectID, f.function)
				if e != nil {
					t.Fatal(e)
				}
			}
			if raw != nil {
				if _, e := f.s.DB.Exec(`UPDATE functions_idempotency SET response_metadata=$2 WHERE project_id=$1 AND operation='internal_build_rate'`, f.p.ProjectID, raw); e != nil {
					t.Fatal(e)
				}
			}
			if e := consume(); !errors.Is(e, ErrUnavailable) {
				t.Fatal("corrupt state granted rate budget", e)
			}
		})
	}
}
