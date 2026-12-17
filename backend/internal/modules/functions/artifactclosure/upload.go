package artifactclosure

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/accounting"
	"superso.io/core/internal/modules/functions/artifact"
	"superso.io/core/internal/modules/functions/workerengine"
)

const uploadOperation = "internal_worker_artifact_upload"

type uploadRecord struct {
	Schema        string    `json:"schema"`
	ObjectID      uuid.UUID `json:"object_id"`
	JobID         uuid.UUID `json:"job_id"`
	LeaseID       uuid.UUID `json:"lease_id"`
	WorkerID      uuid.UUID `json:"worker_id"`
	BuildID       uuid.UUID `json:"build_id"`
	SourceID      uuid.UUID `json:"source_id"`
	Generation    int64     `json:"generation"`
	PolicyEpoch   int64     `json:"policy_epoch"`
	ProfileSHA256 string    `json:"profile_sha256"`
	SHA256        string    `json:"sha256"`
	SizeBytes     int64     `json:"size_bytes"`
}

func actor(sc Scope) string {
	return artifact.Digest([]byte(uploadOperation + ":" + sc.Peer.ID.String() + ":" + sc.Job.ID.String()))
}
func record(sc Scope, o accounting.Object) uploadRecord {
	return uploadRecord{"superso.functions.artifact-upload/1", o.ID, sc.Job.ID, sc.Lease.LeaseID, sc.Peer.ID, *sc.Job.BuildID, *sc.Job.SourceID, sc.Lease.Generation, sc.Job.PolicyEpoch, sc.Job.BuildProfile.Policy.Runtime.ProfileSHA256, o.SHA256, o.SizeBytes}
}
func loadUpload(ctx context.Context, tx *sql.Tx, sc Scope) (uploadRecord, bool, error) {
	var out uploadRecord
	var raw []byte
	var sha string
	var status sql.NullInt64
	var expiry time.Time
	var function uuid.NullUUID
	e := tx.QueryRowContext(ctx, `SELECT request_hash,response_status,response_metadata,expires_at,function_id FROM functions_idempotency WHERE project_id=$1 AND environment=$2 AND actor_hash=$3 AND operation=$4 AND key=$5 FOR UPDATE`, sc.Job.ProjectID, sc.Job.Environment, actor(sc), uploadOperation, sc.Lease.LeaseID).Scan(&sha, &status, &raw, &expiry, &function)
	if errors.Is(e, sql.ErrNoRows) {
		return out, false, nil
	}
	if e != nil {
		return out, false, ErrUnavailable
	}
	var fields map[string]json.RawMessage
	_ = json.Unmarshal(raw, &fields)
	keys := []string{"schema", "object_id", "job_id", "lease_id", "worker_id", "build_id", "source_id", "generation", "policy_epoch", "profile_sha256", "sha256", "size_bytes"}
	if len(fields) != len(keys) {
		return out, false, ErrUnavailable
	}
	for _, k := range keys {
		if fields[k] == nil || string(fields[k]) == "null" {
			return out, false, ErrUnavailable
		}
	}
	if json.Unmarshal(raw, &out) != nil {
		return out, false, ErrUnavailable
	}
	want := record(sc, accounting.Object{ID: out.ObjectID, SHA256: out.SHA256, SizeBytes: out.SizeBytes})
	now, e := dbNow(ctx, tx)
	if e != nil || out != want || out.ObjectID == uuid.Nil || !validDigest(out.SHA256) || out.SizeBytes < 1 || out.SizeBytes > artifact.MaxArtifactBytes || sha != out.SHA256 || !status.Valid || status.Int64 != 200 || !function.Valid || function.UUID != sc.Job.FunctionID || expiry.Before(sc.Job.DeadlineAt) || !expiry.After(now) {
		return uploadRecord{}, false, ErrUnavailable
	}
	return out, true, nil
}
func uploadObject(ctx context.Context, tx *sql.Tx, sc Scope, r uploadRecord) (accounting.Object, error) {
	c, e := (accounting.Ledger{}).Inspect(ctx, tx, accounting.Scope{ProjectID: sc.Job.ProjectID, Environment: sc.Job.Environment}, r.ObjectID)
	if e != nil || c.State != "uncharged" || !c.Bytes.Valid || c.Bytes.Int64 != 0 || c.Object.Kind != "artifact" || c.Object.State != "quarantined" || c.Object.SHA256 != r.SHA256 || c.Object.SizeBytes != r.SizeBytes || c.Object.StorageKey != strings.Join([]string{"private", sc.Job.ProjectID.String(), sc.Job.Environment, "artifact", r.SHA256, r.ObjectID.String()}, "/") {
		return accounting.Object{}, ErrUnavailable
	}
	return c.Object, nil
}
func (s *Store) Upload(ctx context.Context, p workerengine.Peer, id uuid.UUID, proof workerengine.Proof, input io.Reader) (Ack, error) {
	if !validProof(proof) || id == uuid.Nil || input == nil {
		return Ack{}, ErrInvalid
	}
	if !s.ready() {
		return Ack{}, ErrUnavailable
	}
	closer, ok := input.(io.Closer)
	if !ok {
		return Ack{}, ErrInvalid
	}
	release, e := s.Transfers.Acquire(ctx)
	if e != nil {
		return Ack{}, e
	}
	if release == nil {
		return Ack{}, ErrUnavailable
	}
	defer release()
	e = s.Engine.WithArtifactAuthority(ctx, p, id, proof, func(ctx context.Context, tx *sql.Tx, j workerengine.Job, l workerengine.Lease) error {
		sc := cleanScope(p, j, l)
		if e := s.current(ctx, tx, sc); e != nil {
			return e
		}
		logical, e := s.logical(ctx, tx, sc, nil)
		if e != nil {
			return e
		}
		stop := context.AfterFunc(ctx, func() { _ = closer.Close() })
		defer stop()
		// Allocate one exact bounded buffer after native reservation authority.
		// io.ReadAll's growth strategy could transiently exceed this100MiB cap.
		raw := make([]byte, artifact.MaxArtifactBytes)
		n, e := io.ReadFull(input, raw)
		if e == io.EOF || e == io.ErrUnexpectedEOF {
			raw = raw[:n]
			e = nil
		} else if e == nil {
			var tail [1]byte
			var got int
			got, e = input.Read(tail[:])
			if got > 0 {
				e = ErrTooLarge
			} else if e == io.EOF {
				e = nil
			} else if e == nil {
				e = ErrInvalid
			}
		}
		defer clear(raw)
		if ctx.Err() != nil {
			return workerengine.ErrStale
		}
		if len(raw) > artifact.MaxArtifactBytes || errors.Is(e, ErrTooLarge) {
			return ErrTooLarge
		}
		if e != nil || len(raw) == 0 {
			return ErrInvalid
		}
		if e = s.unchangedLogical(ctx, tx, sc, nil, logical); e != nil {
			return e
		}
		sha := artifact.Digest(raw)
		r, exists, e := loadUpload(ctx, tx, sc)
		if e != nil {
			return e
		}
		if exists {
			if r.SHA256 != sha || r.SizeBytes != int64(len(raw)) {
				return ErrConflict
			}
			obj, e := uploadObject(ctx, tx, sc, r)
			if e != nil {
				return e
			}
			exact, e := s.logical(ctx, tx, sc, &obj.ID)
			if e != nil {
				return e
			}
			data, _, e := s.Publisher.ReadArtifact(ctx, tx, cleanScope(p, j, l), obj)
			defer clear(data)
			if e != nil || artifact.Digest(data) != sha {
				return ErrUnavailable
			}
			return s.unchangedLogical(ctx, tx, sc, &obj.ID, exact)
		}
		obj, e := s.Publisher.PublishArtifact(ctx, tx, cleanScope(p, j, l), raw)
		if e != nil {
			return ErrUnavailable
		}
		if obj.Kind != "artifact" || obj.State != "quarantined" || obj.SHA256 != sha || obj.SizeBytes != int64(len(raw)) {
			return ErrUnavailable
		}
		if e = s.unchangedLogical(ctx, tx, sc, nil, logical); e != nil {
			return e
		}
		r = record(sc, obj)
		if _, e = uploadObject(ctx, tx, sc, r); e != nil {
			return e
		}
		metadata, _ := json.Marshal(r)
		_, e = tx.ExecContext(ctx, `INSERT INTO functions_idempotency(project_id,environment,actor_hash,operation,function_id,key,request_hash,response_status,response_metadata,expires_at) VALUES($1,$2,$3,$4,$5,$6,$7,200,$8,$9)`, j.ProjectID, j.Environment, actor(sc), uploadOperation, j.FunctionID, l.LeaseID, sha, metadata, j.DeadlineAt.Add(24*time.Hour))
		if e != nil {
			return ErrUnavailable
		}
		return s.unchangedLogical(ctx, tx, sc, nil, logical)
	})
	if e != nil {
		return Ack{}, e
	}
	return Ack{true}, nil
}
func validProof(p workerengine.Proof) bool {
	return p.LeaseID != uuid.Nil && p.Generation >= 1 && len(p.LeaseToken) >= 32 && len(p.LeaseToken) <= 256
}
