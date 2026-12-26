package main

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"math/big"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"superso.io/core/internal/database"
	core "superso.io/core/internal/migrations"
	admin "superso.io/core/internal/modules/admin/migrations"
	bp "superso.io/core/internal/modules/functions/buildpolicy"
	"superso.io/core/internal/modules/functions/cursor"
	"superso.io/core/internal/modules/functions/migrations"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	na "superso.io/core/internal/modules/functions/nativeassembly"
	sp "superso.io/core/internal/modules/functions/supervisorproof"
	"superso.io/core/internal/modules/functions/triggers"
	project "superso.io/core/internal/modules/project/migrations"
	"superso.io/core/internal/modules/realtime/engine"
	"testing"
	"time"
)

func fixtureTransport(t *testing.T) na.Transport {
	pub, k, e := ed25519.GenerateKey(nil)
	if e != nil {
		t.Fatal(e)
	}
	c := &x509.Certificate{SerialNumber: big.NewInt(1), NotBefore: time.Now().Add(-time.Minute), NotAfter: time.Now().Add(time.Hour), IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign | x509.KeyUsageDigitalSignature}
	der, e := x509.CreateCertificate(rand.Reader, c, c, pub, k)
	if e != nil {
		t.Fatal(e)
	}
	raw, e := x509.MarshalPKCS8PrivateKey(k)
	if e != nil {
		t.Fatal(e)
	}
	cert := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	return na.Transport{Certificate: cert, Key: pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: raw}), CA: cert}
}
func TestNativeProfileStartsAndDrains(t *testing.T)     { exerciseProfile(t, false, false) }
func TestAuthorityServiceControlLifecycle(t *testing.T) { exerciseProfile(t, true, false) }

// Temporary registration exists solely in this serial test binary. Preserve the
// canonical ten-migration startup catalog, even if a rehearsal fails.
func TestDisposableTriggerProfile(t *testing.T) {
	baseline := migrations.All
	if len(baseline) != 10 {
		t.Fatal("renew disposable registration decision")
	}
	t.Cleanup(func() { migrations.All = baseline })
	catalog := append([]core.Migration(nil), baseline...)
	for _, item := range []struct{ name, file, digest string }{
		{migrations.TriggerName, "011_trigger_admission_proof.sql", migrations.TriggerDigest},
		{migrations.HTTPName, "012_http_admission_proof.sql", migrations.HTTPDigest},
		{migrations.DocumentName, "013_document_admission_proof.sql", migrations.DocumentDigest},
	} {
		body, err := os.ReadFile(filepath.Join("../../internal/modules/functions/migrations", item.file))
		digest := sha256.Sum256(body)
		if err != nil || hex.EncodeToString(digest[:]) != item.digest {
			t.Fatal("migration pin mismatch", item.name)
		}
		catalog = append(catalog, core.Migration{Name: item.name, SQL: string(body)})
	}
	migrations.All = catalog
	exerciseProfile(t, true, true)
}

func exerciseProfile(t *testing.T, process, rehearsal bool) {
	db, _ := testutil.New(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	all := append(append(append([]core.Migration{}, admin.All...), project.All...), migrations.All...)
	if rehearsal {
		all = startupMigrations(true)
	}
	if e := core.NewRunner(db).Run(ctx, all); e != nil {
		t.Fatal(e)
	}
	exerciseProfileOnDB(t, db, ctx, process, rehearsal, nil)
}

func exerciseProfileOnDB(t *testing.T, db *database.DB, ctx context.Context, process, rehearsal bool, allowShare func()) {
	t.Helper()
	dir, e := os.MkdirTemp("/tmp", "role-")
	if e != nil {
		t.Fatal(e)
	}
	defer os.RemoveAll(dir)
	peer, role := filepath.Join(dir, "physical"), filepath.Join(dir, "policy")
	physical, e := net.Listen("unix", peer)
	if e != nil {
		t.Fatal(e)
	}
	defer physical.Close()
	policy, e := net.Listen("unix", role)
	if e != nil {
		t.Fatal(e)
	}
	defer policy.Close()
	for _, name := range []string{peer, role} {
		if e := os.Chmod(name, 0600); e != nil {
			t.Fatal(e)
		}
	}
	pub, issuer, e := ed25519.GenerateKey(nil)
	if e != nil {
		t.Fatal(e)
	}
	secret := func() []byte {
		_, key, err := ed25519.GenerateKey(nil)
		if err != nil {
			t.Fatal(err)
		}
		return key.Seed()
	}
	ring := func() map[string][]byte { return map[string][]byte{"k": secret()} }
	public := func() map[string]ed25519.PublicKey {
		return map[string]ed25519.PublicKey{"k": ed25519.NewKeyFromSeed(secret()).Public().(ed25519.PublicKey)}
	}
	addr, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	address := addr.Addr().String()
	addr.Close()
	hash := strings.Repeat("e", 64)
	p := na.Profile{DocumentEvents: process, Stage: "staging", ControlAddress: address, GatewayAddress: "127.0.0.1:9443", GatewayFingerprint: hash, Deployment: uuid.New(), ReceiptDirectory: dir, PhysicalSocket: peer, PolicySocket: role, PhysicalIssuer: public()["k"], PolicyIssuer: pub, ControlTLS: fixtureTransport(t), GatewayTLS: fixtureTransport(t), ActiveID: "k", Replay: ring(), Input: ring(), Operations: ring(), Wrapping: ring(), SecretMAC: secret(), AssignmentSeed: secret(), CapabilitySeed: secret(), ReceiptKeys: public(), VerifierKeys: public(), BuildKeys: public(), ArtifactKeys: public(), ScanKeys: public(), ReadinessKeys: public(), BuildDigest: hash, ScanDigest: hash, ReadinessDigest: hash, Slots: map[string]int{"build": 1, "execution": 1, "readiness": 1}, TransferSlots: 1, Rate: 1, SweepSeconds: 1}
	signer := ed25519.NewKeyFromSeed(secret())
	p.BuildBootAuthority = signer.Public().(ed25519.PublicKey)
	engineHash, _ := bp.PolicySHA256("javascript", "amd64")
	body, _ := json.Marshal(bp.Policy{Schema: bp.PolicySchemaV2, BudgetSchema: bp.BudgetV3, RuntimeID: "node-test", Language: "javascript", OS: "linux", Arch: "amd64", EnginePolicySHA256: engineHash, BuilderSHA256: hash, BuildRootSHA256: strings.Repeat("d", 64), TargetAdapterSHA256: hash, TargetRuntimeImageSHA256: hash, EvidenceSHA256: hash, CacheInventorySHA256: hash, NotBefore: time.Now().UTC().Add(-time.Minute), ExpiresAt: time.Now().UTC().Add(time.Hour), Tools: map[string]string{"/superso/bin/node": hash, "/superso/bin/npm": hash}, Templates: map[string]string{}})
	p.BuildPolicyApprovals = []bp.Detached{{Payload: body, Signature: ed25519.Sign(signer, append([]byte(bp.PolicySchemaV2+"\x00"), body...))}}

	if rehearsal {
		p.TriggerInput, p.HTTPInput, p.DocumentInput = ring(), ring(), ring()
		p.HTTPTransport = na.HTTPTransport{Socket: filepath.Join(dir, "events"), Slots: 2, Connections: 4, Attempts: 20, MaxBytes: 2 << 20}
	}
	raw, e := json.Marshal(p)
	if e != nil {
		t.Fatal(e)
	}
	path := filepath.Join(dir, "profile")
	sum := sha256.Sum256(raw)
	pin := hex.EncodeToString(sum[:])
	if e := os.WriteFile(path, raw, 0600); e != nil {
		t.Fatal(e)
	}
	if rehearsal {
		// Existing profiles with no build trust or artifact reviews remain usable.
		disabled := p
		disabled.Slots = map[string]int{"execution": 1, "readiness": 1, "build": 0}
		disabled.BuildBootAuthority, disabled.BuildPolicyApprovals, disabled.VerifierKeys = nil, nil, nil
		old, err := json.Marshal(disabled)
		oldPath := filepath.Join(dir, "disabled")
		if err != nil || os.WriteFile(oldPath, old, 0600) != nil {
			t.Fatal("disabled fixture")
		}
		h := sha256.Sum256(old)
		if _, e := na.ReadProfile(oldPath, hex.EncodeToString(h[:]), "staging"); e != nil {
			t.Fatal("disabled profile", e)
		}
		for _, change := range []func(*na.Profile){
			func(q *na.Profile) { *q = disabled; q.ArtifactReviews = true },
			func(q *na.Profile) { q.Slots = disabled.Slots; q.VerifierKeys = nil },
			func(q *na.Profile) { q.VerifierKeys = nil },
			func(q *na.Profile) { q.VerifierKeys = map[string]ed25519.PublicKey{"alias": q.ReceiptKeys["k"]} },
			func(q *na.Profile) { q.VerifierKeys = q.ScanKeys },
			func(q *na.Profile) { q.VerifierKeys = q.ArtifactKeys },
			func(q *na.Profile) { q.BuildPolicyApprovals = nil; q.BuildBootAuthority = nil },
			func(q *na.Profile) { q.BuildBootAuthority = public()["k"] },
			func(q *na.Profile) {
				q.BuildPolicyApprovals = append(q.BuildPolicyApprovals, q.BuildPolicyApprovals[0])
			},
			func(q *na.Profile) { q.TriggerInput = nil; q.HTTPInput = nil; q.HTTPTransport = na.HTTPTransport{} },
			func(q *na.Profile) { q.DocumentEvents = false },
			func(q *na.Profile) { q.DocumentInput = q.HTTPInput },
		} {
			q := p
			change(&q)
			invalid, e := json.Marshal(q)
			badPath := filepath.Join(dir, "invalid-profile")
			if e != nil || os.WriteFile(badPath, invalid, 0600) != nil {
				t.Fatal("negative fixture")
			}
			h := sha256.Sum256(invalid)
			if _, e := na.ReadProfile(badPath, hex.EncodeToString(h[:]), "staging"); e == nil {
				t.Fatal("accepted invalid native approval or document key")
			}
		}
	}
	t.Setenv("FUNCTIONS_NATIVE_PROFILE_FILE", path)
	t.Setenv("FUNCTIONS_NATIVE_PROFILE_SHA256", pin)
	if err := os.Chmod(path, 0440); err != nil {
		t.Fatal(err)
	}
	if _, err := na.ReadProfile(path, pin, "staging"); err == nil {
		t.Fatal("group-readable profile accepted")
	}
	if err := os.Chmod(path, 0400); err != nil {
		t.Fatal(err)
	}
	clearNativeEndpointOverrides(t)
	t.Setenv("SUPERSO_BACKGROUND_WORKERS", "management")
	if validateNativeProfile("staging", fixtureNativeEndpoint) == nil {
		t.Fatal("management-only worker selection enabled native Functions")
	}
	t.Setenv("SUPERSO_BACKGROUND_WORKERS", "management,infrastructure")
	if validateNativeProfile("staging", strings.Replace(fixtureNativeEndpoint, ":5432", ":6432", 1)) == nil {
		t.Fatal("valid profile admitted a pooled staging connection")
	}
	if err := validateNativeProfile("staging", fixtureNativeEndpoint); err != nil {
		t.Fatal("native staging worker selection", err)
	}
	t.Setenv("SUPERSO_BACKGROUND_WORKERS", "infrastructure")
	if validateNativeProfile("development", fixtureNativeEndpoint) == nil || validateNativeProfile("production", fixtureNativeEndpoint) == nil {
		t.Fatal("foreign profile")
	}
	if e := validateNativeProfile("staging", fixtureNativeEndpoint); e != nil {
		t.Fatal(e)
	}
	if _, e := na.ReadProfile(path, hash, "staging"); e == nil {
		t.Fatal("unapproved profile")
	}
	control := sp.ControlScope{Stage: "staging", ConfigSHA256: pin}
	if e := db.QueryRow("SELECT current_database(),current_user,coalesce(host(inet_server_addr()),'local'),coalesce(inet_server_port(),0)").Scan(&control.Database, &control.Role, &control.Server, &control.Port); e != nil {
		t.Fatal(e)
	}
	expected, _ := json.Marshal(control)
	binding := sha256.Sum256(expected)
	var setApproval func(bool)
	if process {
		policy.Close()
		observer, signer, err := ed25519.GenerateKey(nil)
		if err != nil {
			t.Fatal(err)
		}
		records := filepath.Join(dir, "observations")
		if os.Mkdir(records, 0700) != nil {
			t.Fatal("authority observations")
		}
		profile := struct {
			Stage, Role, Socket, Directory string
			Deployment                     uuid.UUID
			Observer                       ed25519.PublicKey
			Seed                           []byte
		}{"staging", "policy", role, records, p.Deployment, observer, issuer.Seed()}
		encoded, err := json.Marshal(profile)
		config := filepath.Join(dir, "authority")
		if err != nil || os.WriteFile(config, encoded, 0600) != nil {
			t.Fatal("authority profile")
		}
		digest := sha256.Sum256(encoded)
		binary := filepath.Join(dir, "functions-authority")
		build := exec.CommandContext(ctx, "go", "build", "-o", binary, "../functions-authority")
		if err := build.Run(); err != nil {
			t.Fatal("build authority", err)
		}
		cmd := exec.CommandContext(ctx, binary, "run", config, hex.EncodeToString(digest[:]))
		cmd.Env = []string{}
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		defer func() {
			_ = cmd.Process.Signal(os.Interrupt)
			if err := cmd.Wait(); err != nil {
				t.Error(err)
			}
		}()
		for until := time.Now().Add(4 * time.Second); ; {
			if info, err := os.Lstat(role); err == nil && info.Mode().Perm() == 0660 {
				break
			}
			if time.Now().After(until) {
				t.Fatal("authority socket absent")
			}
			time.Sleep(10 * time.Millisecond)
		}
		file := filepath.Join(records, "control-"+hex.EncodeToString(binding[:])+".json")
		setApproval = func(approve bool) {
			if !approve {
				if os.Remove(file) != nil {
					t.Fatal("revoke")
				}
				return
			}
			now := time.Now().Unix()
			st := sp.Statement{Deployment: p.Deployment.String(), Purpose: "control", Binding: hex.EncodeToString(binding[:]), Issued: now, Expires: now + 60, Result: json.RawMessage("true")}
			data, _ := json.Marshal(st)
			packet, _ := json.Marshal(sp.Envelope{Statement: st, Signature: ed25519.Sign(signer, append([]byte(sp.Domain), data...))})
			if os.WriteFile(file, packet, 0600) != nil {
				t.Fatal("publish authorization")
			}
		}
	} else {
		approve := false
		// The synthetic signer knows one precomputed tuple only and cannot sign a worker decision.
		allow := make(chan bool, 1)
		finished := make(chan struct{})
		defer func() { policy.Close(); <-finished }()
		go func() {
			defer close(finished)
			for {
				c, err := policy.Accept()
				if err != nil {
					return
				}
				c.SetDeadline(time.Now().Add(time.Second))
				var req sp.Request
				if json.NewDecoder(c).Decode(&req) == nil && req.Purpose == "control" && req.Deployment == p.Deployment.String() && req.Binding == hex.EncodeToString(binding[:]) && string(req.Subject) == string(expected) {
					select {
					case approve = <-allow:
					default:
					}
					ok, _ := json.Marshal(approve)
					now := time.Now().Unix()
					st := sp.Statement{Challenge: req.Challenge, Deployment: req.Deployment, Purpose: req.Purpose, Binding: req.Binding, Issued: now, Expires: now + 10, Result: ok}
					b, _ := json.Marshal(st)
					packet, _ := json.Marshal(sp.Envelope{Statement: st, Signature: ed25519.Sign(issuer, append([]byte(sp.Domain), b...))})
					c.Write(packet)
				}
				c.Close()
			}
		}()
		setApproval = func(v bool) { allow <- v }
	}
	if _, e := prepareNativeFunctions(true, db.DB, "staging"); e == nil {
		t.Fatal("denied control started")
	}
	setApproval(true)
	if allowShare != nil {
		if unexpected, err := prepareNativeFunctions(true, db.DB, "staging"); err == nil {
			unexpected.Close()
			t.Fatal("accepted document worker without FOR SHARE privileges")
		}
		allowShare()
	}
	profile, e := prepareNativeFunctions(true, db.DB, "staging")
	if e != nil {
		t.Fatal(e)
	}
	if rehearsal {
		if !profile.DocumentEvents || profile.Schedules == nil {
			t.Fatal("missing document control plane")
		}
		native, ok := profile.Schedules.Admission.(*triggers.NativeAdmission)
		if !ok || native == nil || native.Documents == nil || native.Documents.DocumentDatabase() != db.DB {
			t.Fatal("unbound document admission")
		}
	}
	cur, e := cursor.New(secret())
	if e != nil {
		t.Fatal(e)
	}
	app := fiber.New()
	done, e := runNativeFunctions(ctx, profile, db.DB, cur, &engine.Hub{}, app.Group("/api/v1"), app.Group("/v1"), "fixture")
	if e != nil {
		t.Fatal(e)
	}
	if rehearsal {
		tr := &http.Transport{DialContext: func(c context.Context, _, _ string) (net.Conn, error) {
			return new(net.Dialer).DialContext(c, "unix", p.HTTPTransport.Socket)
		}}
		defer tr.CloseIdleConnections()
		client := &http.Client{Transport: tr, Timeout: time.Second * 4}
		resp, err := client.Get("http://private/invalid")
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != 404 || resp.Header.Get("Cache-Control") != "no-store" {
			t.Fatal("private transport guard")
		}
	}
	if process {
		// Confirm the opt-in profile reaches the active background job graph.
		// Producer tests separately exercise trigger fanout and transactional rollback.
		var id uuid.UUID
		err := db.QueryRow(`WITH a AS (INSERT INTO admins(email,password_hash,full_name,username)
 VALUES('approval@example.invalid','fixture','fixture','approval') RETURNING id),
 p AS (INSERT INTO projects(developer_id,name,slug) SELECT id,'fixture','fixture' FROM a RETURNING id)
 INSERT INTO functions_outbox(project_id,environment,event_id,event_type,resource_id,schema_version,occurred_at,depth)
 SELECT id,'development',$1,'database.document.created',$2,1,clock_timestamp(),0 FROM p RETURNING id`, uuid.New(), uuid.New()).Scan(&id)
		if err != nil {
			t.Fatal(err)
		}
		for until := time.Now().Add(5 * time.Second); ; {
			var published bool
			if err = db.QueryRow("SELECT published_at IS NOT NULL FROM functions_outbox WHERE id=$1", id).Scan(&published); err != nil {
				t.Fatal(err)
			}
			if published {
				break
			}
			if time.Now().After(until) {
				t.Fatal("supervised outbox sweep missing")
			}
			time.Sleep(30 * time.Millisecond)
		}
	}
	setApproval(false)
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("revocation not reported")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("authority expiry did not stop listener")
	}
	if rehearsal {
		if _, e := os.Lstat(p.HTTPTransport.Socket); !os.IsNotExist(e) {
			t.Fatal("event socket still present")
		}
	}
	reopened, e := net.Listen("tcp", address)
	if e != nil {
		t.Fatal("listener still open")
	}
	reopened.Close()
}

const fixtureNativeEndpoint = "postgresql://superso_stage_local@127.0.0.1:5432/superso_staging?sslmode=disable"

func clearNativeEndpointOverrides(t *testing.T) {
	t.Helper()
	for _, key := range []string{"PGSERVICE", "PGSERVICEFILE", "PGHOST", "PGHOSTADDR", "PGPORT"} {
		t.Setenv(key, "")
	}
}

func TestNativeStagingEndpoint(t *testing.T) {
	clearNativeEndpointOverrides(t)
	if !nativeStageEndpoint(fixtureNativeEndpoint, "staging") || !nativeStageEndpoint(strings.Replace(fixtureNativeEndpoint, "disable", "verify-full", 1), "staging") {
		t.Fatal("direct staging endpoint refused")
	}
	for _, change := range [][2]string{
		{":5432", ":6432"}, {":5432", ""}, {"127.0.0.1", "localhost"},
		{"superso_staging", "superso_production"}, {"superso_stage_local", "superso_staging_ddl"},
		{"disable", "disable&port=6432"}, {"disable", "disable&host=localhost"},
		{"disable", "disable&service=proxy"}, {"disable", "disable&%70ort=6432"},
		{"disable", "disable#ignored"}, {":5432", ":5432,127.0.0.1:6432"},
	} {
		if nativeStageEndpoint(strings.Replace(fixtureNativeEndpoint, change[0], change[1], 1), "staging") {
			t.Fatalf("accepted synthetic override %q", change)
		}
	}
	for _, key := range []string{"PGSERVICE", "PGSERVICEFILE", "PGHOST", "PGHOSTADDR", "PGPORT"} {
		t.Setenv(key, "override")
		if nativeStageEndpoint(fixtureNativeEndpoint, "staging") {
			t.Fatalf("accepted %s override", key)
		}
		t.Setenv(key, "")
	}
}

func TestNativeStageEndpointProduction(t *testing.T) {
	prod := "postgres://superso_live:x@127.0.0.1:5432/superso_production?sslmode=disable"
	if !nativeStageEndpoint(prod, "production") {
		t.Fatal("production endpoint refused")
	}
	if nativeStageEndpoint(prod, "staging") || nativeStageEndpoint(fixtureNativeEndpoint, "production") {
		t.Fatal("cross-stage endpoint accepted")
	}
	for _, bad := range []string{
		"postgres://superso_stage_local:x@127.0.0.1:5432/superso_production?sslmode=disable",
		"postgres://superso_live:x@127.0.0.1:5432/superso_staging?sslmode=disable",
		"postgres://superso_live:x@10.0.0.1:5432/superso_production?sslmode=disable",
	} {
		if nativeStageEndpoint(bad, "production") {
			t.Fatalf("accepted %s", bad)
		}
	}
}
