package main

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	core "superso.io/core/internal/migrations"
	admin "superso.io/core/internal/modules/admin/migrations"
	"superso.io/core/internal/modules/functions/artifact"
	bp "superso.io/core/internal/modules/functions/buildplane"
	"superso.io/core/internal/modules/functions/buildpolicy"
	g "superso.io/core/internal/modules/functions/gateway"
	fn "superso.io/core/internal/modules/functions/migrations"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	fr "superso.io/core/internal/modules/functions/runtime"
	sp "superso.io/core/internal/modules/functions/supervisorproof"
	projects "superso.io/core/internal/modules/project/migrations"
)

// All operator evidence and keys are isolated test fixtures. The authority
// socket, native transaction, encrypted envelope and gateway are real.
func TestScopedGatewayAdmissionAndRestart(t *testing.T) {
	ctx := context.Background()
	db, _ := testutil.New(t)
	all := append(append(append([]core.Migration{}, admin.All...), projects.All...), fn.All...)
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
	owner := id("INSERT INTO admins(email,password_hash,full_name,username) VALUES('custody@example.invalid','fixture','Fixture','custody') RETURNING id")
	project := id("INSERT INTO projects(developer_id,name,slug) VALUES($1,'Custody','custody') RETURNING id", owner)
	r := bp.Runtime{Key: "node-js-fixture", Language: "javascript", Family: "node", ImageDigest: strings.Repeat("a", 64), AdapterDigest: strings.Repeat("b", 64), OS: "linux", Arch: "arm64"}
	r.ID = id("INSERT INTO functions_runtimes(runtime_key,language,family,toolchain_version,image_digest,adapter_digest,os,arch,protocol,capabilities,status) VALUES($1,'javascript','node','fixture',$2,$3,'linux','arm64','superso.functions/1','[]','qualified') RETURNING id", r.Key, r.ImageDigest, r.AdapterDigest)
	function := id("INSERT INTO functions_functions(project_id,environment,name,runtime_id,state) VALUES($1,'development','fixture',$2,'draft') RETURNING id", project, r.ID)
	principal := bp.Principal{ProjectID: project, DeveloperID: owner}
	manifest := fr.SourceManifest{RuntimeID: r.Key, EntryPoint: "handler.mjs", DependencyManifest: "package.json", Lockfile: "package-lock.json", Protocol: fr.Protocol}
	var archive bytes.Buffer
	z := zip.NewWriter(&archive)
	data, _ := json.Marshal(manifest)
	for name, contents := range map[string]string{"manifest.json": string(data), "handler.mjs": "export async function handler(input) { return input; }", "package.json": `{"name":"fixture","version":"1.0.0","type":"module"}`, "package-lock.json": `{"name":"fixture","version":"1.0.0","lockfileVersion":3,"packages":{"":{"name":"fixture","version":"1.0.0"}}}`} {
		h := &zip.FileHeader{Name: name, Method: zip.Store}
		h.SetMode(0600)
		w, e := z.CreateHeader(h)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = w.Write([]byte(contents)); e != nil {
			t.Fatal(e)
		}
	}
	if e := z.Close(); e != nil {
		t.Fatal(e)
	}
	dir, e := os.MkdirTemp("/tmp", "gateway-policy-")
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	fixture := func() (string, string) {
		path, e := filepath.EvalSymlinks(t.TempDir())
		if e != nil || os.Chmod(path, 0700) != nil {
			t.Fatal("dir")
		}
		root, h, e := g.OpenPrivateRoot(path)
		if e != nil {
			t.Fatal(e)
		}
		root.Close()
		return path, h
	}
	files, fi := fixture()
	journal, ji := fixture()
	state, si := fixture()
	root, e := os.OpenRoot(dir)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { root.Close() })
	observer, sign, _ := ed25519.GenerateKey(nil)
	public, key, _ := ed25519.GenerateKey(nil)
	_, challenge, _ := ed25519.GenerateKey(nil)
	receipt, receiptKey, _ := ed25519.GenerateKey(nil)
	journalPub, journalKey, _ := ed25519.GenerateKey(nil)
	policyPub, policyKey, _ := ed25519.GenerateKey(nil)
	wrap := make([]byte, 32)
	rand.Read(wrap)
	profile := GatewayProfile{Host: g.Host{OS: runtime.GOOS, Arch: runtime.GOARCH, DataRoot: fi, JournalRoot: ji}, LedgerRoot: si, EvidenceSHA256: strings.Repeat("c", 64), KeyID: "host", VaultID: "vault", ReceiptID: "receipt", Public: public, MaxStoredBytes: 1 << 30, MinFreeBytes: 1, MaxObjects: 100}
	cfg := config{Gateway: &GatewayIssuer{Profile: profile, Seed: key.Seed()}, Stage: "development", Deployment: uuid.New(), Role: "policy", Observer: observer, Seed: challenge.Seed()}
	obj := g.ObjectSpec{ProjectID: project, Environment: "development", Kind: "source", SHA256: artifact.Digest(archive.Bytes()), SizeBytes: int64(archive.Len())}
	scope := GatewayScope{cfg.Stage, cfg.Deployment, profile, obj}
	ticket := uuid.New()
	approve := func(purpose string, id uuid.UUID) string {
		t.Helper()
		now := time.Now().Unix()
		raw, _ := json.Marshal(struct {
			Scope           GatewayScope
			Ticket          uuid.UUID
			Issued, Expires int64
		}{scope, id, now, now + 200})
		msg, e := prepare(bytes.NewReader(raw), purpose)
		if e != nil {
			t.Fatal(e)
		}
		in, _ := json.Marshal(struct {
			Message, Signature []byte
			Observer           ed25519.PublicKey
		}{msg, ed25519.Sign(sign, msg), observer})
		packet, e := assemble(bytes.NewReader(in))
		var env sp.Envelope
		if e != nil || !exact(packet, &env) {
			t.Fatal("assembly")
		}
		name := purpose + "-" + env.Statement.Binding + ".json"
		if root.WriteFile(name, packet, 0600) != nil {
			t.Fatal("permit")
		}
		return name
	}
	admission, _ := bp.AdmissionPolicySHA256(2, 1000)
	approveBuildFixture(t, cfg, root, r, admission, sign, policyKey)
	open := func(name string) *bp.Store {
		t.Helper()
		cfg.Socket = filepath.Join(dir, name)
		ledger, e := pinnedLedger(state, si)
		if e != nil {
			t.Fatal(e)
		}
		t.Cleanup(func() { ledger.root.Close() })
		cfg.ledger = ledger
		authority := readinessEndpoint(t, cfg, root)
		plane := sp.DataPlane{Proof: authority}
		vault, e := g.NewAESVault("vault", map[string][]byte{"vault": wrap}, plane)
		if e != nil {
			t.Fatal(e)
		}
		signing, _ := g.NewEdSigner("receipt", receiptKey, plane)
		log, _ := g.NewEdSigner("journal", journalKey, plane)
		gateway, e := g.New(g.Options{Directory: files, RevocationDirectory: journal, Policy: plane, PolicyKeys: map[string]ed25519.PublicKey{"host": public}, Vault: vault, Signer: signing, SignerKeys: map[string]ed25519.PublicKey{"receipt": receipt}, Quota: plane, JournalSigner: log, JournalKeys: map[string]ed25519.PublicKey{"journal": journalPub}})
		if e != nil {
			t.Fatal(e)
		}
		t.Cleanup(func() { gateway.Close() })
		return &bp.Store{DB: db.DB, Gateway: gateway, GatewayKeys: map[string]ed25519.PublicKey{"receipt": receipt}, Policies: &sp.Policy{Proof: authority}, PolicyKeys: map[string]ed25519.PublicKey{"build": policyPub}, AdmissionPolicySHA256: admission}
	}
	s := open("first")
	upload := func() (bp.Source, error) {
		return s.UploadSource(ctx, principal, function, uuid.New(), manifest, archive.Bytes(), obj.SHA256)
	}
	approve("custody-put", ticket)
	if _, e := upload(); e == nil {
		t.Fatal("no capacity")
	}
	approve("custody-capacity", uuid.New())
	if _, e := upload(); e == nil {
		t.Fatal("foreign ticket")
	}
	approve("custody-capacity", ticket)
	src, e := upload()
	if e != nil {
		t.Fatal("upload", e)
	}
	if _, e = upload(); e == nil {
		t.Fatal("stat missing approval")
	}
	approve("custody-stat", ticket)
	reopened := open("reopened")
	s = reopened
	if dup, e := upload(); e != nil || dup.ID != src.ID {
		t.Fatal("duplicate", e)
	}
	if _, _, e := s.DownloadSource(ctx, principal, function, src.ID); e == nil {
		t.Fatal("open missing approval")
	}
	name := approve("custody-open", ticket)
	if _, e := s.ValidateSource(ctx, principal, function, src.ID, uuid.New()); e != nil {
		t.Fatal("validation", e)
	}
	result, _, e := s.DownloadSource(ctx, principal, function, src.ID)
	if e != nil || !bytes.Equal(result, archive.Bytes()) {
		t.Fatal("download", e)
	}
	if root.Remove(name) != nil {
		t.Fatal("withdrawal")
	}
	if _, _, e = s.DownloadSource(ctx, principal, function, src.ID); e == nil {
		t.Fatal("revoked open")
	}
	var total, charged int
	if e := db.QueryRow("SELECT count(*), sum(size_bytes) FROM functions_objects WHERE project_id=$1 AND kind='source' AND storage_charge_state='charged'", project).Scan(&total, &charged); e != nil || total != 1 || charged != archive.Len() {
		t.Fatal("duplicate charge", e)
	}
	entries, e := os.ReadDir(files)
	if e != nil {
		t.Fatal(e)
	}
	for _, entry := range entries {
		raw, e := os.ReadFile(filepath.Join(files, entry.Name()))
		if e != nil || bytes.Contains(raw, []byte("function handler(input)")) {
			t.Fatal("plaintext")
		}
	}
}

// Synthetic build metadata is confined to this test. No builder is started.
func approveBuildFixture(t *testing.T, c config, root *os.Root, r bp.Runtime, admission string, sign, key ed25519.PrivateKey) {
	t.Helper()
	engine, _ := buildpolicy.PolicySHA256(r.Language, r.Arch)
	tools, templates := map[string]string{}, map[string]string{}
	steps, _ := buildpolicy.Steps(r.Language)
	for _, step := range steps {
		tools[step.Argv[0]] = artifact.Digest([]byte("fixture " + step.Argv[0]))
	}
	for _, name := range buildpolicy.RequiredTemplates(r.Language) {
		templates[name] = artifact.Digest([]byte("fixture " + name))
	}
	stamp := artifact.Digest([]byte("fixture"))
	now := time.Now().UTC()
	offline := buildpolicy.Policy{Schema: buildpolicy.PolicySchemaV2, RuntimeID: r.Key, Language: r.Language, OS: r.OS, Arch: r.Arch, BudgetSchema: buildpolicy.BudgetV3, EnginePolicySHA256: engine, TargetRuntimeImageSHA256: r.ImageDigest, TargetAdapterSHA256: r.AdapterDigest, BuildRootSHA256: stamp, BuilderSHA256: stamp, Tools: tools, Templates: templates, CacheInventorySHA256: stamp, EvidenceSHA256: stamp, NotBefore: now.Add(-time.Minute), ExpiresAt: now.Add(time.Hour)}
	h, _ := buildpolicy.ProfileSHA256(offline)
	q := bp.RuntimePolicy{RuntimeID: r.ID, RuntimeKey: r.Key, ImageDigest: r.ImageDigest, AdapterDigest: r.AdapterDigest, Language: r.Language, Family: r.Family, OS: r.OS, Arch: r.Arch, ProfileSHA256: h, EvidenceSHA256: stamp, AdmissionPolicySHA256: admission, IssuedAt: now.Add(-time.Second), ExpiresAt: now.Add(30 * time.Minute), MaxProjectPendingBuilds: 2, MaxGlobalPendingBuilds: 1000}
	b, _ := json.Marshal(bp.OfflineRuntimePolicy{Schema: bp.OfflinePolicySchema, Runtime: q, Offline: offline})
	result, _ := json.Marshal(bp.Signed{KeyID: "build", Payload: b, Signature: ed25519.Sign(key, append([]byte(bp.OfflinePolicySchema+"\x00"), b...))})
	hash, _ := scopeHash(r)
	st := sp.Statement{Deployment: c.Deployment.String(), Purpose: "build", Binding: hash, Issued: now.Unix(), Expires: now.Unix() + 200, Result: result}
	body, _ := json.Marshal(st)
	packet, _ := json.Marshal(sp.Envelope{Statement: st, Signature: ed25519.Sign(sign, append([]byte(sp.Domain), body...))})
	if e := root.WriteFile("build-"+hash+".json", packet, 0600); e != nil {
		t.Fatal(e)
	}
}
