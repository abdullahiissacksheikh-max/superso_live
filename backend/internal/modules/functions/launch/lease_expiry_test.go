package launch

import (
	"crypto/ed25519"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	g "superso.io/core/internal/modules/functions/guestbridge"
	fn "superso.io/core/internal/modules/functions/runtime"
	s "superso.io/core/internal/modules/functions/supervisor"
)

// N1: the lease expiry at issuance is sealed into the packet; a launcher
// refuses a packet whose sealed lease expiry has passed, and the expiry cannot
// be changed without breaking the seal.
func TestSealedLeaseExpiry(t *testing.T) {
	pub, key, _ := ed25519.GenerateKey(nil)
	keys := map[string]ed25519.PublicKey{"fixture": pub}
	issuer := Issuer{KeyID: "fixture", Key: key}
	ex, at, dep := uuid.New(), uuid.New(), uuid.New()
	b := g.Binding{JobID: uuid.New(), LeaseID: uuid.New(), ProjectID: uuid.New(), Environment: "development", FunctionID: uuid.New(), Generation: 1, SourceID: uuid.New(), BuildID: uuid.New(), ExecutionID: &ex, ExecutionAttemptID: &at, DeploymentID: &dep, Kind: "execution", RuntimeKey: "node-test", ImageSHA256: strings.Repeat("a", 64), AdapterSHA256: strings.Repeat("b", 64), ApplicationSHA256: strings.Repeat("c", 64), SettingsSHA256: strings.Repeat("f", 64), Deadline: time.Now().UTC().Add(30 * time.Second)}
	r := s.Request{JobID: b.JobID, LeaseID: b.LeaseID, Generation: 1, ProjectID: b.ProjectID, Environment: b.Environment, FunctionID: b.FunctionID, BuildID: b.BuildID, SourceID: b.SourceID, RuntimeKey: b.RuntimeKey, Pool: b.Kind, Application: s.Application{Digest: b.ApplicationSHA256}, Limits: s.Limits{Deadline: b.Deadline, MemoryMiB: 256}}
	a := g.AdapterRequest{Protocol: fn.Protocol, ExecutionID: ex, ExecutionAttemptID: at, LeaseID: b.LeaseID, Attempt: 1, Deadline: b.Deadline, Input: json.RawMessage(`{}`), Context: g.RequestContext{ProjectID: b.ProjectID, Environment: b.Environment, FunctionID: b.FunctionID, DeploymentID: dep}}

	if _, e := issuer.signEnvelope(b, r, a, nil, nil, time.Time{}); e == nil {
		t.Fatal("packet without a lease expiry issued")
	}
	leaseEnd := time.Now().Add(15 * time.Second)
	packet, e := issuer.signEnvelope(b, r, a, nil, nil, leaseEnd)
	if e != nil {
		t.Fatal(e)
	}
	raw, _ := json.Marshal(packet)
	var wire Packet
	if json.Unmarshal(raw, &wire) != nil {
		t.Fatal("wire")
	}
	if _, e := wire.Verify(keys); e != nil {
		t.Fatal(e)
	}
	if !wire.LeaseLive(time.Now()) || wire.LeaseLive(leaseEnd) || wire.LeaseLive(leaseEnd.Add(time.Second)) {
		t.Fatal("sealed lease window")
	}
	// Extending the sealed expiry breaks the seal.
	forged := wire
	forged.LeaseExpiresAt = leaseEnd.Add(time.Hour)
	if _, e := forged.Verify(keys); e == nil {
		t.Fatal("re-dated lease expiry verified")
	}
	// A legacy packet with no sealed expiry is never live.
	if (Packet{}).LeaseLive(time.Now()) {
		t.Fatal("zero expiry live")
	}
	// An expired lease at issuance yields a packet that can never launch.
	stale, e := issuer.signEnvelope(b, r, a, nil, nil, time.Now().Add(-time.Second))
	if e != nil {
		t.Fatal(e)
	}
	if _, e := stale.Verify(keys); e != nil || stale.LeaseLive(time.Now()) {
		t.Fatal("stale lease packet launchable")
	}
}
