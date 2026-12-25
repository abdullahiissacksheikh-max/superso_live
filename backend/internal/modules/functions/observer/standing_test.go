package observer

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"
	bp "superso.io/core/internal/modules/functions/buildplane"
	"superso.io/core/internal/modules/functions/execution"
	sp "superso.io/core/internal/modules/functions/supervisorproof"
)

func standingOffer(x *fixture, purpose string, subject any) Offer {
	raw, _ := json.Marshal(subject)
	h := sha256.Sum256(raw)
	return Offer{Deployment: x.o.Manifest.Deployment.String(), Purpose: purpose, Binding: hex.EncodeToString(h[:]), Subject: raw}
}

func standingFixture(t *testing.T) *fixture {
	x := newFixture(t)
	x.o.Manifest.Role = "policy"
	x.o.Manifest.Purposes = []string{"control", "wrapping", "capability-key", "input-mac", "build"}
	x.o.Manifest.Control = &sp.ControlScope{Stage: "staging", ConfigSHA256: strings.Repeat("9", 64), Database: "superso_staging", Role: "superso_stage_local", Server: "127.0.0.1", Port: 5432}
	x.o.Manifest.WrappingKeyIDs = []string{"stg-6ff3be4c-v1"}
	x.o.Manifest.CapabilityKeys = map[string][]string{"stg-6ff3be4c-v1": {"broker"}}
	x.o.Manifest.InputKeyIDs = []string{"stg-6ff3be4c-v1"}
	x.f.live = true
	return x
}

func TestStandingRecordsOnlyFromPinnedValues(t *testing.T) {
	ctx := context.Background()
	x := standingFixture(t)
	ctrl := *x.o.Manifest.Control
	in := execution.InputScope{Principal: execution.Principal{ProjectID: x.o.Manifest.Projects[0], OwnerID: x.o.Manifest.OwnerID, Environment: "development"}, FunctionID: uuid.New()}
	good := map[string]any{
		"control":        ctrl,
		"wrapping":       "stg-6ff3be4c-v1",
		"capability-key": []string{"stg-6ff3be4c-v1", "broker"},
		"input-mac":      []any{in, "stg-6ff3be4c-v1"},
	}
	for p, subj := range good {
		if _, e := x.o.Decide(ctx, standingOffer(x, p, subj)); e != nil {
			t.Fatal("pinned", p, "refused", e)
		}
	}
	otherCtrl := ctrl
	otherCtrl.Port = 6432
	otherIn := in
	otherIn.Principal.ProjectID = uuid.New()
	for name, c := range map[string]struct {
		purpose string
		subject any
		mutate  func(*fixture)
	}{
		"control port drift":     {"control", otherCtrl, nil},
		"control not pinned":     {"control", ctrl, func(x *fixture) { x.o.Manifest.Control = nil }},
		"unpinned wrapping key":  {"wrapping", "other", nil},
		"capability purpose":     {"capability-key", []string{"stg-6ff3be4c-v1", "secrets"}, nil},
		"capability key":         {"capability-key", []string{"other", "broker"}, nil},
		"input key":              {"input-mac", []any{in, "other"}, nil},
		"input unlisted project": {"input-mac", []any{otherIn, "stg-6ff3be4c-v1"}, nil},
		"input dead function":    {"input-mac", []any{in, "stg-6ff3be4c-v1"}, func(x *fixture) { x.f.live = false }},
		"physical role":          {"wrapping", "stg-6ff3be4c-v1", func(x *fixture) { x.o.Manifest.Role = "physical" }},
	} {
		x := standingFixture(t)
		if c.mutate != nil {
			c.mutate(x)
		}
		if _, e := x.o.Decide(ctx, standingOffer(x, c.purpose, c.subject)); e == nil {
			t.Fatal("standing record signed despite:", name)
		}
	}
}

func TestBuildAttestRelaysOnlyThePinnedVerifiedReceipt(t *testing.T) {
	ctx := context.Background()
	b := newBuildFixture(t)
	b.o.Manifest.Role = "policy"
	b.o.Manifest.Purposes = []string{"build"}
	rec := b.job.BuildProfile.Receipt
	signed := bp.Signed{KeyID: rec.KeyID, Payload: json.RawMessage(rec.Payload), Signature: rec.Signature}
	b.o.Manifest.BuildReceipt = mustJSON(signed)
	b.f.qualified = true
	q := b.job.BuildProfile.Policy.Runtime
	r := bp.Runtime{ID: q.RuntimeID, Key: q.RuntimeKey, Language: q.Language, Family: q.Family, ImageDigest: q.ImageDigest, AdapterDigest: q.AdapterDigest, OS: q.OS, Arch: q.Arch}
	out, e := b.o.Decide(ctx, standingOffer(b.fixture, "build", r))
	if e != nil {
		t.Fatal("pinned build receipt refused", e)
	}
	st := verify(t, b.pub, out)
	var got bp.Signed
	if json.Unmarshal(st.Result, &got) != nil || got.KeyID != signed.KeyID || string(got.Signature) != string(signed.Signature) {
		t.Fatal("result is not the pinned receipt")
	}
	for name, mutate := range map[string]func(r *bp.Runtime){
		"image drift": func(r *bp.Runtime) { r.ImageDigest = strings.Repeat("e", 64) },
		"runtime id":  func(r *bp.Runtime) { r.ID = uuid.New() },
		"other key":   func(r *bp.Runtime) { r.Key = "go-v1" },
	} {
		rr := r
		mutate(&rr)
		if _, e := b.o.Decide(ctx, standingOffer(b.fixture, "build", rr)); e == nil {
			t.Fatal("build signed despite:", name)
		}
	}
	for name, mutate := range map[string]func(){
		"profile unpinned": func() { b.o.Manifest.BuildProfiles = []string{strings.Repeat("0", 64)} },
		"no receipt":       func() { b.o.Manifest.BuildReceipt = nil },
		"unqualified":      func() { b.f.qualified = false },
	} {
		saved := b.o.Manifest
		savedQ := b.f.qualified
		mutate()
		if _, e := b.o.Decide(ctx, standingOffer(b.fixture, "build", r)); e == nil {
			t.Fatal("build signed despite:", name)
		}
		b.o.Manifest, b.f.qualified = saved, savedQ
	}
}

// U4: the input-mac actor rule, case by case.
func TestInputMACActorRule(t *testing.T) {
	ctx := context.Background()
	key := uuid.New()
	base := func() (*fixture, execution.InputScope) {
		x := standingFixture(t)
		x.o.Manifest.ApplicationKeys = map[uuid.UUID]uuid.UUID{key: x.o.Manifest.Projects[0]}
		x.f.keyActive = true
		return x, execution.InputScope{Principal: execution.Principal{ProjectID: x.o.Manifest.Projects[0], Environment: "development"}, FunctionID: uuid.New()}
	}
	type c struct {
		name string
		ok   bool
		set  func(x *fixture, p *execution.Principal)
	}
	for _, tc := range []c{
		{"owner", true, func(x *fixture, p *execution.Principal) { p.OwnerID = x.o.Manifest.OwnerID }},
		{"pinned active app key", true, func(x *fixture, p *execution.Principal) { p.KeyID = key; p.SubjectID = "end-user-1" }},
		{"foreign owner", false, func(x *fixture, p *execution.Principal) { p.OwnerID = uuid.New() }},
		{"owner with key", false, func(x *fixture, p *execution.Principal) { p.OwnerID = x.o.Manifest.OwnerID; p.KeyID = key }},
		{"owner with subject", false, func(x *fixture, p *execution.Principal) { p.OwnerID = x.o.Manifest.OwnerID; p.SubjectID = "s" }},
		{"unpinned app key", false, func(x *fixture, p *execution.Principal) { p.KeyID = uuid.New() }},
		{"key pinned to other project", false, func(x *fixture, p *execution.Principal) {
			p.KeyID = key
			x.o.Manifest.ApplicationKeys[key] = uuid.New()
		}},
		{"inactive key", false, func(x *fixture, p *execution.Principal) { p.KeyID = key; x.f.keyActive = false }},
		{"no pinned keys", false, func(x *fixture, p *execution.Principal) { p.KeyID = key; x.o.Manifest.ApplicationKeys = nil }},
		{"anonymous", false, func(x *fixture, p *execution.Principal) {}},
	} {
		x, in := base()
		tc.set(x, &in.Principal)
		_, e := x.o.Decide(ctx, standingOffer(x, "input-mac", []any{in, "stg-6ff3be4c-v1"}))
		if (e == nil) != tc.ok {
			t.Fatalf("%s: signed=%v want %v", tc.name, e == nil, tc.ok)
		}
	}
}
