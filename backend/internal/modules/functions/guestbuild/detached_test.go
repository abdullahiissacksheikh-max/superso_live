package guestbuild

import (
	"crypto/ed25519"
	"encoding/json"
	"testing"
	"time"

	"superso.io/core/internal/modules/functions/buildpolicy"
	g "superso.io/core/internal/modules/functions/guestbridge"
)

// The image is finalized before the policy signature exists. No boot private key
// reaches the issuer and no assignment private key reaches the builder.
func TestDetachedBuildPolicy(t *testing.T) {
	for _, language := range []string{"go", "dart", "javascript", "typescript", "python"} {
		t.Run(language, func(t *testing.T) {
			in := fixture(t, language)
			p, r := in.Policy, in.Request
			p.Schema, p.BudgetSchema = buildpolicy.PolicySchemaV2, buildpolicy.BudgetV3
			p.BuildRootSHA256 = digest([]byte("synthetic frozen root " + language))
			r.BudgetSchema = p.BudgetSchema
			r.BuildProfileSHA256, _ = ProfileSHA256(p)
			raw, _ := json.Marshal(r)
			now := time.Now()
			pub, policyKey, _ := ed25519.GenerateKey(nil)
			worker, assignmentKey, _ := ed25519.GenerateKey(nil)
			boot := g.BootProfile{Kind: "build", RuntimeKey: p.RuntimeID, BuilderSHA256: p.BuilderSHA256, AdapterSHA256: p.TargetAdapterSHA256, NotBefore: now.Add(-time.Minute), ExpiresAt: now.Add(2 * time.Hour), AssignmentKeys: map[string][]byte{"worker": worker}}
			b := g.Binding{JobID: r.JobID, LeaseID: r.LeaseID, SourceID: r.SourceID, BuildID: r.BuildID, Generation: 1, Nonce: digest([]byte("challenge")), Kind: "build", ProjectID: r.ProjectID, Environment: r.Environment, FunctionID: r.FunctionID, RuntimeKey: r.RuntimeID, ImageSHA256: p.BuildRootSHA256, AdapterSHA256: r.AdapterSHA256, BuilderSHA256: p.BuilderSHA256, RequestSHA256: digest(raw), Deadline: r.DeadlineAt}
			canon, _ := json.Marshal(p)
			signatures := map[string][]byte{digest(canon): ed25519.Sign(policyKey, append([]byte(p.Schema+"\x00"), canon...))}
			envelope, e := buildpolicy.Resolve(p, pub, signatures)
			if e != nil {
				t.Fatal("resolution")
			}
			signed := func(binding g.Binding, policy json.RawMessage) []byte {
				body, err := json.Marshal(g.BuilderEnvelope{Assignment: g.Assignment{Binding: binding, Request: raw}, Policy: policy})
				if err != nil {
					t.Fatal(err)
				}
				msg, err := g.AssignmentSigningMessage(body)
				if err != nil {
					t.Fatal(err)
				}
				out, err := json.Marshal(g.SignedAssignment{KeyID: "worker", Payload: body, Signature: ed25519.Sign(assignmentKey, msg)})
				if err != nil || len(out) > g.MaxBuilderAssignmentBytes {
					t.Fatal("bounds")
				}
				return out
			}
			encoded, _ := json.Marshal(envelope)
			original := signed(b, encoded)
			got, e := detachedPolicy(original, raw, r, boot, pub, now)
			if e != nil || got.BuildRootSHA256 != p.BuildRootSHA256 {
				t.Fatal("admission", e)
			}
			reject := func(name string, wire []byte, scope g.BootProfile) {
				t.Helper()
				if _, e := detachedPolicy(wire, raw, r, scope, pub, now); e == nil {
					t.Fatal(name)
				}
			}
			reject("missing", signed(b, nil), boot)
			altered := b
			altered.ImageSHA256 = p.TargetRuntimeImageSHA256
			reject("target as build root", signed(altered, encoded), boot)
			altered = b
			altered.Kind = "execution"
			reject("wrong kind", signed(altered, encoded), boot)
			envelope.Signature[0] ^= 1
			bad, _ := json.Marshal(envelope)
			reject("physical issuer cannot forge policy", signed(b, bad), boot)
			short := boot
			short.ExpiresAt = p.ExpiresAt.Add(-time.Second)
			reject("boot expires first", original, short)
			duplicate := boot
			duplicate.AssignmentKeys = map[string][]byte{"worker": worker, "alias": pub}
			reject("aliased authority", original, duplicate)
			if _, e = buildpolicy.Resolve(p, worker, signatures); e == nil {
				t.Fatal("wrong enrollment")
			}
			if _, e = buildpolicy.Resolve(p, pub, nil); e == nil {
				t.Fatal("no approval")
			}
			p.EvidenceSHA256 = digest([]byte("unapproved observation"))
			if _, e = buildpolicy.Resolve(p, pub, signatures); e == nil {
				t.Fatal("evidence drift")
			}
		})
	}
}
