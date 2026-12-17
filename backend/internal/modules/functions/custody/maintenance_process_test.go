package custody

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"github.com/google/uuid"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	g "superso.io/core/internal/modules/functions/gateway"
	"testing"
	"time"
)

type inventoryFixture struct {
	policy ed25519.PrivateKey
	host   g.Host
}

func fixtureDigest(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }
func (f *inventoryFixture) Attest(_ context.Context, op string, s g.ObjectSpec, h g.Host) (g.Signed, error) {
	f.host = h
	data, _ := json.Marshal(s)
	now := time.Now().UTC()
	raw, _ := json.Marshal(g.PolicyClaim{ObjectSHA256: fixtureDigest(data), Operation: op, Host: h, EvidenceSHA256: fixtureDigest([]byte("local")), IssuedAt: now, ExpiresAt: now.Add(55 * time.Second), MaxStoredBytes: 1 << 30, MinFreeBytes: 1, MaxObjects: 100})
	return g.Signed{KeyID: "policy", Payload: raw, Signature: ed25519.Sign(f.policy, append([]byte("superso.functions.private-object-policy/1\x00"), raw...))}, nil
}
func (f *inventoryFixture) Allow(context.Context, string, g.ObjectSpec, string) error { return nil }
func (f *inventoryFixture) Reserve(_ context.Context, s g.ObjectSpec, _ int64) (string, error) {
	return s.ID.String(), nil
}
func (f *inventoryFixture) Published(context.Context, string, g.ObjectSpec) error { return nil }
func (f *inventoryFixture) Aborted(context.Context, string, g.ObjectSpec) error   { return nil }
func (f *inventoryFixture) Erased(context.Context, g.ObjectSpec) error            { return g.ErrDenied }
func (f *inventoryFixture) Reconcile(context.Context, g.ObjectSpec, bool) error   { return g.ErrDenied }
func TestMaintenanceProcess(t *testing.T) {
	db := setup(t).s.DB
	f := gatewayReferenceGraph(t, db, "input")
	ctx := context.Background()
	gen := func() ed25519.PrivateKey {
		_, k, e := ed25519.GenerateKey(nil)
		if e != nil {
			t.Fatal(e)
		}
		return k
	}
	ring := func(id string, k ed25519.PrivateKey) map[string]ed25519.PublicKey {
		return map[string]ed25519.PublicKey{id: k.Public().(ed25519.PublicKey)}
	}
	p := &inventoryFixture{policy: gen()}
	signer, journal, inventory := gen(), gen(), gen()
	wrap := gen().Seed()
	vault, e := g.NewAESVault("vault", map[string][]byte{"vault": wrap}, p)
	if e != nil {
		t.Fatal(e)
	}
	receipt, _ := g.NewEdSigner("receipt", signer, p)
	revoker, _ := g.NewEdSigner("journal", journal, p)
	base, e := os.MkdirTemp("/tmp", "maint-")
	if e != nil {
		t.Fatal(e)
	}
	defer os.RemoveAll(base)
	base, e = filepath.EvalSymlinks(base)
	if e != nil {
		t.Fatal(e)
	}
	data, rev := filepath.Join(base, "data"), filepath.Join(base, "revocations")
	if os.Mkdir(data, 0700) != nil || os.Mkdir(rev, 0700) != nil {
		t.Fatal("directories")
	}
	store, e := g.New(g.Options{Directory: data, RevocationDirectory: rev, Policy: p, PolicyKeys: ring("policy", p.policy), Vault: vault, Signer: receipt, SignerKeys: ring("receipt", signer), JournalSigner: revoker, JournalKeys: ring("journal", journal), Quota: p})
	if e != nil {
		t.Fatal(e)
	}
	defer store.Close()
	obj := f.observation.Object
	content := []byte("a")
	digest := fixtureDigest(content)
	obj.StorageKey = strings.Replace(obj.StorageKey, obj.SHA256, digest, 1)
	obj.SHA256 = digest
	gatewayReferenceExec(t, db, "UPDATE functions_objects SET storage_key=$2,sha256=$3,storage_charge_state='charged',storage_charged_bytes=1,storage_charge_origin='direct',storage_charge_ref=id,storage_charged_at=clock_timestamp() WHERE id=$1", obj.ID, obj.StorageKey, digest)
	gatewayReferenceExec(t, db, "UPDATE functions_quotas SET storage_bytes=1 WHERE project_id=$1", f.project)
	if _, e = store.Put(ctx, obj, bytes.NewReader(content)); e != nil {
		t.Fatal(e)
	}
	// A separate project's ciphertext must never need an erasure grant.
	other := obj
	other.ProjectID, other.ID = uuid.New(), uuid.New()
	other.StorageKey = strings.NewReplacer(obj.ProjectID.String(), other.ProjectID.String(), obj.ID.String(), other.ID.String()).Replace(obj.StorageKey)
	if _, e := store.Put(ctx, other, bytes.NewReader(content)); e != nil {
		t.Fatal(e)
	}
	obs, e := store.InspectPublished(ctx, obj)
	if e != nil {
		t.Fatal(e)
	}
	if os.Getenv("SUPERSO_MAINTENANCE_AGING") == "1" {
		t.Log("waiting for actual minimum age")
		time.Sleep(time.Until(obs.CreatedAt.Add(602 * time.Second)))
	}
	binary := filepath.Join(base, "gateway")
	if e = exec.Command("go", "build", "-o", binary, "../../../../cmd/functions-gateway").Run(); e != nil {
		t.Fatal(e)
	}
	var socket, role, database string
	if e = db.QueryRow("SELECT current_setting('unix_socket_directories'),current_user,current_database()").Scan(&socket, &role, &database); e != nil {
		t.Fatal(e)
	}
	var zero int64
	now := time.Now().UTC()
	permit := MaintenancePermit{Observation: obs, Issued: now, Expires: now.Add(45 * time.Second), Admissions: &zero, Leases: &zero}
	msg, _ := permit.Statement()
	scan, _ := p.Attest(ctx, "reconcile", g.ObjectSpec{}, p.host)
	target, _ := p.Attest(ctx, "reconcile-object", obj, p.host)
	profile := struct {
		Stage, Directory, Journal, Socket, Role, Database string
		Inventory, Policy, Receipt                        ed25519.PublicKey
		Wrap, JournalSeed                                 []byte
		Permit                                            MaintenancePermit
		Signature                                         []byte
		Scan, Target                                      g.Signed
	}{"development", data, rev, socket, role, database, inventory.Public().(ed25519.PublicKey), p.policy.Public().(ed25519.PublicKey), signer.Public().(ed25519.PublicKey), wrap, journal.Seed(), permit, ed25519.Sign(inventory, msg), scan, target}
	state := filepath.Join(base, "state")
	if os.Mkdir(state, 0700) != nil {
		t.Fatal("timer state")
	}
	invoke := func(mode string) error {
		raw, err := json.Marshal(profile)
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(base, "profile")
		if os.WriteFile(path, raw, 0600) != nil {
			t.Fatal("profile")
		}
		cmd := exec.Command(binary, "reconcile", path, fixtureDigest(raw))
		if mode != "" {
			pin := filepath.Join(base, "pin")
			if os.WriteFile(pin, []byte(fixtureDigest(raw)), 0600) != nil {
				t.Fatal("timer pin")
			}
			cmd = exec.Command(binary, "tick", mode, path, pin, state)
		}
		cmd.Env = []string{}
		return cmd.Run()
	}
	profile.Signature[0] ^= 1
	if invoke("") == nil || invoke("development") == nil {
		t.Fatal("invalid permit")
	}
	profile.Signature[0] ^= 1
	if invoke("staging") == nil || invoke("production") == nil {
		t.Fatal("cross-stage permit")
	}
	if _, e := os.Lstat(filepath.Join(state, "last")); !os.IsNotExist(e) {
		t.Fatal("denial consumed permit")
	}
	err := invoke("development")
	aged := os.Getenv("SUPERSO_MAINTENANCE_AGING") == "1"
	if (err == nil) != aged {
		t.Fatalf("unexpected reconciliation result %v", err)
	}
	if !aged {
		failure, ok := err.(*exec.ExitError)
		if !ok || failure.ExitCode() != 75 {
			t.Fatal("did not reach authenticated scan", err)
		}
	}
	used := int64(1)
	if aged {
		used = 0
	}
	var bytesCharged int64
	if e = db.QueryRow("SELECT storage_bytes FROM functions_quotas WHERE project_id=$1", f.project).Scan(&bytesCharged); e != nil || bytesCharged != used {
		t.Fatal("accounting", bytesCharged, e)
	}
	if _, e = store.InspectPublished(ctx, obj); (e == nil) == aged {
		t.Fatal("physical custody", e)
	}
	if _, e := store.InspectPublished(ctx, other); e != nil {
		t.Fatal("unrelated ciphertext affected")
	}
	if _, e := os.Stat(filepath.Join(state, "last")); e != nil {
		t.Fatal("missing checkpoint")
	}
	if retry, ok := invoke("development").(*exec.ExitError); !ok || retry.ExitCode() != 75 {
		t.Fatal("timer replay not suppressed")
	}
	if aged && invoke("") == nil {
		t.Fatal("unexpected duplicate erasure")
	}
}
