package buildplane

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"regexp"
	"time"

	fnruntime "superso.io/core/internal/modules/functions/runtime"
)

var keyPattern = regexp.MustCompile(`^[a-z][a-z0-9.-]{2,79}$`)

func digest(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }
func validDigest(s string) bool {
	b, e := hex.DecodeString(s)
	return e == nil && len(b) == 32 && hex.EncodeToString(b) == s
}
func signedDecode(s Signed, keys map[string]ed25519.PublicKey, purpose string, out any) error {
	if len(s.Payload) == 0 || len(s.Payload) > 16<<10 {
		return ErrUnavailable
	}
	key := keys[s.KeyID]
	if len(key) != ed25519.PublicKeySize || !ed25519.Verify(key, append([]byte(purpose+"\x00"), s.Payload...), s.Signature) {
		return ErrUnavailable
	}
	d := json.NewDecoder(bytes.NewReader(s.Payload))
	d.DisallowUnknownFields()
	if d.Decode(out) != nil {
		return ErrUnavailable
	}
	canonical, e := json.Marshal(out)
	if e != nil || !bytes.Equal(canonical, s.Payload) {
		return ErrUnavailable
	}
	return nil
}
func validTime(issued, expires, now time.Time) bool {
	return !issued.IsZero() && !issued.After(now.Add(5*time.Second)) && expires.After(now) && expires.Sub(issued) > 0 && expires.Sub(issued) <= time.Hour
}

// ProfileSHA256 binds the currently authored fixed build vectors, protocol and
// compiler environment. It is not a runtime/isolation qualification by itself.
type BuildResources struct {
	MemoryMiB, CPUMillis, PIDs, TmpMiB, ScratchMiB, DeadlineSeconds int
	ArtifactStorageBytes, LogStorageBytes, StorageBytes             int64
}

func CurrentBuildResources() BuildResources {
	return BuildResources{1024, 1000, 128, 64, 1024, 300, artifactReservation, buildLogReservation, buildStorageReservation}
}
func ProfileSHA256(language string) (string, error) {
	return profileForBudget(language, "superso.functions.build-reservation/2")
}
func profileForBudget(language, schema string) (string, error) {
	p, ok := fnruntime.Profiles()[language]
	if !ok {
		return "", ErrRuntimeUnsupported
	}
	var b []byte
	var e error
	switch schema {
	case "superso.functions.build-reservation/1":
		b, e = json.Marshal(struct {
			Protocol      string
			Profile       fnruntime.Profile
			GoEnvironment []string
		}{fnruntime.Protocol, p, []string{"CGO_ENABLED=0", "GOTOOLCHAIN=local"}})
	case "superso.functions.build-reservation/2":
		b, e = json.Marshal(struct {
			Schema, Protocol string
			Profile          fnruntime.Profile
			GoEnvironment    []string
			Resources        BuildResources
		}{schema, fnruntime.Protocol, p, []string{"CGO_ENABLED=0", "GOTOOLCHAIN=local"}, CurrentBuildResources()})
	default:
		return "", ErrIntegrity
	}
	if e != nil {
		return "", ErrRuntimeUnsupported
	}
	return digest(b), nil
}

// AdmissionPolicySHA256 gives the operator an exact public digest to pin. An
// attestor cannot reuse one policy ID while changing its signed queue ceilings.
func AdmissionPolicySHA256(projectPending, globalPending int) (string, error) {
	if projectPending < 1 || projectPending > 100 || globalPending < 1 || globalPending > 1000 {
		return "", ErrInvalid
	}
	b, e := json.Marshal(struct {
		Schema                                              string
		ProjectPending, GlobalPending                       int
		ArtifactStorageBytes, LogStorageBytes, StorageBytes int64
	}{"superso.functions.build-admission/2", projectPending, globalPending, artifactReservation, buildLogReservation, buildStorageReservation})
	if e != nil {
		return "", e
	}
	return digest(b), nil
}
func (s *Store) policy(ctx context.Context, tx *sql.Tx, r Runtime) (RuntimePolicy, error) {
	var p RuntimePolicy
	if s.Gateway == nil || len(s.GatewayKeys) == 0 || s.Policies == nil || len(s.PolicyKeys) == 0 || !validDigest(s.AdmissionPolicySHA256) {
		return p, ErrUnavailable
	}
	receipt, e := s.Policies.Attest(ctx, r)
	if e != nil {
		return p, ErrRuntimeUnsupported
	}
	now, e := dbNow(ctx, tx)
	if e != nil {
		return p, e
	}
	if candidate, err := s.offlinePolicy(receipt, r, now); err == nil {
		return candidate, nil
	}
	if e = signedDecode(receipt, s.PolicyKeys, "superso.functions.build-policy/1", &p); e != nil {
		return p, ErrRuntimeUnsupported
	}
	profile, e := ProfileSHA256(r.Language)
	if e != nil {
		return p, e
	}
	definition, ok := fnruntime.Profiles()[r.Language]
	if !ok || definition.Family != r.Family {
		return p, ErrRuntimeUnsupported
	}
	admission, e := AdmissionPolicySHA256(p.MaxProjectPendingBuilds, p.MaxGlobalPendingBuilds)
	if e != nil || admission != p.AdmissionPolicySHA256 {
		return p, ErrRuntimeUnsupported
	}
	if !validTime(p.IssuedAt, p.ExpiresAt, now) || p.RuntimeID != r.ID || p.RuntimeKey != r.Key || p.ImageDigest != r.ImageDigest || p.AdapterDigest != r.AdapterDigest || p.Language != r.Language || p.Family != r.Family || p.OS != r.OS || p.Arch != r.Arch || p.OS != "linux" || (p.Arch != "amd64" && p.Arch != "arm64") || p.ProfileSHA256 != profile || !validDigest(p.EvidenceSHA256) || p.AdmissionPolicySHA256 != s.AdmissionPolicySHA256 || p.MaxProjectPendingBuilds < 1 || p.MaxProjectPendingBuilds > 100 || p.MaxGlobalPendingBuilds < 1 || p.MaxGlobalPendingBuilds > 1000 {
		return p, ErrRuntimeUnsupported
	}
	return p, nil
}
func (s *Store) objectReceipt(receipt Signed, want ObjectSpec, now time.Time) (ObjectSpec, error) {
	var r ObjectReceipt
	if e := signedDecode(receipt, s.GatewayKeys, "superso.functions.private-object/1", &r); e != nil {
		return ObjectSpec{}, ErrUnavailable
	}
	got := r.Object
	if !validTime(r.IssuedAt, r.ExpiresAt, now) || r.EncryptionProtocol != "superso.functions.envelope-aes256gcm/1" || !validDigest(r.EvidenceSHA256) || got.ID != want.ID || got.ProjectID != want.ProjectID || got.Environment != want.Environment || got.Kind != want.Kind || got.SHA256 != want.SHA256 || got.SizeBytes != want.SizeBytes || got.StorageKey == "" || len(got.StorageKey) > 512 || (want.StorageKey != "" && got.StorageKey != want.StorageKey) {
		return ObjectSpec{}, ErrIntegrity
	}
	return got, nil
}

// IndependentVerifiers rejects a shared signing identity even when relabelled.
// IDs are local to their own ring. Never fall back to a gateway receipt key.
func IndependentVerifiers(verifiers map[string]ed25519.PublicKey, others ...map[string]ed25519.PublicKey) bool {
	if len(verifiers) == 0 || len(verifiers) > 128 {
		return false
	}
	seen := make(map[[ed25519.PublicKeySize]byte]bool, len(verifiers))
	for id, k := range verifiers {
		if id == "" || len(id) > 128 || len(k) != ed25519.PublicKeySize {
			return false
		}
		key := [ed25519.PublicKeySize]byte(k)
		if key == [ed25519.PublicKeySize]byte{} || seen[key] {
			return false
		}
		seen[key] = true
	}
	for _, ring := range others {
		for _, k := range ring {
			if len(k) != ed25519.PublicKeySize || seen[[ed25519.PublicKeySize]byte(k)] {
				return false
			}
		}
	}
	return true
}
