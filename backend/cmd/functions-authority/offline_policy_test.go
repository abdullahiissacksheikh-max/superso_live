package main

import (
	"bytes"
	"crypto/ed25519"
	"encoding/json"
	"strings"
	bp "superso.io/core/internal/modules/functions/buildpolicy"
	"testing"
	"time"
)

func TestOfflinePolicyCeremony(t *testing.T) {
	now := time.Now().UTC()
	h := strings.Repeat("a", 64)
	p := bp.Policy{BuildRootSHA256: h, Schema: bp.PolicySchemaV2, RuntimeID: "nodejs", Language: "javascript", OS: "linux", Arch: "amd64", BudgetSchema: bp.BudgetV3, TargetRuntimeImageSHA256: strings.Repeat("b", 64), TargetAdapterSHA256: h, BuilderSHA256: h, Tools: map[string]string{}, Templates: map[string]string{}, CacheInventorySHA256: h, EvidenceSHA256: h, NotBefore: now.Add(-time.Minute), ExpiresAt: now.Add(time.Hour)}
	p.EnginePolicySHA256, _ = bp.PolicySHA256(p.Language, p.Arch)
	steps, _ := bp.Steps(p.Language)
	for _, s := range steps {
		p.Tools[s.Argv[0]] = h
	}
	raw, _ := json.Marshal(p)
	pub, priv, e := ed25519.GenerateKey(nil)
	if e != nil {
		t.Fatal(e)
	}
	msg, e := prepare(bytes.NewReader(raw), "build-policy")
	if e != nil || !bytes.Equal(msg, append([]byte(bp.PolicySchemaV2+"\x00"), raw...)) {
		t.Fatal("message")
	}
	a := policyResponse{raw, pub, ed25519.Sign(priv, msg)}
	pin := publicDigest(pub)
	check := func(pin string, at time.Time, ok bool) {
		t.Helper()
		in, _ := json.Marshal(a)
		out, e := assemblePolicy(bytes.NewReader(in), pin, at)
		if (e == nil) != ok {
			t.Fatal("decision")
		}
		if ok {
			var pins policyPins
			if !exact(out, &pins) || !bytes.Equal(pub, pins.BuildBootAuthority) || len(pins.BuildPolicyApprovals) != 1 || !bytes.Equal(pins.BuildPolicyApprovals[0].Payload, raw) || !bytes.Equal(pins.BuildPolicyApprovals[0].Signature, a.Signature) {
				t.Fatal("pins")
			}
			index, err := bp.Approvals(pins.BuildBootAuthority, pins.BuildPolicyApprovals, at)
			if err != nil {
				t.Fatal("profile rejected")
			}
			signed, err := bp.Resolve(p, pins.BuildBootAuthority, index)
			if err != nil || !bytes.Equal(signed.Payload, raw) || !bytes.Equal(signed.Signature, a.Signature) {
				t.Fatal("issuer rejected")
			}
		}
	}
	check(pin, now, true)
	check(h, now, false)
	check(pin, p.ExpiresAt, false)
	if _, e = prepare(bytes.NewReader(append(raw, '\n')), "build-policy"); e == nil {
		t.Fatal("noncanonical")
	}
	p.BuildRootSHA256 = strings.Repeat("f", 64)
	a.Policy, _ = json.Marshal(p)
	check(pin, now, false)
}
