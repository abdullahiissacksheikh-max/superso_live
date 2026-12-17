package buildplane

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/accounting"
	"superso.io/core/internal/modules/functions/artifact"
)

const buildColumns = `b.id,b.project_id,b.environment,b.created_at,b.function_id,b.source_id,b.state,v.id,b.error_code,b.logs_incomplete,b.cancel_requested_at IS NOT NULL`
const artifactReservation = int64(artifact.MaxArtifactBytes)
const buildLogReservation int64 = 1 << 20
const buildStorageReservation = artifactReservation + buildLogReservation

// All control-plane build admissions share this database-scoped transaction
// advisory lock. COUNT without this serialization is not safe global admission.
const buildAdmissionLock = int64(8125873034943996961)

func scanBuild(row scanner) (Build, error) {
	var b Build
	e := row.Scan(&b.ID, &b.ProjectID, &b.Environment, &b.CreatedAt, &b.FunctionID, &b.SourceID, &b.State, &b.VersionID, &b.ErrorCode, &b.LogsIncomplete, &b.CancelRequested)
	if errors.Is(e, sql.ErrNoRows) {
		return b, ErrNotFound
	}
	return b, e
}
func getBuild(ctx context.Context, tx *sql.Tx, p Principal, env string, functionID, id uuid.UUID) (Build, error) {
	return scanBuild(tx.QueryRowContext(ctx, `SELECT `+buildColumns+` FROM functions_builds b LEFT JOIN functions_versions v ON v.build_id=b.id WHERE b.id=$1 AND b.project_id=$2 AND b.environment=$3 AND b.function_id=$4`, id, p.ProjectID, env, functionID))
}

func (s *Store) admitBuild(ctx context.Context, tx *sql.Tx, p Principal, sc scope, functionID, sourceID uuid.UUID, retryOf *uuid.UUID) (Build, error) {
	var out Build
	source, object, e := sourceObject(ctx, tx, p, sc.environment, functionID, sourceID)
	if e != nil {
		return out, e
	}
	if e = knownSourceCharge(ctx, tx, p, sc.environment, object); e != nil {
		return out, e
	}
	if source.State != "validated" {
		return out, ErrConflict
	}
	var verified bool
	if e = tx.QueryRowContext(ctx, `SELECT state='verified' FROM functions_objects WHERE id=$1 FOR SHARE`, object.ID).Scan(&verified); e != nil {
		return out, e
	}
	if !verified {
		return out, ErrIntegrity
	}
	runtime, e := runtimeRow(ctx, tx, source.Manifest.RuntimeID)
	if e != nil {
		return out, e
	}
	if runtime.Family != sc.family {
		return out, ErrRuntimeUnsupported
	}
	policy, e := s.policy(ctx, tx, runtime)
	if e != nil {
		return out, e
	}
	if policy.offline == nil {
		return out, ErrRuntimeUnsupported
	}
	var capabilities []byte
	var toolchain string
	if e = tx.QueryRowContext(ctx, `SELECT capabilities,toolchain_version FROM functions_runtimes WHERE id=$1`, runtime.ID).Scan(&capabilities, &toolchain); e != nil {
		return out, e
	}
	if !boundedRuntimeCapabilities(capabilities) || len(toolchain) > 128 || toolchain == "" {
		return out, ErrRuntimeUnsupported
	}
	receipt, e := s.Gateway.Stat(forSource(ctx, tx, "stat", object), object)
	if e != nil {
		return out, ErrUnavailable
	}
	now, e := dbNow(ctx, tx)
	if e != nil {
		return out, e
	}
	if _, e = s.objectReceipt(receipt, object, now); e != nil {
		return out, e
	}
	deadline := now.Add(5 * time.Minute)
	if policy.ExpiresAt.Before(deadline) {
		return out, ErrRuntimeUnsupported
	}
	if e = quota(ctx, tx, p, sc.environment); e != nil {
		return out, e
	}
	var projectPending, globalPending, projectMax int
	if e = tx.QueryRowContext(ctx, `SELECT count(*) FROM functions_jobs j JOIN functions_builds b ON b.id=j.build_id WHERE j.kind='build' AND j.state IN ('queued','leased','running','retry_wait') AND b.state IN ('queued','leased','running','retry_wait') AND j.project_id=$1`, p.ProjectID).Scan(&projectPending); e != nil {
		return out, e
	}
	if e = tx.QueryRowContext(ctx, `SELECT count(*) FROM functions_jobs j JOIN functions_builds b ON b.id=j.build_id WHERE j.kind='build' AND j.state IN ('queued','leased','running','retry_wait') AND b.state IN ('queued','leased','running','retry_wait')`).Scan(&globalPending); e != nil {
		return out, e
	}
	if e = tx.QueryRowContext(ctx, `SELECT max_queue FROM functions_quotas WHERE project_id=$1`, p.ProjectID).Scan(&projectMax); e != nil {
		return out, e
	}
	if projectPending >= policy.MaxProjectPendingBuilds || projectPending >= projectMax || globalPending >= policy.MaxGlobalPendingBuilds {
		return out, ErrQuota
	}
	if e = consumeBuildRate(ctx, tx, p, sc.environment); e != nil {
		return out, e
	}
	result, e := tx.ExecContext(ctx, `UPDATE functions_quotas SET reserved_storage_bytes=reserved_storage_bytes+$2,updated_at=clock_timestamp() WHERE project_id=$1 AND storage_bytes+reserved_storage_bytes+$2<=max_storage_bytes`, p.ProjectID, buildStorageReservation)
	if e != nil {
		return out, e
	}
	n, _ := result.RowsAffected()
	if n != 1 {
		return out, ErrQuota
	}
	var id uuid.UUID
	e = tx.QueryRowContext(ctx, `INSERT INTO functions_builds(project_id,environment,function_id,source_id,runtime_id,state,retry_of,deadline_at,created_at,updated_at) VALUES($1,$2,$3,$4,$5,'queued',$6,$7,clock_timestamp(),clock_timestamp()) RETURNING id`, p.ProjectID, sc.environment, functionID, sourceID, runtime.ID, retryOf, deadline).Scan(&id)
	if e != nil {
		return out, e
	}
	if _, e = tx.ExecContext(ctx, `INSERT INTO functions_jobs(project_id,environment,kind,function_id,build_id,state,available_at,deadline_at,created_at,updated_at) VALUES($1,$2,'build',$3,$4,'queued',clock_timestamp(),$5,clock_timestamp(),clock_timestamp())`, p.ProjectID, sc.environment, functionID, id, deadline); e != nil {
		return out, e
	}
	manifestBytes, _ := json.Marshal(source.Manifest)
	budget, _ := json.Marshal(buildBudget{Schema: "superso.functions.build-reservation/3", Offline: &policy.offline.Receipt, Bytes: artifactReservation, Logs: buildLogReservation, Total: buildStorageReservation, Slots: 1, Admission: policy.AdmissionPolicySHA256, Profile: policy.ProfileSHA256, Image: runtime.ImageDigest, Adapter: runtime.AdapterDigest, Source: source.SHA256, Manifest: digest(manifestBytes)})
	if _, e = tx.ExecContext(ctx, `INSERT INTO functions_reservations(project_id,environment,build_id,kind,budget,expires_at,created_at,updated_at) VALUES($1,$2,$3,'build',$4,$5,clock_timestamp(),clock_timestamp())`, p.ProjectID, sc.environment, id, budget, deadline); e != nil {
		return out, e
	}
	return getBuild(ctx, tx, p, sc.environment, functionID, id)
}

// CreateBuild (M13) returns only after build/job/reservation/audit/replay commit.
// It queues a qualified isolated build; it never executes or creates a version.
func (s *Store) CreateBuild(ctx context.Context, p Principal, functionID, sourceID, key uuid.UUID) (Build, error) {
	var out Build
	if sourceID == uuid.Nil {
		return out, ErrInvalid
	}
	reply, e := s.mutate(ctx, p, functionID, key, "M13", sourceID, struct{}{}, 202, func(ctx context.Context, tx *sql.Tx, sc scope) (any, uuid.UUID, error) {
		b, e := s.admitBuild(ctx, tx, p, sc, functionID, sourceID, nil)
		return b, b.ID, e
	})
	if e != nil {
		return out, e
	}
	if json.Unmarshal(reply, &out) != nil {
		return out, ErrUnavailable
	}
	return out, nil
}

func settleQueuedReservation(ctx context.Context, tx *sql.Tx, p Principal, env string, id uuid.UUID) error {
	if e := quota(ctx, tx, p, env); e != nil {
		return e
	}
	var rid uuid.UUID
	e := tx.QueryRowContext(ctx, `SELECT id FROM functions_reservations WHERE build_id=$1 AND project_id=$2 AND environment=$3 AND kind='build' AND settled_at IS NULL`, id, p.ProjectID, env).Scan(&rid)
	if errors.Is(e, sql.ErrNoRows) {
		return ErrConflict
	}
	if e != nil {
		return e
	}
	_, e = (accounting.Ledger{Reservations: BuildReservationValidator{}}).SettleReservation(ctx, tx, accounting.Scope{ProjectID: p.ProjectID, Environment: env}, rid)
	return ledgerError(e)
}

// CancelBuild (M17) terminalizes and releases only work with no live physical
// lease. Running work receives a cancellation flag; its reservation remains held
// until a qualified supervisor/reconciler proves termination and settles it.
func (s *Store) CancelBuild(ctx context.Context, p Principal, functionID, buildID, key uuid.UUID, reason string) (Build, error) {
	var out Build
	if buildID == uuid.Nil || !utf8.ValidString(reason) || utf8.RuneCountInString(reason) > 200 {
		return out, ErrInvalid
	}
	reply, e := s.mutate(ctx, p, functionID, key, "M17", buildID, struct{ Reason string }{reason}, 200, func(ctx context.Context, tx *sql.Tx, sc scope) (any, uuid.UUID, error) {
		b, e := getBuild(ctx, tx, p, sc.environment, functionID, buildID)
		if e != nil {
			return nil, uuid.Nil, e
		}
		if b.State == "canceled" {
			return b, b.ID, nil
		}
		if b.State != "queued" && b.State != "retry_wait" && b.State != "leased" && b.State != "running" {
			return nil, uuid.Nil, ErrConflict
		}
		var queuedOnly bool
		e = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM functions_jobs WHERE build_id=$1 AND kind='build') AND NOT EXISTS(SELECT 1 FROM functions_jobs WHERE build_id=$1 AND kind='build' AND (state NOT IN ('queued','retry_wait') OR lease_id IS NOT NULL)) AND NOT EXISTS(SELECT 1 FROM functions_job_leases l JOIN functions_jobs j ON j.id=l.job_id WHERE j.build_id=$1 AND l.state IN ('leased','running'))`, buildID).Scan(&queuedOnly)
		if e != nil {
			return nil, uuid.Nil, e
		}
		state := b.State
		if queuedOnly {
			state = "canceled"
		}
		if _, e = tx.ExecContext(ctx, `UPDATE functions_builds SET cancel_requested_at=coalesce(cancel_requested_at,clock_timestamp()),state=$2,updated_at=clock_timestamp() WHERE id=$1`, buildID, state); e != nil {
			return nil, uuid.Nil, e
		}
		if queuedOnly {
			if _, e = tx.ExecContext(ctx, `UPDATE functions_jobs SET state='terminal',updated_at=clock_timestamp() WHERE build_id=$1 AND kind='build'`, buildID); e != nil {
				return nil, uuid.Nil, e
			}
			if e = settleQueuedReservation(ctx, tx, p, sc.environment, buildID); e != nil {
				return nil, uuid.Nil, e
			}
		}
		b, e = getBuild(ctx, tx, p, sc.environment, functionID, buildID)
		return b, b.ID, e
	})
	if e != nil {
		return out, e
	}
	if json.Unmarshal(reply, &out) != nil {
		return out, ErrUnavailable
	}
	return out, nil
}

// RetryBuild (M18) creates a new build pinned to the original source/runtime.
// Every nonterminal old job/lease blocks retry; nothing overwrites old outcomes.
func (s *Store) RetryBuild(ctx context.Context, p Principal, functionID, buildID, key uuid.UUID, acknowledgeDuplicateRisk bool) (Build, error) {
	var out Build
	if buildID == uuid.Nil || !acknowledgeDuplicateRisk {
		return out, ErrInvalid
	}
	reply, e := s.mutate(ctx, p, functionID, key, "M18", buildID, struct{ AcknowledgeDuplicateRisk bool }{true}, 202, func(ctx context.Context, tx *sql.Tx, sc scope) (any, uuid.UUID, error) {
		old, e := getBuild(ctx, tx, p, sc.environment, functionID, buildID)
		if e != nil {
			return nil, uuid.Nil, e
		}
		if old.State != "failed" && old.State != "canceled" && old.State != "timed_out" {
			return nil, uuid.Nil, ErrConflict
		}
		var live bool
		e = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM functions_jobs WHERE build_id=$1 AND state!='terminal') OR EXISTS(SELECT 1 FROM functions_job_leases l JOIN functions_jobs j ON j.id=l.job_id WHERE j.build_id=$1 AND l.state IN ('leased','running'))`, buildID).Scan(&live)
		if e != nil {
			return nil, uuid.Nil, e
		}
		if live {
			return nil, uuid.Nil, ErrConflict
		}
		var pinnedKey string
		e = tx.QueryRowContext(ctx, `SELECT r.runtime_key FROM functions_builds b JOIN functions_runtimes r ON r.id=b.runtime_id JOIN functions_sources s ON s.id=b.source_id WHERE b.id=$1 AND r.runtime_key=s.manifest->>'runtime_id'`, buildID).Scan(&pinnedKey)
		if errors.Is(e, sql.ErrNoRows) {
			return nil, uuid.Nil, ErrIntegrity
		}
		if e != nil {
			return nil, uuid.Nil, e
		}
		next, e := s.admitBuild(ctx, tx, p, sc, functionID, old.SourceID, &buildID)
		return next, next.ID, e
	})
	if e != nil {
		return out, e
	}
	if json.Unmarshal(reply, &out) != nil {
		return out, ErrUnavailable
	}
	return out, nil
}
