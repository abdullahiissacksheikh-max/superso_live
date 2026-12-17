package buildplane

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"database/sql"
	"encoding/json"
	"strings"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/accounting"
	"superso.io/core/internal/modules/functions/buildpolicy"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
)

const OfflinePolicySchema = "superso.functions.build-policy/2"

// OfflineRuntimePolicy binds Core registry identity and admission ceilings to
// protected offline image/cache/tool/template evidence. The attestor must verify
// actual qualified custody/image evidence; digest syntax is not qualification.
type OfflineRuntimePolicy struct {
	Schema  string             `json:"schema"`
	Runtime RuntimePolicy      `json:"runtime"`
	Offline buildpolicy.Policy `json:"offline"`
}

// RecordedBuildProfile is an original signed receipt, not a live qualification.
// Policy is derived from Receipt and never separately serialized as authority.
type StoredPolicy struct {
	KeyID     string `json:"key_id"`
	Payload   []byte `json:"payload"`
	Signature []byte `json:"signature"`
}

func (p StoredPolicy) signed() Signed {
	return Signed{KeyID: p.KeyID, Payload: p.Payload, Signature: p.Signature}
}

// Payload is base64 encoded so JSONB cannot reorder cryptographically signed bytes.
type RecordedBuildProfile struct {
	Receipt StoredPolicy         `json:"receipt"`
	Policy  OfflineRuntimePolicy `json:"-"`
}

func CloneRecordedBuildProfile(p RecordedBuildProfile) RecordedBuildProfile {
	p.Receipt.Payload = bytes.Clone(p.Receipt.Payload)
	p.Receipt.Signature = bytes.Clone(p.Receipt.Signature)
	p.Policy.Offline = buildpolicy.Clone(p.Policy.Offline)
	p.Policy.Runtime.offline = nil
	return p
}
func recordedProfile(r Signed, keys map[string]ed25519.PublicKey, verify bool) (RecordedBuildProfile, error) {
	var out RecordedBuildProfile
	var p OfflineRuntimePolicy
	if len(r.Payload) > 4096 {
		return out, ErrIntegrity
	}
	if !keyPattern.MatchString(r.KeyID) || len(r.Signature) != ed25519.SignatureSize {
		return out, ErrIntegrity
	}
	if verify {
		if signedDecode(r, keys, OfflinePolicySchema, &p) != nil {
			return out, ErrRuntimeUnsupported
		}
	} else {
		// Historical ledger validation checks exact immutable allocation/hash. It
		// does not grant any execution/claim authority or trust an expired receipt.
		if len(r.Payload) == 0 || len(r.Payload) > 16<<10 {
			return out, ErrIntegrity
		}
		d := json.NewDecoder(bytes.NewReader(r.Payload))
		d.DisallowUnknownFields()
		if d.Decode(&p) != nil {
			return out, ErrIntegrity
		}
		canonical, _ := json.Marshal(p)
		if !bytes.Equal(canonical, r.Payload) {
			return out, ErrIntegrity
		}
	}
	h, e := buildpolicy.CompositeProfileSHA256(p.Offline)
	q := p.Runtime
	definition, known := fnruntime.Profiles()[q.Language]
	if !known || definition.Family != q.Family {
		return out, ErrIntegrity
	}
	expected, e2 := AdmissionPolicySHA256(q.MaxProjectPendingBuilds, q.MaxGlobalPendingBuilds)
	if e != nil || e2 != nil || p.Schema != OfflinePolicySchema || buildpolicy.Validate(p.Offline) != nil || p.Offline.Schema != buildpolicy.PolicySchemaV2 || p.Offline.BudgetSchema != buildpolicy.BudgetV3 || !keyPattern.MatchString(q.RuntimeKey) || q.RuntimeID == uuid.Nil || q.RuntimeKey != p.Offline.RuntimeID || q.Language != p.Offline.Language || q.OS != p.Offline.OS || q.Arch != p.Offline.Arch || q.ImageDigest != p.Offline.TargetRuntimeImageSHA256 || q.AdapterDigest != p.Offline.TargetAdapterSHA256 || q.ProfileSHA256 != h || q.AdmissionPolicySHA256 != expected || !validDigest(q.EvidenceSHA256) || q.IssuedAt.IsZero() || !q.ExpiresAt.After(q.IssuedAt) || q.ExpiresAt.Sub(q.IssuedAt) > time.Hour || p.Offline.NotBefore.IsZero() || p.Offline.ExpiresAt.Sub(p.Offline.NotBefore) > 30*24*time.Hour || p.Offline.NotBefore.After(q.IssuedAt) || p.Offline.ExpiresAt.Before(q.ExpiresAt) {
		return out, ErrIntegrity
	}
	out = RecordedBuildProfile{Receipt: StoredPolicy{r.KeyID, bytes.Clone(r.Payload), bytes.Clone(r.Signature)}, Policy: p}
	return CloneRecordedBuildProfile(out), nil
}

// ParseRecordedBuildProfile requires retained trusted public keys even for
// historical worker allocation. Missing keys never make a receipt qualified.
func ParseRecordedBuildProfile(raw []byte, keys map[string]ed25519.PublicKey) (RecordedBuildProfile, error) {
	var r StoredPolicy
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if len(raw) > 24<<10 || d.Decode(&r) != nil {
		return RecordedBuildProfile{}, ErrIntegrity
	}
	canonical, _ := json.Marshal(r)
	if !bytes.Equal(canonical, raw) {
		return RecordedBuildProfile{}, ErrIntegrity
	}
	return recordedProfile(r.signed(), keys, true)
}
func (s *Store) offlinePolicy(receipt Signed, r Runtime, now time.Time) (RuntimePolicy, error) {
	recorded, e := recordedProfile(receipt, s.PolicyKeys, true)
	if e != nil {
		return RuntimePolicy{}, e
	}
	p := recorded.Policy.Runtime
	def, ok := fnruntime.Profiles()[r.Language]
	if !ok || def.Family != r.Family {
		return p, ErrRuntimeUnsupported
	}
	if !validTime(p.IssuedAt, p.ExpiresAt, now) || p.RuntimeID != r.ID || p.RuntimeKey != r.Key || p.ImageDigest != r.ImageDigest || p.AdapterDigest != r.AdapterDigest || p.Language != r.Language || p.Family != r.Family || p.OS != r.OS || p.Arch != r.Arch || p.AdmissionPolicySHA256 != s.AdmissionPolicySHA256 {
		return p, ErrRuntimeUnsupported
	}
	p.offline = &recorded
	return p, nil
}

// RecordedProfile reads the signed immutable reservation, using caller's tx so
// it cannot acquire a second connection behind project/quota authority locks.
func RecordedProfile(ctx context.Context, tx *sql.Tx, buildID uuid.UUID, keys map[string]ed25519.PublicKey) (RecordedBuildProfile, string, error) {
	var raw []byte
	if tx == nil || buildID == uuid.Nil {
		return RecordedBuildProfile{}, "", ErrUnavailable
	}
	var reservation accounting.Reservation
	reservation.Kind = "build"
	reservation.BuildID = uuid.NullUUID{UUID: buildID, Valid: true}
	if e := tx.QueryRowContext(ctx, `SELECT id,project_id,environment,budget FROM functions_reservations WHERE build_id=$1 AND kind='build'`, buildID).Scan(&reservation.ID, &reservation.Scope.ProjectID, &reservation.Scope.Environment, &raw); e != nil {
		return RecordedBuildProfile{}, "", e
	}
	reservation.Budget = raw
	if _, e := (BuildReservationValidator{}).Validate(ctx, tx, reservation); e != nil {
		return RecordedBuildProfile{}, "", e
	}
	b, e := parseBuildBudget(raw)
	if e != nil || b.Offline == nil {
		return RecordedBuildProfile{}, "", ErrUnavailable
	}
	payload, _ := json.Marshal(*b.Offline)
	p, e := ParseRecordedBuildProfile(payload, keys)
	return p, digest(payload), e
}

func boundedRuntimeCapabilities(raw []byte) bool {
	var caps []string
	if len(raw) > 2048 || json.Unmarshal(raw, &caps) != nil || caps == nil {
		return false
	}
	for _, v := range caps {
		if strings.HasPrefix(v, "superso.functions.offline-build-profile/") || strings.HasPrefix(v, "superso.functions.offline-build-receipt/") {
			return false
		}
	}
	return true
}
