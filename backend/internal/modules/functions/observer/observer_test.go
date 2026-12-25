package observer

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/google/uuid"
	d "superso.io/core/internal/modules/functions/deployments"
	sp "superso.io/core/internal/modules/functions/supervisorproof"
	w "superso.io/core/internal/modules/functions/workerengine"
)

type facts struct {
	active, qualified bool
	owner             uuid.UUID
	err               error
	exec              ExecutionTruth
	execErr           error
	caps              json.RawMessage
	keyActive         bool
	artifactKey       string
	version           VersionTruth
	profiles          []StoredProfile
	build             BuildTruth
	manifest          string
	cfgHash, cfgSnap  string
	cfgRes            d.Resources
	configErr         error
	recorded          bool
	live              bool
}

func (f *facts) ActiveExecution(context.Context, uuid.UUID, string, uuid.UUID, uuid.UUID) (ExecutionTruth, error) {
	return f.exec, f.execErr
}
func (f *facts) WorkerCapabilities(context.Context, uuid.UUID) (json.RawMessage, error) {
	return f.caps, f.err
}
func (f *facts) ApplicationKeyActive(context.Context, uuid.UUID, uuid.UUID) (bool, error) {
	return f.keyActive, f.err
}
func (f *facts) ArtifactSigningKey(context.Context, uuid.UUID) (string, error) {
	return f.artifactKey, f.err
}
func (f *facts) Version(context.Context, uuid.UUID, string, uuid.UUID, uuid.UUID) (VersionTruth, error) {
	return f.version, f.err
}
func (f *facts) Build(context.Context, uuid.UUID, string, uuid.UUID, uuid.UUID, uuid.UUID) (BuildTruth, error) {
	return f.build, f.err
}
func (f *facts) ManifestIdentity(context.Context, uuid.UUID, string, uuid.UUID, uuid.UUID) (string, error) {
	return f.manifest, f.err
}
func (f *facts) Configuration(context.Context, uuid.UUID, string, uuid.UUID, uuid.UUID) (string, d.Resources, string, error) {
	if f.configErr != nil {
		return "", d.Resources{}, "", f.configErr
	}
	return f.cfgHash, f.cfgRes, f.cfgSnap, f.err
}
func (f *facts) FunctionLive(context.Context, uuid.UUID, string, uuid.UUID) (bool, error) {
	return f.live, f.err
}
func (f *facts) ObjectRecorded(context.Context, uuid.UUID, string, string, string, int64) (bool, error) {
	return f.recorded, f.err
}
func (f *facts) PreparingProfiles(context.Context, uuid.UUID, string, uuid.UUID, uuid.UUID, uuid.UUID) ([]StoredProfile, error) {
	return f.profiles, f.err
}

func (f *facts) WorkerActive(context.Context, uuid.UUID, string, string) (bool, error) {
	return f.active, f.err
}
func (f *facts) RuntimeQualified(context.Context, string) (bool, error) { return f.qualified, f.err }
func (f *facts) ProjectOwner(context.Context, uuid.UUID) (uuid.UUID, error) {
	return f.owner, f.err
}

type memory struct {
	offers    []Offer
	published map[string][]byte
	done      int
}

func (m *memory) Offers(context.Context) ([]Offer, error) { return m.offers, nil }
func (m *memory) Done(context.Context, Offer) error       { m.done++; return nil }
func (m *memory) Publish(_ context.Context, n string, b []byte) error {
	m.published[n] = b
	return nil
}

type fixture struct {
	o      *Observer
	f      *facts
	m      *memory
	pub    ed25519.PublicKey
	worker Worker
	now    time.Time
}

func newFixture(t *testing.T) *fixture {
	pub, seed, _ := ed25519.GenerateKey(nil)
	wk := Worker{ID: uuid.New(), Pool: "execution", CertificateSHA256: fmt.Sprintf("%064x", 5)}
	now := time.Unix(1798100000, 0)
	fx := &fixture{f: &facts{active: true, qualified: true}, m: &memory{published: map[string][]byte{}}, pub: pub, worker: wk, now: now}
	owner := uuid.New()
	fx.f.owner = owner
	fx.o = &Observer{Seed: seed, Facts: fx.f, Out: fx.m, Lifetime: 120 * time.Second, Now: func() time.Time { return fx.now },
		Manifest: Manifest{Stage: "staging", Deployment: uuid.New(), Role: "physical", Runtime: "python-v1", Workers: []Worker{wk},
			Purposes: []string{"peer"}, MaxPerMinute: 60, NotAfter: now.Add(time.Hour).Unix(), OwnerID: owner, Projects: []uuid.UUID{uuid.New()}}}
	return fx
}

func (fx *fixture) peerOffer(p w.Peer, runtime string) Offer {
	raw, _ := json.Marshal(sp.PeerRuntime{Peer: p, Runtime: runtime})
	h := sha256.Sum256(raw)
	return Offer{Deployment: fx.o.Manifest.Deployment.String(), Purpose: "peer", Binding: hex.EncodeToString(h[:]), Subject: raw}
}

func (fx *fixture) peer() w.Peer {
	return w.Peer{ID: fx.worker.ID, Pool: fx.worker.Pool, CertificateFingerprint: fx.worker.CertificateSHA256}
}

func verify(t *testing.T, pub ed25519.PublicKey, record []byte) sp.Statement {
	var env sp.Envelope
	if json.Unmarshal(record, &env) != nil {
		t.Fatal("envelope")
	}
	body, _ := json.Marshal(env.Statement)
	if !ed25519.Verify(pub, append([]byte(sp.Domain), body...), env.Signature) {
		t.Fatal("observer signature")
	}
	return env.Statement
}

func TestSignsPeerOnlyOnIndependentFacts(t *testing.T) {
	fx := newFixture(t)
	f := fx.peerOffer(fx.peer(), "python-v1")
	rec, e := fx.o.Decide(context.Background(), f)
	if e != nil {
		t.Fatal(e)
	}
	st := verify(t, fx.pub, rec)
	if st.Purpose != "peer" || st.Binding != f.Binding || st.Challenge != "" || string(st.Result) != "true" || st.Expires-st.Issued != 120 {
		t.Fatalf("statement %+v", st)
	}
}

func TestRefusals(t *testing.T) {
	cases := map[string]func(fx *fixture, f *Offer){
		"revoked or inactive worker": func(fx *fixture, f *Offer) { fx.f.active = false },
		"runtime not qualified":      func(fx *fixture, f *Offer) { fx.f.qualified = false },
		"facts unavailable":          func(fx *fixture, f *Offer) { fx.f.err = errors.New("db") },
		"leaf changed": func(fx *fixture, f *Offer) {
			p := fx.peer()
			p.CertificateFingerprint = fmt.Sprintf("%064x", 6)
			*f = fx.peerOffer(p, "python-v1")
		},
		"pool changed":     func(fx *fixture, f *Offer) { p := fx.peer(); p.Pool = "build"; *f = fx.peerOffer(p, "python-v1") },
		"unknown worker":   func(fx *fixture, f *Offer) { p := fx.peer(); p.ID = uuid.New(); *f = fx.peerOffer(p, "python-v1") },
		"unpinned runtime": func(fx *fixture, f *Offer) { *f = fx.peerOffer(fx.peer(), "go-v1") },
		"wrong deployment": func(fx *fixture, f *Offer) { f.Deployment = uuid.NewString() },
		"tampered binding": func(fx *fixture, f *Offer) { f.Binding = fmt.Sprintf("%064x", 9) },
		"digest-only":      func(fx *fixture, f *Offer) { f.Subject = nil },
		"non-canonical subject": func(fx *fixture, f *Offer) {
			raw := append([]byte(" "), f.Subject...)
			h := sha256.Sum256(raw)
			f.Subject, f.Binding = raw, hex.EncodeToString(h[:])
		},
		"purpose not in manifest": func(fx *fixture, f *Offer) { f.Purpose = "job" },
		"manifest expired":        func(fx *fixture, f *Offer) { fx.now = time.Unix(fx.o.Manifest.NotAfter, 0) },
		"policy role":             func(fx *fixture, f *Offer) { fx.o.Manifest.Role = "policy" },
		"no owner pinned":         func(fx *fixture, f *Offer) { fx.o.Manifest.OwnerID = uuid.Nil },
		"lifetime above 300 s":    func(fx *fixture, f *Offer) { fx.o.Lifetime = 301 * time.Second },
	}
	for name, mutate := range cases {
		fx := newFixture(t)
		f := fx.peerOffer(fx.peer(), "python-v1")
		mutate(fx, &f)
		if _, e := fx.o.Decide(context.Background(), f); e == nil {
			t.Fatal("signed despite:", name)
		}
	}
}

func TestExpiryNeverPastManifest(t *testing.T) {
	fx := newFixture(t)
	fx.o.Manifest.NotAfter = fx.now.Add(30 * time.Second).Unix()
	rec, e := fx.o.Decide(context.Background(), fx.peerOffer(fx.peer(), "python-v1"))
	if e != nil {
		t.Fatal(e)
	}
	if st := verify(t, fx.pub, rec); st.Expires != fx.o.Manifest.NotAfter || st.Expires-st.Issued > 300 {
		t.Fatal("expiry beyond manifest", st)
	}
}

func TestOwnerOnlyGate(t *testing.T) {
	fx := newFixture(t)
	listed := fx.o.Manifest.Projects[0]
	if fx.o.OwnerProject(context.Background(), listed) != nil {
		t.Fatal("owner project refused")
	}
	if fx.o.OwnerProject(context.Background(), uuid.New()) == nil {
		t.Fatal("unlisted project accepted (API role can write developer_id, the allowlist must hold)")
	}
	fx.f.owner = uuid.New()
	if fx.o.OwnerProject(context.Background(), listed) == nil {
		t.Fatal("listed project with another developer accepted")
	}
	fx.f.owner, fx.f.err = fx.o.Manifest.OwnerID, errors.New("db")
	if fx.o.OwnerProject(context.Background(), listed) == nil {
		t.Fatal("db error accepted")
	}
}

func TestOnceConsumesEveryOfferAndAudits(t *testing.T) {
	fx := newFixture(t)
	good := fx.peerOffer(fx.peer(), "python-v1")
	bad := good
	bad.Binding = fmt.Sprintf("%064x", 1)
	fx.m.offers = []Offer{good, bad}
	var audit []string
	fx.o.Audit = func(d string, o Offer, r string) { audit = append(audit, d) }
	s, r, e := fx.o.Once(context.Background())
	if e != nil || s != 1 || r != 1 || fx.m.done != 2 || len(fx.m.published) != 1 || len(audit) != 2 {
		t.Fatal("once", s, r, e, fx.m.done, len(fx.m.published), audit)
	}
	if _, ok := fx.m.published["peer-"+good.Binding+".json"]; !ok {
		t.Fatal("record name")
	}
}

func TestDirTransportAtomicPublishAndHygiene(t *testing.T) {
	base := t.TempDir()
	for _, d := range []string{"spool", "records"} {
		os.Mkdir(filepath.Join(base, d), 0o700)
	}
	spool, _ := os.OpenRoot(filepath.Join(base, "spool"))
	records, _ := os.OpenRoot(filepath.Join(base, "records"))
	defer spool.Close()
	defer records.Close()
	d := Dir{Spool: spool, Records: records}
	fx := newFixture(t)
	f := fx.peerOffer(fx.peer(), "python-v1")
	raw, _ := json.Marshal(f)
	spool.WriteFile(f.Purpose+"-"+f.Binding+".json", raw, 0o640)
	spool.WriteFile(".offer-pending", raw, 0o640)                        // in-flight temp file is ignored
	spool.WriteFile("peer-"+fmt.Sprintf("%064x", 3)+".json", raw, 0o640) // name/content mismatch is dropped
	offers, e := d.Offers(context.Background())
	if e != nil || len(offers) != 1 || offers[0].Binding != f.Binding {
		t.Fatal("offers", offers, e)
	}
	if _, e := os.Stat(filepath.Join(base, "spool", "peer-"+fmt.Sprintf("%064x", 3)+".json")); e == nil {
		t.Fatal("mismatched offer kept")
	}
	if d.Publish(context.Background(), "../escape.json", []byte("x")) == nil {
		t.Fatal("path escape published")
	}
	name := "peer-" + f.Binding + ".json"
	if d.Publish(context.Background(), name, []byte("one")) != nil || d.Publish(context.Background(), name, []byte("two")) != nil {
		t.Fatal("publish")
	}
	if b, _ := os.ReadFile(filepath.Join(base, "records", name)); string(b) != "two" {
		t.Fatal("renewal did not replace")
	}
	if st, _ := os.Stat(filepath.Join(base, "records", name)); st.Mode().Perm() != 0o640 {
		t.Fatal("record mode")
	}
}
