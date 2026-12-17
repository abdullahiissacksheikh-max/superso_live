package deployments

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"github.com/google/uuid"
	"time"
	"unicode/utf8"
)

// Cancel records durable intent. Pristine queued readiness jobs can be canceled
// immediately. Any physical history requires exact independent teardown AND
// physical accounting settlement; expiry, a missing worker or ready state alone
// never proves a sandbox absent or zero usage.
func (s *Store) Cancel(ctx context.Context, p Principal, fid, id, key uuid.UUID, req Cancel) (Deployment, error) {
	var out Deployment
	if p.ProjectID == uuid.Nil || p.DeveloperID == uuid.Nil || fid == uuid.Nil || id == uuid.Nil || key == uuid.Nil || !utf8.ValidString(req.Reason) || !validReason(req.Reason) {
		return out, ErrInvalid
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	tx, e := begin(ctx, s)
	if e != nil {
		return out, e
	}
	defer tx.Rollback()
	env, _, _, e := lock(ctx, tx, p, fid)
	if e != nil {
		return out, e
	}
	request := struct {
		FunctionID, DeploymentID uuid.UUID
		Body                     Cancel
	}{fid, id, req}
	prior, found, hash, e := replay(ctx, tx, p, env, "M29", fid, key, request)
	if e != nil {
		return out, e
	}
	if found {
		return prior, tx.Commit()
	}
	out, e = deployment(ctx, tx, p, env, fid, id)
	if e != nil {
		return out, e
	}
	if out.State == "active" || out.State == "superseded" || out.State == "failed" {
		return Deployment{}, ErrConflict
	}
	terminal := out.State == "canceled"
	proofHash := ""
	if !terminal {
		var snap Cancellation
		snap.ProjectID = p.ProjectID
		snap.Environment = env
		snap.FunctionID = fid
		snap.DeploymentID = id
		snap.Leases = []PhysicalLease{}
		var state string
		var worker, lease sql.NullString
		var expires sql.NullTime
		var attempts int
		rows, e := tx.QueryContext(ctx, `SELECT id,generation,state,worker_id,lease_id,lease_expires_at,attempt_count FROM functions_jobs WHERE project_id=$1 AND environment=$2 AND function_id=$3 AND deployment_id=$4 AND kind='readiness' ORDER BY id FOR UPDATE`, p.ProjectID, env, fid, id)
		if e != nil {
			return Deployment{}, e
		}
		count := 0
		for rows.Next() {
			count++
			if e = rows.Scan(&snap.JobID, &snap.JobGeneration, &state, &worker, &lease, &expires, &attempts); e != nil {
				rows.Close()
				return Deployment{}, e
			}
		}
		e = rows.Err()
		rows.Close()
		if e != nil {
			return Deployment{}, e
		}
		if count != 1 {
			return Deployment{}, ErrUnavailable
		}
		rows, e = tx.QueryContext(ctx, `SELECT id,worker_id,generation,state,lease_token_hash FROM functions_job_leases WHERE job_id=$1 ORDER BY id FOR UPDATE`, snap.JobID)
		if e != nil {
			return Deployment{}, e
		}
		for rows.Next() {
			var l PhysicalLease
			if e = rows.Scan(&l.ID, &l.WorkerID, &l.Generation, &l.State, &l.LeaseTokenHash); e != nil {
				rows.Close()
				return Deployment{}, e
			}
			snap.Leases = append(snap.Leases, l)
		}
		e = rows.Err()
		rows.Close()
		if e != nil {
			return Deployment{}, e
		}
		pristine := state == "queued" && snap.JobGeneration == 0 && attempts == 0 && !worker.Valid && !lease.Valid && !expires.Valid && len(snap.Leases) == 0
		terminal = pristine
		if !pristine && len(snap.Leases) > 0 && s.Teardowns != nil && s.Settlement != nil && len(s.TeardownKeys) > 0 {
			receipt, e := s.Teardowns.Verify(ctx, tx, copyCancellation(snap))
			if e != nil {
				return Deployment{}, ErrUnavailable
			}
			var proof Teardown
			if verifySigned(receipt, s.TeardownKeys, TeardownPurpose, &proof) != nil {
				return Deployment{}, ErrUnavailable
			}
			a, _ := json.Marshal(proof.Cancellation)
			b, _ := json.Marshal(snap)
			clock, e := now(ctx, tx)
			if e != nil {
				return Deployment{}, e
			}
			if !bytes.Equal(a, b) || proof.Schema != TeardownPurpose || !validDigest(proof.EvidenceSHA256) || !validTimes(proof.IssuedAt, proof.ExpiresAt, clock) {
				return Deployment{}, ErrUnavailable
			}
			if e = s.Settlement.SettleCancellation(ctx, tx, copyCancellation(snap), copyTeardown(proof)); e != nil {
				return Deployment{}, e
			}
			// An engine must terminalize and meter physical leases itself. Do not forge
			// finished_at/canceled leases or zero-duration records in this package.
			if e = verifyOriginalSettlement(ctx, tx, snap); e != nil {
				return Deployment{}, e
			}
			clock, e = now(ctx, tx)
			if e != nil {
				return Deployment{}, e
			}
			if !proof.ExpiresAt.After(clock) {
				return Deployment{}, ErrUnavailable
			}
			proofHash = digest(receipt.Payload)
			terminal = true
		}
		if _, e = tx.ExecContext(ctx, `UPDATE functions_deployments SET cancel_requested_at=coalesce(cancel_requested_at,clock_timestamp()),updated_at=clock_timestamp() WHERE id=$1`, id); e != nil {
			return Deployment{}, e
		}
		if terminal {
			if _, e = tx.ExecContext(ctx, `UPDATE functions_jobs SET state='terminal',generation=generation+1,worker_id=NULL,lease_id=NULL,lease_expires_at=NULL,updated_at=clock_timestamp() WHERE id=$1`, snap.JobID); e != nil {
				return Deployment{}, e
			}
			if _, e = tx.ExecContext(ctx, `UPDATE functions_deployments SET state='canceled',updated_at=clock_timestamp() WHERE id=$1`, id); e != nil {
				return Deployment{}, e
			}
		}
		out, e = deployment(ctx, tx, p, env, fid, id)
		if e != nil {
			return Deployment{}, e
		}
	}
	if out.State != "canceled" && out.State != "preparing" && out.State != "ready" {
		return Deployment{}, ErrConflict
	}
	if e = finish(ctx, tx, p, env, "M29", fid, key, hash, out, map[string]any{"physical_terminal": terminal, "teardown_sha256": proofHash}); e != nil {
		return Deployment{}, e
	}
	return out, tx.Commit()
}

func copyCancellation(c Cancellation) Cancellation {
	c.Leases = append([]PhysicalLease{}, c.Leases...)
	return c
}
func copyTeardown(p Teardown) Teardown { p.Cancellation = copyCancellation(p.Cancellation); return p }

// Require every original physical incarnation, not merely absence of currently
// live rows. A faulty settlement cannot delete or replace history to make an
// empty-set query succeed. Callback copies protect the original in-memory set.
func verifyOriginalSettlement(ctx context.Context, tx *sql.Tx, c Cancellation) error {
	var count int
	if e := tx.QueryRowContext(ctx, `SELECT count(*) FROM functions_job_leases WHERE job_id=$1`, c.JobID).Scan(&count); e != nil {
		return e
	}
	if count != len(c.Leases) || count == 0 {
		return ErrUnavailable
	}
	for _, l := range c.Leases {
		var valid bool
		e := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM functions_job_leases l WHERE l.id=$1 AND l.job_id=$2 AND l.project_id=$3 AND l.environment=$4 AND l.worker_id=$5 AND l.generation=$6 AND l.lease_token_hash=$7 AND l.kind='readiness' AND l.execution_id IS NULL AND l.execution_attempt_id IS NULL
   AND l.state IN ('succeeded','failed','timed_out','canceled') AND l.finished_at IS NOT NULL AND isfinite(l.finished_at)
   AND l.duration_ms>=0 AND l.cold_start_ms>=0 AND l.cpu_ms>=0 AND l.memory_mib_ms>=0
   AND (SELECT count(*) FROM functions_usage_records u WHERE u.lease_id=l.id AND u.project_id=l.project_id AND u.environment=l.environment AND u.build_id IS NULL AND u.attempt_id IS NULL AND u.meter IN ('duration_ms','cold_start_ms','cpu_ms','memory_mib_ms') AND u.quantity=CASE u.meter WHEN 'duration_ms' THEN l.duration_ms WHEN 'cold_start_ms' THEN l.cold_start_ms WHEN 'cpu_ms' THEN l.cpu_ms WHEN 'memory_mib_ms' THEN l.memory_mib_ms END)=4)`, l.ID, c.JobID, c.ProjectID, c.Environment, l.WorkerID, l.Generation, l.LeaseTokenHash).Scan(&valid)
		if e != nil {
			return e
		}
		if !valid {
			return ErrUnavailable
		}
	}
	return nil
}
