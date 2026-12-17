package buildplane

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"superso.io/core/internal/modules/functions/accounting"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
)

func ledgerError(e error) error {
	switch {
	case errors.Is(e, accounting.ErrQuota):
		return ErrQuota
	case errors.Is(e, accounting.ErrConflict):
		return ErrConflict
	case errors.Is(e, accounting.ErrUnknown), errors.Is(e, accounting.ErrUnavailable):
		return ErrUnavailable
	case errors.Is(e, accounting.ErrInvalid):
		return ErrIntegrity
	}
	return e
}

type buildBudget struct {
	Offline   *StoredPolicy `json:"offline_profile,omitempty"`
	Schema    string        `json:"schema"`
	Bytes     int64         `json:"artifact_storage_bytes"`
	Logs      int64         `json:"log_storage_bytes,omitempty"`
	Total     int64         `json:"storage_bytes,omitempty"`
	Slots     int           `json:"build_slots"`
	Charged   int64         `json:"charged_artifact_bytes,omitempty"`
	Admission string        `json:"admission_policy_sha256"`
	Profile   string        `json:"build_profile_sha256"`
	Image     string        `json:"runtime_image_sha256"`
	Adapter   string        `json:"adapter_sha256"`
	Source    string        `json:"source_sha256"`
	Manifest  string        `json:"source_manifest_sha256"`
}

func parseBuildBudget(raw []byte) (buildBudget, error) {
	var out buildBudget
	if fnruntime.ValidateJSON(raw, 24<<10) != nil {
		return out, ErrIntegrity
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(raw, &fields) != nil {
		return out, ErrIntegrity
	}
	var schema string
	if json.Unmarshal(fields["schema"], &schema) != nil {
		return out, ErrIntegrity
	}
	keys := []string{"schema", "artifact_storage_bytes", "build_slots", "admission_policy_sha256", "build_profile_sha256", "runtime_image_sha256", "adapter_sha256", "source_sha256", "source_manifest_sha256"}
	switch schema {
	case "superso.functions.build-reservation/1":
		keys = append(keys, "charged_artifact_bytes")
	case "superso.functions.build-reservation/3":
		keys = append(keys, "log_storage_bytes", "storage_bytes", "offline_profile")
	case "superso.functions.build-reservation/2":
		keys = append(keys, "log_storage_bytes", "storage_bytes")
	default:
		return out, ErrIntegrity
	}
	if len(fields) != len(keys) {
		return out, ErrIntegrity
	}
	for _, key := range keys {
		if fields[key] == nil || bytes.Equal(fields[key], []byte("null")) {
			return out, ErrIntegrity
		}
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if d.Decode(&out) != nil || out.Bytes != artifactReservation || out.Slots != 1 || out.Charged < 0 || out.Charged > out.Bytes {
		return out, ErrIntegrity
	}
	if out.Schema == "superso.functions.build-reservation/1" {
		if out.Logs != 0 || out.Total != 0 {
			return out, ErrIntegrity
		}
	} else if out.Logs != buildLogReservation || out.Total != buildStorageReservation || out.Charged != 0 {
		return out, ErrIntegrity
	}
	if out.Schema == "superso.functions.build-reservation/3" {
		if out.Offline == nil {
			return out, ErrIntegrity
		}
		var receiptFields map[string]json.RawMessage
		if json.Unmarshal(fields["offline_profile"], &receiptFields) != nil || len(receiptFields) != 3 {
			return out, ErrIntegrity
		}
		for _, key := range []string{"key_id", "payload", "signature"} {
			if receiptFields[key] == nil || bytes.Equal(receiptFields[key], []byte("null")) {
				return out, ErrIntegrity
			}
		}
		p, e := recordedProfile(out.Offline.signed(), nil, false)
		if e != nil || p.Policy.Runtime.ProfileSHA256 != out.Profile || p.Policy.Runtime.ImageDigest != out.Image || p.Policy.Runtime.AdapterDigest != out.Adapter || p.Policy.Runtime.AdmissionPolicySHA256 != out.Admission {
			return out, ErrIntegrity
		}
	} else if out.Offline != nil {
		return out, ErrIntegrity
	}
	for _, v := range []string{out.Admission, out.Profile, out.Image, out.Adapter, out.Source, out.Manifest} {
		if !validDigest(v) {
			return out, ErrIntegrity
		}
	}
	return out, nil
}

// BuildReservationValidator reuses the immutable admitted build/source/runtime
// contract. Settlement after cancellation/revocation needs no live host, gateway
// or current runtime qualification; exact pinned accounting must still match.
type BuildReservationValidator struct{}

func (BuildReservationValidator) Validate(ctx context.Context, tx *sql.Tx, r accounting.Reservation) (int64, error) {
	if r.Kind != "build" || !r.BuildID.Valid || r.ExecutionID.Valid {
		return 0, accounting.ErrUnknown
	}
	b, e := parseBuildBudget(r.Budget)
	if e != nil {
		return 0, e
	}
	var sourceSHA, image, adapter, language, runtimeKey string
	var rawManifest []byte
	var ancestry bool
	e = tx.QueryRowContext(ctx, `SELECT o.sha256,s.manifest,rt.image_digest,rt.adapter_digest,rt.language,rt.runtime_key,b.project_id=$2 AND b.environment=$3 AND s.project_id=b.project_id AND s.environment=b.environment AND s.function_id=b.function_id AND o.project_id=b.project_id AND o.environment=b.environment AND o.kind='source' AND rs.expires_at=b.deadline_at FROM functions_reservations rs JOIN functions_builds b ON b.id=rs.build_id JOIN functions_sources s ON s.id=b.source_id JOIN functions_objects o ON o.id=s.object_id JOIN functions_runtimes rt ON rt.id=b.runtime_id WHERE rs.id=$1 AND rs.build_id=$4 AND rs.kind='build'`, r.ID, r.Scope.ProjectID, r.Scope.Environment, r.BuildID.UUID).Scan(&sourceSHA, &rawManifest, &image, &adapter, &language, &runtimeKey, &ancestry)
	if e != nil {
		return 0, e
	}
	manifest, e := decodeManifest(rawManifest)
	if e != nil {
		return 0, e
	}
	canonical, _ := json.Marshal(manifest)
	profile := b.Profile
	if b.Schema != "superso.functions.build-reservation/3" {
		profile, e = profileForBudget(language, b.Schema)
	} else {
		p, err := recordedProfile(b.Offline.signed(), nil, false)
		if err != nil || p.Policy.Runtime.Language != language || p.Policy.Runtime.RuntimeKey != runtimeKey {
			return 0, accounting.ErrUnknown
		}
	}
	if e != nil {
		return 0, e
	}
	if !ancestry || manifest.RuntimeID != runtimeKey || b.Source != sourceSHA || b.Manifest != digest(canonical) || b.Image != image || b.Adapter != adapter || b.Profile != profile || b.Charged != 0 {
		return 0, accounting.ErrUnknown
	}
	// charged_artifact_bytes is the historical field and must remain zero once
	// generic lifetime charged_storage_bytes is authoritative. It is never added.
	if b.Schema == "superso.functions.build-reservation/1" {
		return b.Bytes, nil
	}
	return b.Total, nil
}

func knownSourceCharge(ctx context.Context, tx *sql.Tx, p Principal, env string, object ObjectSpec) error {
	c, e := (accounting.Ledger{}).Inspect(ctx, tx, accounting.Scope{ProjectID: p.ProjectID, Environment: env}, object.ID)
	if e != nil {
		return ledgerError(e)
	}
	if c.State != "charged" || !c.Bytes.Valid || c.Bytes.Int64 != object.SizeBytes || c.Object.Kind != "source" || c.Object.SHA256 != object.SHA256 {
		return ErrUnavailable
	}
	return nil
}
