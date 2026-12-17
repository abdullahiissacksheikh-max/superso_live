package workerconfig

import (
	"crypto/ed25519"
	"encoding/json"
	guuid "github.com/google/uuid"
	"strings"
	"testing"
	"time"
)

func TestPoolRequiresIndependentSignedPins(t *testing.T) {
	root, key, _ := ed25519.GenerateKey(nil)
	qual, _, _ := ed25519.GenerateKey(nil)
	launch, _, _ := ed25519.GenerateKey(nil)
	artifact, _, _ := ed25519.GenerateKey(nil)
	now := time.Now().UTC()
	pin := strings.Repeat("a", 64)
	base := PoolApproval{Stage: "staging", Pool: "execution", Runtime: "node-v1", Control: "10.0.0.1:443", AssetRoot: "/srv/assets", WorkRoot: "/run/jobs", WorkerUID: 456, LauncherSHA256: pin, UID: 123, GID: 123, IssuedAt: now, ExpiresAt: now.Add(time.Hour), WorkerSHA256: pin, CertificateSHA256: pin, CASHA256: pin, QualificationKey: qual, AssignmentKeys: map[string]ed25519.PublicKey{"a": launch}, ArtifactKeys: map[string]ed25519.PublicKey{"b": artifact}}
	encode := func(a PoolApproval) []byte {
		payload, _ := json.Marshal(a)
		raw, _ := json.Marshal(ApprovalEnvelope{payload, ed25519.Sign(key, append([]byte("superso.functions.pool-activation/1\x00"), payload...))})
		return raw
	}
	if _, e := DecodeApproval(encode(base), root, now); e != nil {
		t.Fatal(e)
	}
	observer, _, _ := ed25519.GenerateKey(nil)
	opt := base
	opt.Observation = &ObservationPin{900, guuid.New(), observer}
	if _, e := DecodeApproval(encode(opt), root, now); e != nil {
		t.Fatal(e)
	}
	for label, edit := range map[string]func(*PoolApproval){
		"observer-key-reuse": func(a *PoolApproval) { a.Observation = &ObservationPin{900, guuid.New(), launch} },
		"observer-id":        func(a *PoolApproval) { a.Observation = &ObservationPin{900, guuid.Nil, observer} },
		"uid":                func(a *PoolApproval) { a.UID = ^uint32(0) },
		"gid":                func(a *PoolApproval) { a.GID = ^uint32(0) },
		"key-length": func(a *PoolApproval) {
			a.AssignmentKeys = map[string]ed25519.PublicKey{strings.Repeat("a", 81): launch}
		},
		"worker":        func(a *PoolApproval) { a.WorkerUID = a.UID },
		"stage":         func(a *PoolApproval) { a.Stage = "production" },
		"expired":       func(a *PoolApproval) { a.ExpiresAt = now },
		"public":        func(a *PoolApproval) { a.Control = "203.0.113.1:443" },
		"binary":        func(a *PoolApproval) { a.WorkerSHA256 = "" },
		"runtime":       func(a *PoolApproval) { a.Runtime = "../other" },
		"nested":        func(a *PoolApproval) { a.WorkRoot = a.AssetRoot + "/jobs" },
		"qualification": func(a *PoolApproval) { a.QualificationKey = root },
		"cross-role":    func(a *PoolApproval) { a.ArtifactKeys = a.AssignmentKeys },
	} {
		v := base
		edit(&v)
		if _, e := DecodeApproval(encode(v), root, now); e == nil {
			t.Error("accepted", label)
		}
	}
	if _, e := DecodeApproval(encode(base), qual, now); e == nil {
		t.Fatal("foreign approval")
	}
}
