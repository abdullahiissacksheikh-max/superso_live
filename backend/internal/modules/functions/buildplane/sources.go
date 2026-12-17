package buildplane

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"sync"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/accounting"
	"superso.io/core/internal/modules/functions/artifact"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
)

const sourceColumns = `s.id,s.project_id,s.environment,s.created_at,s.function_id,o.sha256,s.manifest,o.size_bytes,s.state`

type scanner interface{ Scan(...any) error }

// At most one expanded source archive is resident in this API process through
// this service. Owner/project admission precedes decompression; saturation
// returns explicit backpressure rather than allocating unbounded 50MiB maps.
var archiveSlots = make(chan struct{}, 1)

func boundedArchive(b []byte) (map[string][]byte, func(), error) {
	select {
	case archiveSlots <- struct{}{}:
	default:
		return nil, nil, ErrQuota
	}
	files, err := artifact.ValidateZIP(b)
	if err != nil {
		<-archiveSlots
		return nil, nil, ErrInvalid
	}
	var once sync.Once
	release := func() { once.Do(func() { clear(files); <-archiveSlots }) }
	return files, release, nil
}

func scanSource(row scanner) (Source, error) {
	var s Source
	var manifest []byte
	e := row.Scan(&s.ID, &s.ProjectID, &s.Environment, &s.CreatedAt, &s.FunctionID, &s.SHA256, &manifest, &s.SizeBytes, &s.State)
	if errors.Is(e, sql.ErrNoRows) {
		return s, ErrNotFound
	}
	if e != nil {
		return s, e
	}
	if json.Unmarshal(manifest, &s.Manifest) != nil {
		return s, ErrIntegrity
	}
	return s, nil
}
func decodeManifest(b []byte) (fnruntime.SourceManifest, error) {
	var m fnruntime.SourceManifest
	if fnruntime.ValidateJSON(b, 64<<10) != nil {
		return m, ErrInvalid
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(b, &fields) != nil || len(fields) != 5 {
		return m, ErrInvalid
	}
	for _, name := range []string{"protocol", "runtime_id", "entry_point", "dependency_manifest", "lockfile"} {
		value, ok := fields[name]
		var text string
		if !ok || bytes.Equal(value, []byte("null")) || json.Unmarshal(value, &text) != nil || text == "" {
			return m, ErrInvalid
		}
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if d.Decode(&m) != nil || m.Protocol != fnruntime.Protocol || !keyPattern.MatchString(m.RuntimeID) || !artifact.SafePath(m.EntryPoint) || !artifact.SafePath(m.DependencyManifest) || !artifact.SafePath(m.Lockfile) {
		return m, ErrInvalid
	}
	return m, nil
}
func sourceObject(ctx context.Context, tx *sql.Tx, p Principal, env string, functionID, id uuid.UUID) (Source, ObjectSpec, error) {
	s, e := scanSource(tx.QueryRowContext(ctx, `SELECT `+sourceColumns+` FROM functions_sources s JOIN functions_objects o ON o.id=s.object_id WHERE s.id=$1 AND s.project_id=$2 AND s.environment=$3 AND s.function_id=$4 AND o.state IN ('quarantined','verified')`, id, p.ProjectID, env, functionID))
	if e != nil {
		return s, ObjectSpec{}, e
	}
	var o ObjectSpec
	e = tx.QueryRowContext(ctx, `SELECT o.id,o.project_id,o.environment,o.kind,o.sha256,o.size_bytes,o.storage_key FROM functions_objects o JOIN functions_sources s ON s.object_id=o.id WHERE s.id=$1 AND s.project_id=$2 AND s.environment=$3 AND s.function_id=$4`, id, p.ProjectID, env, functionID).Scan(&o.ID, &o.ProjectID, &o.Environment, &o.Kind, &o.SHA256, &o.SizeBytes, &o.StorageKey)
	if e != nil {
		return s, o, e
	}
	if o.Kind != "source" || o.SizeBytes < 1 || o.SizeBytes > artifact.MaxSourceBytes {
		return s, o, ErrIntegrity
	}
	return s, o, nil
}
func (s *Store) readSource(ctx context.Context, tx *sql.Tx, o ObjectSpec) ([]byte, error) {
	if s.Gateway == nil || len(s.GatewayKeys) == 0 {
		return nil, ErrUnavailable
	}
	reader, receipt, e := s.Gateway.Open(forSource(ctx, tx, "open", o), o)
	if e != nil {
		return nil, ErrUnavailable
	}
	if reader == nil {
		return nil, ErrUnavailable
	}
	defer reader.Close()
	now, e := dbNow(ctx, tx)
	if e != nil {
		return nil, e
	}
	if _, e = s.objectReceipt(receipt, o, now); e != nil {
		return nil, e
	}
	b, e := io.ReadAll(io.LimitReader(reader, artifact.MaxSourceBytes+1))
	if e != nil || int64(len(b)) != o.SizeBytes || digest(b) != o.SHA256 {
		return nil, ErrIntegrity
	}
	now, e = dbNow(ctx, tx)
	if e != nil {
		return nil, e
	}
	if _, e = s.objectReceipt(receipt, o, now); e != nil {
		return nil, e
	}
	return b, nil
}

// UploadSource implements M09 quarantine admission. ZIP parsing is bounded and
// nonexecuting; no archive is extracted into the API or workstation filesystem.
func (s *Store) UploadSource(ctx context.Context, p Principal, functionID, key uuid.UUID, manifest fnruntime.SourceManifest, archive []byte, sha256 string) (Source, error) {
	var out Source
	if len(archive) == 0 || len(archive) > artifact.MaxSourceBytes || !validDigest(sha256) || digest(archive) != sha256 {
		return out, ErrInvalid
	}
	raw, e := json.Marshal(manifest)
	if e != nil {
		return out, ErrInvalid
	}
	if _, e = decodeManifest(raw); e != nil {
		return out, e
	}
	reply, e := s.mutate(ctx, p, functionID, key, "M09", functionID, struct {
		Digest   string
		Manifest fnruntime.SourceManifest
	}{sha256, manifest}, 201, func(ctx context.Context, tx *sql.Tx, sc scope) (any, uuid.UUID, error) {
		r, e := runtimeRow(ctx, tx, manifest.RuntimeID)
		if e != nil {
			return nil, uuid.Nil, e
		}
		if r.Family != sc.family {
			return nil, uuid.Nil, ErrRuntimeUnsupported
		}
		policy, e := s.policy(ctx, tx, r)
		if e != nil {
			return nil, uuid.Nil, e
		}
		files, release, e := boundedArchive(archive)
		if e != nil {
			return nil, uuid.Nil, e
		}
		defer release()
		inner, e := decodeManifest(files["manifest.json"])
		release()
		if e != nil || inner != manifest {
			return nil, uuid.Nil, ErrInvalid
		}
		if e = quota(ctx, tx, p, sc.environment); e != nil {
			return nil, uuid.Nil, e
		}
		ledger := accounting.Ledger{}
		scope := accounting.Scope{ProjectID: p.ProjectID, Environment: sc.environment}
		object := ObjectSpec{ID: uuid.New(), ProjectID: p.ProjectID, Environment: sc.environment, Kind: "source", SHA256: sha256, SizeBytes: int64(len(archive))}
		var state string
		var storedSize int64
		e = tx.QueryRowContext(ctx, `SELECT id,storage_key,state,size_bytes FROM functions_objects WHERE project_id=$1 AND environment=$2 AND kind='source' AND sha256=$3 FOR UPDATE`, p.ProjectID, sc.environment, sha256).Scan(&object.ID, &object.StorageKey, &state, &storedSize)
		if e == nil {
			if storedSize != object.SizeBytes {
				return nil, uuid.Nil, ErrIntegrity
			}
			if state != "quarantined" && state != "verified" {
				return nil, uuid.Nil, ErrConflict
			}
			charge, err := ledger.Inspect(ctx, tx, scope, object.ID)
			if err != nil {
				return nil, uuid.Nil, ledgerError(err)
			}
			if charge.State != "charged" || !charge.Bytes.Valid || charge.Bytes.Int64 != object.SizeBytes {
				return nil, uuid.Nil, ErrUnavailable
			}
			receipt, e := s.Gateway.Stat(forSource(ctx, tx, "stat", object), object)
			if e != nil {
				return nil, uuid.Nil, ErrUnavailable
			}
			now, e := dbNow(ctx, tx)
			if e != nil {
				return nil, uuid.Nil, e
			}
			if _, e = s.objectReceipt(receipt, object, now); e != nil {
				return nil, uuid.Nil, e
			}
			if !policy.ExpiresAt.After(now) {
				return nil, uuid.Nil, ErrRuntimeUnsupported
			}
			existing, e := scanSource(tx.QueryRowContext(ctx, `SELECT `+sourceColumns+` FROM functions_sources s JOIN functions_objects o ON o.id=s.object_id WHERE s.function_id=$1 AND s.object_id=$2`, functionID, object.ID))
			if e == nil {
				return existing, existing.ID, nil
			}
			if !errors.Is(e, ErrNotFound) {
				return nil, uuid.Nil, e
			}
		} else if errors.Is(e, sql.ErrNoRows) {
			hold, e := ledger.ReserveDirect(ctx, tx, scope, object.SizeBytes)
			if e != nil {
				return nil, uuid.Nil, ledgerError(e)
			}
			receipt, e := s.Gateway.Put(forSource(ctx, tx, "put", object), object, bytes.NewReader(archive))
			if e != nil {
				return nil, uuid.Nil, ErrUnavailable
			}
			now, e := dbNow(ctx, tx)
			if e != nil {
				return nil, uuid.Nil, e
			}
			object, e = s.objectReceipt(receipt, object, now)
			if e != nil {
				return nil, uuid.Nil, e
			}
			if !policy.ExpiresAt.After(now) {
				return nil, uuid.Nil, ErrRuntimeUnsupported
			}
			manifestHash := digest(raw)
			if e = ledger.InsertUncharged(ctx, tx, scope, accounting.Object{ID: object.ID, Kind: object.Kind, SHA256: object.SHA256, StorageKey: object.StorageKey, State: "quarantined", SizeBytes: object.SizeBytes, ManifestSHA256: &manifestHash, SigningKeyID: &receipt.KeyID}); e != nil {
				return nil, uuid.Nil, ledgerError(e)
			}
			if e = ledger.ChargeDirect(ctx, tx, hold, object.ID); e != nil {
				return nil, uuid.Nil, ledgerError(e)
			}
		} else {
			return nil, uuid.Nil, e
		}
		source, e := scanSource(tx.QueryRowContext(ctx, `WITH inserted AS (INSERT INTO functions_sources(project_id,environment,function_id,object_id,manifest,state,created_at,updated_at) VALUES($1,$2,$3,$4,$5,'quarantined',clock_timestamp(),clock_timestamp()) RETURNING *) SELECT `+sourceColumns+` FROM inserted s JOIN functions_objects o ON o.id=s.object_id`, p.ProjectID, sc.environment, functionID, object.ID, raw))
		return source, source.ID, e
	})
	if e != nil {
		return out, e
	}
	if json.Unmarshal(reply, &out) != nil {
		return out, ErrUnavailable
	}
	return out, nil
}

// ValidateSource implements M12 source layout/lock-presence validation only. A
// validated source is not a dependency, build, artifact or runtime acceptance.
func (s *Store) ValidateSource(ctx context.Context, p Principal, functionID, sourceID, key uuid.UUID) (Validation, error) {
	var out Validation
	reply, e := s.mutate(ctx, p, functionID, key, "M12", sourceID, struct{}{}, 200, func(ctx context.Context, tx *sql.Tx, sc scope) (any, uuid.UUID, error) {
		source, object, e := sourceObject(ctx, tx, p, sc.environment, functionID, sourceID)
		if e != nil {
			return nil, uuid.Nil, e
		}
		if e = knownSourceCharge(ctx, tx, p, sc.environment, object); e != nil {
			return nil, uuid.Nil, e
		}
		r, e := runtimeRow(ctx, tx, source.Manifest.RuntimeID)
		if e != nil {
			return nil, uuid.Nil, e
		}
		if r.Family != sc.family {
			return nil, uuid.Nil, ErrRuntimeUnsupported
		}
		policy, e := s.policy(ctx, tx, r)
		if e != nil {
			return nil, uuid.Nil, e
		}
		b, e := s.readSource(ctx, tx, object)
		if e != nil {
			return nil, uuid.Nil, e
		}
		files, release, e := boundedArchive(b)
		if e != nil {
			return nil, uuid.Nil, e
		}
		defer release()
		now, e := dbNow(ctx, tx)
		if e != nil {
			return nil, uuid.Nil, e
		}
		if !policy.ExpiresAt.After(now) {
			return nil, uuid.Nil, ErrRuntimeUnsupported
		}
		raw, _ := json.Marshal(source.Manifest)
		_, e = fnruntime.ValidateSource(raw, files, r.Language, r.Key)
		release()
		result := Validation{Valid: e == nil, Diagnostics: []Diagnostic{}}
		state := "validated"
		if e != nil {
			state = "rejected"
			result.Diagnostics = append(result.Diagnostics, Diagnostic{Code: "SOURCE_LAYOUT_INVALID", Path: "manifest.json", Message: "Entry point and required dependency lock files must match the runtime profile."})
		}
		diagnostics, _ := json.Marshal(result.Diagnostics)
		if _, e = tx.ExecContext(ctx, `UPDATE functions_sources SET state=$2,diagnostics=$3,updated_at=clock_timestamp() WHERE id=$1`, sourceID, state, diagnostics); e != nil {
			return nil, uuid.Nil, e
		}
		if result.Valid {
			if _, e = tx.ExecContext(ctx, `UPDATE functions_objects SET state='verified',updated_at=clock_timestamp() WHERE id=$1`, object.ID); e != nil {
				return nil, uuid.Nil, e
			}
		}
		return result, sourceID, nil
	})
	if e != nil {
		return out, e
	}
	if json.Unmarshal(reply, &out) != nil {
		return out, ErrUnavailable
	}
	return out, nil
}

// DownloadSource is canonical M62; M11 remains the catalog's JSON metadata read.
func (s *Store) DownloadSource(ctx context.Context, p Principal, functionID, sourceID uuid.UUID) ([]byte, string, error) {
	if s.DB == nil {
		return nil, "", ErrUnavailable
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	tx, e := s.DB.BeginTx(ctx, nil)
	if e != nil {
		return nil, "", e
	}
	defer tx.Rollback()
	sc, e := s.lock(ctx, tx, p, functionID, false)
	if e != nil {
		return nil, "", e
	}
	_, object, e := sourceObject(ctx, tx, p, sc.environment, functionID, sourceID)
	if e != nil {
		return nil, "", e
	}
	b, e := s.readSource(ctx, tx, object)
	if e != nil {
		return nil, "", e
	}
	if e = tx.Commit(); e != nil {
		return nil, "", e
	}
	return b, object.SHA256, nil
}
