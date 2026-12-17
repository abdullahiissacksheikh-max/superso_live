package workerlogs

import (
	"context"
	"database/sql"
	"encoding/hex"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/accounting"
	"superso.io/core/internal/modules/functions/workerengine"
)

// FlushBinding identifies one physical producer. It carries no lease token,
// invocation payload or guest output.
type FlushBinding struct {
	JobID, LeaseID, WorkerID, ProjectID uuid.UUID
	Environment, Kind                   string
	Generation, PolicyEpoch             int64
}

// FlushChunk metadata is ordered from sequence zero. It covers exact persisted
// redacted bytes after chunking, not the guest's unredacted output.
type FlushChunk struct {
	SHA256 string
	Bytes  int64
}

type FlushReceipt struct {
	Binding FlushBinding
	Chunks  []FlushChunk
}

// FlushReceipts is a protected source of independently verified terminal log
// drain receipts for the exact physical binding. found=false means no proof.
// It must authenticate current receipt provenance and final EOF (including
// no truncation), and must neither mutate nor commit the settlement tx.
// Guest reports and worker completion flags are not receipt sources.
type FlushReceipts interface {
	VerifiedFlush(context.Context, *sql.Tx, FlushBinding) (receipt FlushReceipt, found bool, err error)
}

// FlushCustody verifies retained bytes and receipt for a terminal settlement.
// A settled or expired append lease does not by itself invalidate retained log
// custody. The verifier binds the original physical ancestry and never grants
// append authorization. The existing append publisher is not this dependency.
type FlushCustody interface {
	Database() *sql.DB
	VerifyRetainedLog(context.Context, *sql.Tx, FlushBinding, accounting.Object) error
}

type FlushVerifier struct {
	Receipts FlushReceipts
	DB       *sql.DB
	Custody  FlushCustody
}

var _ workerengine.LogFinalization = (*FlushVerifier)(nil)

const maxFlushChunks = 10000
const maxFlushBytes = 1 << 20

// ValidDrainSummary enforces the settlement bounds on independent receipts.
// An explicit empty list differs from missing evidence.
func ValidDrainSummary(chunks []FlushChunk) bool { return chunks != nil && validFlushChunks(chunks) }

func validFlushChunks(chunks []FlushChunk) bool {
	if len(chunks) > maxFlushChunks {
		return false
	}
	var sum int64
	for _, chunk := range chunks {
		if chunk.Bytes < 1 || chunk.Bytes > 64<<10 || len(chunk.SHA256) != 64 {
			return false
		}
		bytes, err := hex.DecodeString(chunk.SHA256)
		if err != nil || hex.EncodeToString(bytes) != chunk.SHA256 {
			return false
		}
		sum += chunk.Bytes
		if sum > maxFlushBytes {
			return false
		}
	}
	return true
}

// VerifyFlush runs only through workerengine's fenced settlement, under the
// same project and lease locks as terminal closure. Absence or a mismatch
// cannot claim complete logs. SQL/custody errors abort settlement rather than
// manufacturing proof. No data is written and no bytes are returned.
func (v *FlushVerifier) VerifyFlush(ctx context.Context, tx *sql.Tx, p workerengine.Peer, j workerengine.Job, l workerengine.Lease, f workerengine.Finish) (bool, error) {
	if v == nil || ctx == nil || tx == nil || ctx.Err() != nil || v.DB == nil ||
		!available(v.Receipts) || !available(v.Custody) || v.Custody.Database() != v.DB {
		return false, ErrUnavailable
	}
	if f.LogsIncomplete || j.Kind == "readiness" {
		return false, nil
	}
	binding := FlushBinding{JobID: j.ID, LeaseID: l.LeaseID, WorkerID: p.ID, ProjectID: j.ProjectID,
		Environment: j.Environment, Kind: j.Kind, Generation: l.Generation, PolicyEpoch: j.PolicyEpoch}
	if !validFlushScope(binding, j, l, f) {
		return false, ErrUnavailable
	}

	proof, found, err := v.Receipts.VerifiedFlush(ctx, tx, binding)
	if err != nil || ctx.Err() != nil {
		return false, ErrUnavailable
	}
	if !found || proof.Binding != binding || !validFlushChunks(proof.Chunks) {
		return false, nil
	}
	expected := append([]FlushChunk(nil), proof.Chunks...)
	rows, err := tx.QueryContext(ctx, `
 SELECT c.sequence,c.sha256,c.object_id,
        c.project_id=$2 AND c.environment=$3
        AND c.build_id IS NOT DISTINCT FROM $4::uuid
        AND c.attempt_id IS NOT DISTINCT FROM $5::uuid
        AND c.deployment_id IS NULL
        AND o.project_id=$2 AND o.environment=$3,
        c.truncated,o.kind,o.sha256,o.size_bytes,o.state,
        o.storage_key,o.storage_charge_state,o.storage_charged_bytes,
        o.manifest_sha256,o.signing_key_id
 FROM functions_log_chunks c LEFT JOIN functions_objects o ON o.id=c.object_id
 WHERE c.lease_id=$1 ORDER BY c.sequence LIMIT 10001
 `, l.LeaseID, j.ProjectID, j.Environment, LogBuildID(j), l.ExecutionAttemptID)
	if err != nil {
		return false, ErrUnavailable
	}
	objects, matched, err := readFlushObjects(rows, expected)
	if err != nil {
		return false, ErrUnavailable
	}
	if !matched {
		return false, nil
	}
	for _, obj := range objects {
		if v.Custody.VerifyRetainedLog(ctx, tx, binding, cloneObject(obj)) != nil {
			return false, ErrUnavailable
		}
	}
	if ctx.Err() != nil {
		return false, ErrUnavailable
	}
	return true, nil
}

func validFlushScope(b FlushBinding, j workerengine.Job, l workerengine.Lease, f workerengine.Finish) bool {
	if b.JobID == uuid.Nil || b.LeaseID == uuid.Nil || b.WorkerID == uuid.Nil || b.ProjectID == uuid.Nil ||
		(b.Environment != "development" && b.Environment != "production") || b.Generation < 1 || b.PolicyEpoch < 0 ||
		l.JobID != b.JobID || l.ProjectID != b.ProjectID || l.Environment != b.Environment ||
		l.FunctionID != j.FunctionID || l.ResourceID != j.ResourceID || l.Kind != j.Kind ||
		f.Kind != j.Kind || f.LeaseID != l.LeaseID || f.Generation != l.Generation {
		return false
	}
	switch j.Kind {
	case "build":
		return j.BuildID != nil && *j.BuildID != uuid.Nil && l.ExecutionAttemptID == nil
	case "execution":
		// Original execution claims carry the retained version's build ancestry.
		// It must not be used as the owner of a build log stream.
		if j.BuildID != nil && (*j.BuildID == uuid.Nil || j.VersionID == nil || *j.VersionID == uuid.Nil || j.DeploymentID == nil || *j.DeploymentID == uuid.Nil) {
			return false
		}
		return j.ExecutionID != nil && *j.ExecutionID != uuid.Nil && j.ResourceID == *j.ExecutionID && l.ExecutionAttemptID != nil && *l.ExecutionAttemptID != uuid.Nil
	default:
		return false
	}
}

func readFlushObjects(rows *sql.Rows, expected []FlushChunk) ([]accounting.Object, bool, error) {
	defer rows.Close()
	objects := make([]accounting.Object, 0, len(expected))
	for rows.Next() {
		var sequence int64
		var chunkSHA, charge string
		var ancestry, truncated bool
		var charged sql.NullInt64
		var obj accounting.Object
		if err := rows.Scan(&sequence, &chunkSHA, &obj.ID, &ancestry, &truncated, &obj.Kind, &obj.SHA256,
			&obj.SizeBytes, &obj.State, &obj.StorageKey, &charge, &charged, &obj.ManifestSHA256, &obj.SigningKeyID); err != nil {
			return nil, false, err
		}
		n := len(objects)
		if n >= len(expected) || !flushRowMatches(int64(n), sequence, expected[n], chunkSHA, obj, ancestry, truncated, charge, charged) {
			return nil, false, nil
		}
		objects = append(objects, obj)
	}
	if err := rows.Err(); err != nil {
		return nil, false, err
	}
	return objects, len(objects) == len(expected), nil
}
func flushRowMatches(index, sequence int64, want FlushChunk, chunkSHA string, obj accounting.Object, ancestry, truncated bool, charge string, charged sql.NullInt64) bool {
	return index == sequence && ancestry && !truncated && obj.ID != uuid.Nil && obj.Kind == "log" &&
		obj.State == "verified" && chunkSHA == want.SHA256 && obj.SHA256 == want.SHA256 &&
		obj.SizeBytes == want.Bytes && charge == "charged" && charged.Valid && charged.Int64 == want.Bytes
}
