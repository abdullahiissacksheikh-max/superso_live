package control

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
)

// RuntimeValidate is static manifest validation, never archive inspection,
// dependency resolution, runtime qualification or executable acceptance.
type RuntimeValidate struct {
	RuntimeID string          `json:"runtime_id"`
	Manifest  json.RawMessage `json:"manifest"`
}
type RuntimeDiagnostic struct {
	Code    string `json:"code"`
	Path    string `json:"path"`
	Message string `json:"message"`
}
type RuntimeValidation struct {
	Valid       bool                `json:"valid"`
	Diagnostics []RuntimeDiagnostic `json:"diagnostics"`
}
type runtimeValidationCache struct {
	Schema     string            `json:"schema"`
	Definition string            `json:"definition_sha256"`
	Validation RuntimeValidation `json:"validation"`
}

func decodeRuntimeManifest(req RuntimeValidate) (fnruntime.SourceManifest, error) {
	var out fnruntime.SourceManifest
	if !runtimePattern.MatchString(req.RuntimeID) || fnruntime.ValidateJSON(req.Manifest, 8192) != nil {
		return out, ErrInvalid
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(req.Manifest, &fields) != nil || len(fields) != 5 {
		return out, ErrInvalid
	}
	for _, key := range []string{"runtime_id", "entry_point", "dependency_manifest", "lockfile", "protocol"} {
		var value string
		if fields[key] == nil || bytes.Equal(bytes.TrimSpace(fields[key]), []byte("null")) || json.Unmarshal(fields[key], &value) != nil || !utf8.ValidString(value) || strings.ContainsRune(value, 0) || utf8.RuneCountInString(value) > 200 {
			return out, ErrInvalid
		}
	}
	decoder := json.NewDecoder(bytes.NewReader(req.Manifest))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&out) != nil || out.RuntimeID != req.RuntimeID || out.Protocol != fnruntime.Protocol {
		return out, ErrInvalid
	}
	return out, nil
}
func runtimeDefinition(r Runtime) (string, error) {
	profile, ok := fnruntime.Profiles()[r.Language]
	if !ok || !runtimePattern.MatchString(r.ID) || r.Status != "qualified" || r.Family != profile.Family || r.Protocol != fnruntime.Protocol || r.OS != "linux" || (r.Arch != "amd64" && r.Arch != "arm64") || r.ToolchainVersion == "" || !utf8.ValidString(r.ToolchainVersion) || strings.ContainsRune(r.ToolchainVersion, 0) {
		return "", ErrRuntimeUnsupported
	}
	for _, v := range []string{r.ImageDigest, r.AdapterDigest} {
		b, err := hex.DecodeString(v)
		if err != nil || len(b) != 32 || hex.EncodeToString(b) != v {
			return "", ErrRuntimeUnsupported
		}
	}
	var capabilities []string
	if fnruntime.ValidateJSON(r.Capabilities, 64<<10) != nil || json.Unmarshal(r.Capabilities, &capabilities) != nil || capabilities == nil {
		return "", ErrRuntimeUnsupported
	}
	for _, v := range capabilities {
		if !utf8.ValidString(v) || strings.ContainsRune(v, 0) {
			return "", ErrRuntimeUnsupported
		}
	}
	r.Capabilities, _ = json.Marshal(capabilities)
	encoded, _ := json.Marshal(r)
	return requestHash(encoded), nil
}

func (s *Store) ValidateRuntime(ctx context.Context, p Principal, key uuid.UUID, req RuntimeValidate) (RuntimeValidation, error) {
	if s == nil || s.DB == nil {
		return RuntimeValidation{}, ErrUnavailable
	}
	if key == uuid.Nil {
		return RuntimeValidation{}, ErrInvalid
	}
	manifest, err := decodeRuntimeManifest(req)
	if err != nil {
		return RuntimeValidation{}, err
	}
	// Canonical typed manifest removes insignificant JSON formatting from replay.
	req.Manifest, _ = json.Marshal(manifest)
	raw, _ := json.Marshal(req)
	bodyHash := requestHash(raw)
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return RuntimeValidation{}, err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, `SET LOCAL lock_timeout='3s'`); err != nil {
		return RuntimeValidation{}, err
	}
	env, err := lockedProject(ctx, tx, p, true)
	if err != nil {
		return RuntimeValidation{}, err
	}
	// Current native owner/environment/fence and registry eligibility precede ALL
	// cache access. Revoked definitions cannot replay yesterday's valid result.
	r, err := scanRuntime(tx.QueryRowContext(ctx, `SELECT `+runtimeColumns+` FROM functions_runtimes WHERE runtime_key=$1 FOR SHARE`, req.RuntimeID))
	if errors.Is(err, sql.ErrNoRows) {
		return RuntimeValidation{}, ErrRuntimeUnsupported
	}
	if err != nil {
		return RuntimeValidation{}, err
	}
	definition, err := runtimeDefinition(r)
	if err != nil {
		return RuntimeValidation{}, err
	}
	expected := RuntimeValidation{Valid: true, Diagnostics: []RuntimeDiagnostic{}}
	if _, err = fnruntime.ValidateManifest(req.Manifest, r.Language, r.ID); err != nil {
		expected = RuntimeValidation{Valid: false, Diagnostics: []RuntimeDiagnostic{{Code: "MANIFEST_PROFILE_MISMATCH", Path: "manifest", Message: "Manifest does not match the selected runtime profile."}}}
	}
	cached := runtimeValidationCache{Schema: "superso.functions.runtime-validation/1", Definition: definition, Validation: expected}
	canonical, _ := json.Marshal(cached)
	if _, err = tx.ExecContext(ctx, `DELETE FROM functions_idempotency WHERE project_id=$1 AND environment=$2 AND actor_hash=$3 AND operation='M08' AND key=$4 AND expires_at<=clock_timestamp()`, p.ProjectID, env, actorHash(p), key); err != nil {
		return RuntimeValidation{}, err
	}
	var prior string
	var response []byte
	var validCacheRow bool
	err = tx.QueryRowContext(ctx, `SELECT request_hash,response_metadata,response_status=200 AND function_id IS NULL FROM functions_idempotency WHERE project_id=$1 AND environment=$2 AND actor_hash=$3 AND operation='M08' AND key=$4`, p.ProjectID, env, actorHash(p), key).Scan(&prior, &response, &validCacheRow)
	if err == nil {
		if !validCacheRow {
			return RuntimeValidation{}, ErrUnavailable
		}
		if prior != bodyHash {
			return RuntimeValidation{}, ErrConflict
		}
		var stored runtimeValidationCache
		decoder := json.NewDecoder(bytes.NewReader(response))
		decoder.DisallowUnknownFields()
		if fnruntime.ValidateJSON(response, 8192) != nil || decoder.Decode(&stored) != nil || stored.Schema != cached.Schema || stored.Definition == "" {
			return RuntimeValidation{}, ErrUnavailable
		}
		if stored.Definition != definition {
			return RuntimeValidation{}, ErrRuntimeUnsupported
		}
		var actualShape, expectedShape any
		if json.Unmarshal(response, &actualShape) != nil || json.Unmarshal(canonical, &expectedShape) != nil {
			return RuntimeValidation{}, ErrUnavailable
		}
		// Every diagnostic/required field must agree with fresh deterministic logic;
		// empty or modified cached results never manufacture successful validation.
		if !reflect.DeepEqual(actualShape, expectedShape) {
			return RuntimeValidation{}, ErrUnavailable
		}
		return expected, tx.Commit()
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return RuntimeValidation{}, err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO functions_idempotency(project_id,environment,actor_hash,operation,key,request_hash,response_status,response_metadata,expires_at,created_at,updated_at) VALUES($1,$2,$3,'M08',$4,$5,200,$6,clock_timestamp()+interval '24 hours',clock_timestamp(),clock_timestamp())`, p.ProjectID, env, actorHash(p), key, bodyHash, canonical); err != nil {
		return RuntimeValidation{}, err
	}
	return expected, tx.Commit()
}
