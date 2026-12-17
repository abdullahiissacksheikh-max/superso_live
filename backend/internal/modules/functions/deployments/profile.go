package deployments

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"reflect"
	"strings"
	"time"

	fnruntime "superso.io/core/internal/modules/functions/runtime"
)

func digest(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }
func validDigest(s string) bool {
	b, e := hex.DecodeString(s)
	return e == nil && len(b) == 32 && hex.EncodeToString(b) == s
}
func exactShape(b []byte, t reflect.Type) bool {
	if bytes.Equal(bytes.TrimSpace(b), []byte("null")) {
		return false
	}
	if t == reflect.TypeOf(time.Time{}) || t == reflect.TypeOf(json.RawMessage{}) {
		return true
	}
	if t.Kind() == reflect.Struct {
		var m map[string]json.RawMessage
		if json.Unmarshal(b, &m) != nil || m == nil || len(m) != t.NumField() {
			return false
		}
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			name := strings.Split(f.Tag.Get("json"), ",")[0]
			v, ok := m[name]
			if !ok || !exactShape(v, f.Type) {
				return false
			}
		}
	}
	if t.Kind() == reflect.Slice && t.Elem().Kind() != reflect.Uint8 {
		var a []json.RawMessage
		if json.Unmarshal(b, &a) != nil || a == nil {
			return false
		}
		for _, v := range a {
			if !exactShape(v, t.Elem()) {
				return false
			}
		}
	}
	return true
}
func strict(b []byte, out any) error {
	if fnruntime.ValidateJSON(b, 32<<10) != nil || !exactShape(b, reflect.TypeOf(out).Elem()) {
		return ErrInvalid
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if d.Decode(out) != nil {
		return ErrInvalid
	}
	return nil
}
func DecodeCreate(b []byte) (Create, error) {
	var v Create
	e := strict(b, &v)
	if v.VersionID == [16]byte{} || v.ConfigurationID == [16]byte{} {
		e = ErrInvalid
	}
	return v, e
}
func DecodeRollback(b []byte) (Rollback, error) {
	var v Rollback
	e := strict(b, &v)
	if v.TargetDeploymentID == [16]byte{} || v.ExpectedGeneration < 0 {
		e = ErrInvalid
	}
	return v, e
}
func DecodeCancel(b []byte) (Cancel, error) {
	var v Cancel
	e := strict(b, &v)
	if !validReason(v.Reason) {
		e = ErrInvalid
	}
	return v, e
}
func validReason(s string) bool { return len([]rune(s)) <= 200 && !strings.ContainsRune(s, 0) }
func AdmissionPolicySHA256(project, global int) (string, error) {
	if project < 1 || project > 100 || global < 1 || global > 1000 {
		return "", ErrInvalid
	}
	b, _ := json.Marshal(struct {
		Schema          string
		Project, Global int
	}{"superso.functions.readiness-admission/1", project, global})
	return digest(b), nil
}
func canonicalSigned(s Signed) ([]byte, error) {
	var p Profile
	if strict(s.Payload, &p) != nil {
		return nil, ErrUnavailable
	}
	s.Payload, _ = json.Marshal(p)
	return json.Marshal(s)
}
func verifySigned(s Signed, keys map[string]ed25519.PublicKey, purpose string, out any) error {
	if strict(s.Payload, out) != nil {
		return ErrUnavailable
	}
	b, e := json.Marshal(out)
	if e != nil {
		return ErrUnavailable
	}
	k := keys[s.KeyID]
	if len(k) != ed25519.PublicKeySize || !ed25519.Verify(k, append([]byte(purpose+"\x00"), b...), s.Signature) {
		return ErrUnavailable
	}
	return nil
}
func validTimes(issued, expires, now time.Time) bool {
	return !issued.IsZero() && !issued.After(now.Add(5*time.Second)) && expires.After(now) && expires.Sub(issued) > 0 && expires.Sub(issued) <= 5*time.Minute
}
func validateProfile(s Signed, keys map[string]ed25519.PublicKey, want Candidate, policy string, now time.Time) (Profile, error) {
	var p Profile
	if verifySigned(s, keys, ProfilePurpose, &p) != nil {
		return p, ErrUnavailable
	}
	return p, CheckProfileFields(p, want, policy, now)
}

// CheckProfileFields is shared by the independent issuer and native validator.
// It checks constraints only. Consumers must always verify the signed profile.
func CheckProfileFields(p Profile, want Candidate, policy string, now time.Time) error {
	got, _ := json.Marshal(p.Candidate)
	expected, _ := json.Marshal(want)
	admission, e := AdmissionPolicySHA256(p.MaxProjectPending, p.MaxGlobalPending)
	if e != nil || admission != p.AdmissionPolicySHA256 || admission != policy || !validDigest(policy) || !bytes.Equal(got, expected) || p.Schema != ProfilePurpose || p.Protocol != fnruntime.Protocol || !p.SyntheticOnly || p.Network != "none" || p.SecretsAllowed || p.GrantsAllowed || !validDigest(p.EvidenceSHA256) || !validTimes(p.IssuedAt, p.ExpiresAt, now) {
		return ErrUnavailable
	}
	c := p.Candidate
	for _, id := range [][16]byte{c.ProjectID, c.FunctionID, c.DeploymentID, c.JobID, c.VersionID, c.ConfigurationID, c.ArtifactID, c.RuntimeID} {
		if id == [16]byte{} {
			return ErrUnavailable
		}
	}
	for _, sha := range []string{c.ConfigurationHash, c.ConfigurationSnapshotSHA256, c.ArtifactSHA256, c.ManifestSHA256, c.RuntimeImageSHA256, c.AdapterSHA256} {
		if !validDigest(sha) {
			return ErrUnavailable
		}
	}
	definition, ok := fnruntime.Profiles()[c.Language]
	if !ok || definition.Family != c.Family || c.OS != "linux" || (c.Arch != "amd64" && c.Arch != "arm64") || (c.Environment != "development" && c.Environment != "production") || c.Generation < 0 || c.PolicyEpoch < 0 || c.RuntimeKey == "" || len(c.RuntimeKey) > 120 || !c.DeadlineAt.After(now) || c.DeadlineAt.After(now.Add(60*time.Second)) || p.ExpiresAt.Before(c.DeadlineAt) {
		return ErrUnavailable
	}
	r := p.Candidate.Resources
	if r.MemoryMiB < 128 || r.MemoryMiB > 512 || r.CPUMillis < 100 || r.CPUMillis > 1000 || r.PIDs != 64 || r.TmpMiB < 1 || r.TmpMiB > 64 || r.DeadlineSeconds < 1 || r.DeadlineSeconds > 60 || r.LogBytes != 1<<20 {
		return ErrUnavailable
	}
	return nil
}

// ParseRecordedProfile verifies immutable stored receipt and digest. JSONB key
// order is irrelevant: the signature binds the exact typed canonical payload.
// Expired admission receipts remain historical evidence, not fresh authority.
func ParseRecordedProfile(raw []byte, sha string, keys map[string]ed25519.PublicKey) (Profile, error) {
	var s Signed
	var p Profile
	if strict(raw, &s) != nil || verifySigned(s, keys, ProfilePurpose, &p) != nil {
		return p, ErrUnavailable
	}
	canonical, e := canonicalSigned(s)
	if e != nil || digest(canonical) != sha {
		return p, ErrUnavailable
	}
	policy, e := AdmissionPolicySHA256(p.MaxProjectPending, p.MaxGlobalPending)
	if e != nil {
		return p, ErrUnavailable
	}
	return validateProfile(s, keys, p.Candidate, policy, p.IssuedAt)
}
