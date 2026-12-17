package launch

import (
	"crypto/ed25519"
	"encoding/json"
	"github.com/google/uuid"
	"strings"
	g "superso.io/core/internal/modules/functions/guestbridge"
	fn "superso.io/core/internal/modules/functions/runtime"
	s "superso.io/core/internal/modules/functions/supervisor"
	w "superso.io/core/internal/modules/functions/workerengine"
	"testing"
	"time"
)

func TestSealCoversLaunchAndGuest(t *testing.T) {
	pub, key, _ := ed25519.GenerateKey(nil)
	keys := map[string]ed25519.PublicKey{"fixture": pub}
	issuer := Issuer{KeyID: "fixture", Key: key}
	ex, at, dep := uuid.New(), uuid.New(), uuid.New()
	b := g.Binding{JobID: uuid.New(), LeaseID: uuid.New(), ProjectID: uuid.New(), Environment: "development", FunctionID: uuid.New(), Generation: 1, SourceID: uuid.New(), BuildID: uuid.New(), ExecutionID: &ex, ExecutionAttemptID: &at, DeploymentID: &dep, Kind: "execution", RuntimeKey: "node-test", ImageSHA256: strings.Repeat("a", 64), AdapterSHA256: strings.Repeat("b", 64), ApplicationSHA256: strings.Repeat("c", 64), Deadline: time.Now().UTC().Add(30 * time.Second)}
	r := s.Request{JobID: b.JobID, LeaseID: b.LeaseID, Generation: 1, ProjectID: b.ProjectID, Environment: b.Environment, FunctionID: b.FunctionID, BuildID: b.BuildID, SourceID: b.SourceID, RuntimeKey: b.RuntimeKey, Pool: b.Kind, Application: s.Application{Digest: b.ApplicationSHA256}, Limits: s.Limits{Deadline: b.Deadline, MemoryMiB: 256}}
	a := g.AdapterRequest{Protocol: fn.Protocol, ExecutionID: ex, ExecutionAttemptID: at, LeaseID: b.LeaseID, Attempt: 1, Deadline: b.Deadline, Input: json.RawMessage(`{"text":"input"}`), Context: g.RequestContext{ProjectID: b.ProjectID, Environment: b.Environment, FunctionID: b.FunctionID, DeploymentID: dep}}
	if _, err := issuer.sign(b, r, a, nil); err == nil {
		t.Fatal("unsigned settings accepted")
	}
	b.SettingsSHA256 = strings.Repeat("f", 64)
	packet, e := issuer.sign(b, r, a, nil)
	if e != nil {
		t.Fatal(e)
	}
	raw, _ := json.Marshal(packet)
	var copy Packet
	if json.Unmarshal(raw, &copy) != nil {
		t.Fatal("wire")
	}
	signed, e := copy.Verify(keys)
	if e != nil {
		t.Fatal(e)
	}
	l := w.Lease{ResourceID: ex, ExecutionAttemptID: &at, SourceID: &b.SourceID}
	if !copy.Matches(l, signed) {
		t.Fatal("claim")
	}
	l.ResourceID = uuid.New()
	if copy.Matches(l, signed) {
		t.Fatal("wrong execution")
	}
	for _, change := range []func(*Packet){
		func(p *Packet) { p.Request.PhysicalSHA256 = strings.Repeat("a", 64) }, func(p *Packet) { p.Request.MaxDurationMS++ }, func(p *Packet) { p.Request.Limits.MemoryMiB++ }, func(p *Packet) { p.Request.PolicyEpoch++ },
		func(p *Packet) { p.Request.SourceSHA256 = "changed" }, func(p *Packet) { p.Signed.KeyID = "absent" },
		func(p *Packet) { p.Request.ProjectID = uuid.New() }, func(p *Packet) { p.Seal = nil },
	} {
		bad := copy
		change(&bad)
		if _, e = bad.Verify(keys); e == nil {
			t.Fatal("changed launch accepted")
		}
	}

	variables := map[string]string{"LABEL": "fixture"}
	settings := g.Settings{Variables: variables, Versions: map[string]uuid.UUID{}}
	b.SettingsSHA256, _ = settings.Digest()
	sealed, e := issuer.sign(b, r, a, variables)
	if e != nil || len(sealed.LogVariables) != 1 || strings.Contains(string(sealed.Signed.Payload), "fixture") {
		t.Fatal("variable witness")
	}
	wire, _ := json.Marshal(sealed)
	var received Packet
	if json.Unmarshal(wire, &received) != nil {
		t.Fatal("packet")
	}
	if _, e = received.Verify(keys); e != nil {
		t.Fatal("witness verification")
	}
	received.LogVariables = nil
	if _, e = received.Verify(keys); e == nil {
		t.Fatal("stripped witness")
	}
	settings.Versions["VERSION"] = uuid.New()
	b.SettingsSHA256, _ = settings.Digest()
	if _, e = issuer.sign(b, r, a, variables); e == nil {
		t.Fatal("secret-bearing witness")
	}
}
