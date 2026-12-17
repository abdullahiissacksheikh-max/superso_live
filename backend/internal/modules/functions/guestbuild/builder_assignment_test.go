package guestbuild

import (
	"bytes"
	"crypto/ed25519"
	"encoding/binary"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"superso.io/core/internal/modules/functions/buildpolicy"
	"superso.io/core/internal/modules/functions/guestbridge"
)

// These fixtures sign trusted static bytes only. No guest, adapter, compiler or
// dependency process is launched, and these keys never configure a real worker.
func TestBuilderOriginalAssignmentBindsPhysicalAndTargetDomains(t *testing.T) {
	in := fixture(t, "go")
	p := in.Policy
	p.Schema, p.BudgetSchema = buildpolicy.PolicySchemaV2, buildpolicy.BudgetV3
	p.BuildRootSHA256 = strings.Repeat("e", 64)
	r := in.Request
	r.BudgetSchema = p.BudgetSchema
	r.BuildProfileSHA256, _ = ProfileSHA256(p)
	raw, _ := json.Marshal(r)
	now := time.Now()
	key := ed25519.NewKeyFromSeed(bytes.Repeat([]byte{7}, ed25519.SeedSize))
	boot := guestbridge.BootProfile{Kind: "build", RuntimeKey: p.RuntimeID, BuilderSHA256: p.BuilderSHA256, AdapterSHA256: p.TargetAdapterSHA256, NotBefore: now.Add(-time.Minute), ExpiresAt: now.Add(time.Hour), AssignmentKeys: map[string][]byte{"fixture": key.Public().(ed25519.PublicKey)}}
	b := guestbridge.Binding{JobID: r.JobID, LeaseID: r.LeaseID, SourceID: r.SourceID, BuildID: r.BuildID, Generation: 1, Nonce: strings.Repeat("f", 64), Kind: "build", ProjectID: r.ProjectID, Environment: r.Environment, FunctionID: r.FunctionID, RuntimeKey: r.RuntimeID, ImageSHA256: p.BuildRootSHA256, AdapterSHA256: r.AdapterSHA256, BuilderSHA256: p.BuilderSHA256, RequestSHA256: digest(raw), Deadline: r.DeadlineAt}
	sign := func(b guestbridge.Binding, request []byte) []byte {
		payload, _ := json.Marshal(guestbridge.Assignment{Binding: b, Request: request})
		signed, _ := json.Marshal(guestbridge.SignedAssignment{KeyID: "fixture", Payload: payload, Signature: ed25519.Sign(key, append([]byte("superso.functions.guest-assignment/1\x00"), payload...))})
		return signed
	}
	signed := sign(b, raw)
	if e := verifyBuilderAssignment(signed, raw, r, p, boot, now); e != nil {
		t.Fatal("valid signed software binding", e)
	}
	for _, name := range []string{"target-as-build", "builder", "nonce", "lease", "expired", "unknown-key", "boot-builder", "boot-expired", "target", "profile", "resource", "request-whitespace", "signature"} {
		t.Run(name, func(t *testing.T) {
			pb, bb, rb, bootb := buildpolicy.Clone(p), b, r, boot
			request, evidence := append([]byte(nil), raw...), append([]byte(nil), signed...)
			switch name {
			case "target-as-build":
				bb.ImageSHA256 = p.TargetRuntimeImageSHA256
			case "builder":
				bb.BuilderSHA256 = strings.Repeat("0", 64)
			case "nonce":
				bb.Nonce = ""
			case "lease":
				bb.LeaseID = b.BuildID
			case "expired":
				bb.Deadline = now.Add(-time.Second)
			case "unknown-key":
				bootb.AssignmentKeys = nil
			case "boot-builder":
				bootb.BuilderSHA256 = strings.Repeat("0", 64)
			case "boot-expired":
				bootb.ExpiresAt = now.Add(-time.Second)
			case "target":
				pb.TargetRuntimeImageSHA256 = strings.Repeat("0", 64)
			case "profile":
				rb.BuildProfileSHA256 = strings.Repeat("0", 64)
				request, _ = json.Marshal(rb)
				bb.RequestSHA256 = digest(request)
			case "resource":
				rb.Resources.StorageBytes = 100 << 20
				request, _ = json.Marshal(rb)
				bb.RequestSHA256 = digest(request)
			case "request-whitespace":
				request = append(request, ' ')
			case "signature":
				evidence[len(evidence)-5] ^= 1
			}
			if name != "signature" && name != "request-whitespace" {
				evidence = sign(bb, request)
			}
			if e := verifyBuilderAssignment(evidence, request, rb, pb, bootb, now); e == nil {
				t.Fatal("mismatched physical or target authority accepted")
			}
		})
	}
}

func TestBuilderAssignmentFrameBoundsBeforeAllocationAndRequiresEOF(t *testing.T) {
	frame := func(n uint32, body []byte) []byte {
		var h [4]byte
		binary.BigEndian.PutUint32(h[:], n)
		return append(h[:], body...)
	}
	valid := frame(2, []byte("{}"))
	if raw, e := readBuilderAssignment(bytes.NewReader(valid)); e != nil || string(raw) != "{}" {
		t.Fatal(e)
	}
	for _, raw := range [][]byte{nil, frame(0, nil), frame(guestbridge.MaxBuilderAssignmentBytes+1, nil), frame(4, []byte("{}")), append(append([]byte(nil), valid...), 'x'), append(append([]byte(nil), valid...), valid...)} {
		if _, e := readBuilderAssignment(bytes.NewReader(raw)); e == nil {
			t.Fatal("invalid or trailing frame accepted")
		}
	}
}
