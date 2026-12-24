package observer

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/google/uuid"
	g "superso.io/core/internal/modules/functions/gateway"
)

type custodyFixture struct {
	*fixture
	scope gatewayScope
}

func newCustodyFixture(t *testing.T) *custodyFixture {
	fx := newFixture(t)
	fx.o.Manifest.Role = "policy"
	fx.o.Manifest.Purposes = []string{"custody-put", "custody-capacity", "custody-stat", "custody-open"}
	fx.o.Manifest.CustodyKinds = []string{"source", "artifact"}
	pub, _, _ := ed25519.GenerateKey(nil)
	p := gatewayProfile{Host: g.Host{OS: "linux", Arch: "amd64", DataRoot: strings.Repeat("1", 64), JournalRoot: strings.Repeat("2", 64)},
		LedgerRoot: strings.Repeat("3", 64), EvidenceSHA256: strings.Repeat("4", 64), KeyID: "s9-gateway-policy", VaultID: "vault-1", ReceiptID: "receipt-1",
		Public: pub, MaxStoredBytes: 10 << 30, MinFreeBytes: 5 << 30, MaxObjects: 10000}
	fx.o.Manifest.GatewayProfile = mustJSON(p)
	root, e := os.OpenRoot(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { root.Close() })
	fx.o.Tickets = DirTickets{Root: root}
	fx.f.recorded = true
	obj := g.ObjectSpec{ProjectID: fx.o.Manifest.Projects[0], Environment: "development", Kind: "source", SHA256: strings.Repeat("a", 64), SizeBytes: 1024}
	return &custodyFixture{fx, gatewayScope{Stage: "staging", Deployment: fx.o.Manifest.Deployment, Profile: p, Object: obj}}
}

func (x *custodyFixture) offer(purpose string, s gatewayScope) Offer {
	raw, _ := json.Marshal(s)
	h := sha256.Sum256(raw)
	return Offer{Deployment: x.o.Manifest.Deployment.String(), Purpose: purpose, Binding: hex.EncodeToString(h[:]), Subject: raw}
}

func ticketOf(t *testing.T, pub ed25519.PublicKey, rec []byte) uuid.UUID {
	st := verify(t, pub, rec)
	var id uuid.UUID
	if json.Unmarshal(st.Result, &id) != nil || id == uuid.Nil {
		t.Fatal("result is not a ticket")
	}
	return id
}

func TestCustodyStableTicketAndRefusals(t *testing.T) {
	x := newCustodyFixture(t)
	ctx := context.Background()
	if _, e := x.o.Decide(ctx, x.offer("custody-stat", x.scope)); e == nil {
		t.Fatal("stat signed before any put issued a ticket")
	}
	var first uuid.UUID
	for i, p := range []string{"custody-put", "custody-capacity", "custody-put", "custody-stat", "custody-open"} {
		rec, e := x.o.Decide(ctx, x.offer(p, x.scope))
		if e != nil {
			t.Fatal(p, "refused", e)
		}
		got := ticketOf(t, x.pub, rec)
		if i == 0 {
			first = got
		} else if got != first {
			t.Fatal(p, "did not reuse the object's ticket")
		}
	}
	x.f.recorded = false
	if _, e := x.o.Decide(ctx, x.offer("custody-open", x.scope)); e == nil {
		t.Fatal("open signed for an object that is not recorded")
	}
	for name, mutate := range map[string]func(x *custodyFixture, s *gatewayScope){
		"profile ceiling changed": func(x *custodyFixture, s *gatewayScope) { s.Profile.MaxObjects = 9999 },
		"profile key changed":     func(x *custodyFixture, s *gatewayScope) { k, _, _ := ed25519.GenerateKey(nil); s.Profile.Public = k },
		"unlisted project":        func(x *custodyFixture, s *gatewayScope) { s.Object.ProjectID = uuid.New() },
		"foreign owner":           func(x *custodyFixture, s *gatewayScope) { x.f.owner = uuid.New() },
		"kind not allowed":        func(x *custodyFixture, s *gatewayScope) { s.Object.Kind = "result" },
		"object id set":           func(x *custodyFixture, s *gatewayScope) { s.Object.ID = uuid.New() },
		"storage key set":         func(x *custodyFixture, s *gatewayScope) { s.Object.StorageKey = "private/x" },
		"production env":          func(x *custodyFixture, s *gatewayScope) { s.Object.Environment = "production" },
		"bad digest":              func(x *custodyFixture, s *gatewayScope) { s.Object.SHA256 = "nothex" },
		"negative size":           func(x *custodyFixture, s *gatewayScope) { s.Object.SizeBytes = -1 },
		"physical role":           func(x *custodyFixture, s *gatewayScope) { x.o.Manifest.Role = "physical" },
		"no ticket store":         func(x *custodyFixture, s *gatewayScope) { x.o.Tickets = nil },
		"no pinned profile":       func(x *custodyFixture, s *gatewayScope) { x.o.Manifest.GatewayProfile = nil },
		"wrong deployment":        func(x *custodyFixture, s *gatewayScope) { s.Deployment = uuid.New() },
	} {
		x := newCustodyFixture(t)
		s := x.scope
		mutate(x, &s)
		if _, e := x.o.Decide(ctx, x.offer("custody-put", s)); e == nil {
			t.Fatal("custody-put signed despite:", name)
		}
	}
}

// K1: an empty leftover from an interrupted create neither blocks the object
// nor survives cleanup, and the final ticket is never partial.
func TestTicketCreateIsCrashSafe(t *testing.T) {
	dir := t.TempDir()
	root, e := os.OpenRoot(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer root.Close()
	d := DirTickets{Root: root}
	binding := strings.Repeat("c", 64)
	if e := os.WriteFile(dir+"/.ticket-0000000000000000", nil, 0o600); e != nil {
		t.Fatal(e)
	}
	first, e := d.Create(binding)
	if e != nil {
		t.Fatal("create blocked by leftover:", e)
	}
	again, e := d.Create(binding)
	if e != nil || again != first {
		t.Fatal("second create did not return the first ticket", e)
	}
	if got, ok, e := d.Get(binding); e != nil || !ok || got != first {
		t.Fatal("get", e, ok)
	}
	if e := d.Clean(); e != nil {
		t.Fatal(e)
	}
	names, _ := os.ReadDir(dir)
	for _, n := range names {
		if strings.HasPrefix(n.Name(), ".ticket-") {
			t.Fatal("leftover survived cleanup:", n.Name())
		}
	}
	if len(names) != 1 {
		t.Fatal("unexpected files", len(names))
	}
}

// artifact-review belongs to functions-artifact-review's own observer.
func TestArtifactReviewIsNeverHandled(t *testing.T) {
	x := newFixture(t)
	x.o.Manifest.Purposes = append(x.o.Manifest.Purposes, "artifact-review")
	if _, e := x.o.Decide(context.Background(), x.peerOffer(x.peer(), "python-v1")); e == nil {
		t.Fatal("a manifest listing artifact-review must be invalid as a whole")
	}
	x = newFixture(t)
	f := x.peerOffer(x.peer(), "python-v1")
	f.Purpose = "artifact-review"
	if _, e := x.o.Decide(context.Background(), f); e == nil {
		t.Fatal("artifact-review signed")
	}
}
