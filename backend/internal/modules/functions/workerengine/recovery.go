package workerengine

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	fnruntime "superso.io/core/internal/modules/functions/runtime"
	"time"
)

// RecoverExpired never adopts a guest or automatically retries an unknown effect.
// Expiry+5s merely selects candidates; authenticated physical teardown+metering
// observations remain mandatory before freeing a single resource reservation.
func (s *Store) RecoverExpired(ctx context.Context, authority RecoveryAuthority, limit int) (RecoveryResult, error) {
	var out RecoveryResult
	if s == nil || s.DB == nil || s.Cipher == nil || authority == nil {
		return out, ErrUnavailable
	}
	if limit < 1 || limit > 100 {
		return out, ErrInvalid
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	last, after := s.LeaseCursor.Position()
	rows, err := s.DB.QueryContext(ctx, `SELECT l.id,l.lease_expires_at FROM functions_job_leases l JOIN functions_jobs j ON j.lease_id=l.id AND j.id=l.job_id WHERE l.state IN ('leased','running') AND j.state IN ('leased','running') AND l.lease_expires_at+interval '5 seconds'<=clock_timestamp() ORDER BY (l.lease_expires_at,l.id)<=($2::timestamptz,$3::uuid),l.lease_expires_at,l.id LIMIT $1`, limit, last, after)
	if err != nil {
		return out, err
	}
	type candidate struct {
		id      uuid.UUID
		expires time.Time
	}
	var items []candidate
	for rows.Next() {
		var v candidate
		if err = rows.Scan(&v.id, &v.expires); err != nil {
			rows.Close()
			return out, err
		}
		items = append(items, v)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return out, err
	}
	for _, v := range items {
		s.LeaseCursor.Advance(v.expires, v.id)
		changed, err := s.recoverOne(ctx, authority, v.id)
		if errors.Is(err, ErrUnavailable) || errors.Is(err, ErrStale) {
			out.Blocked++
			continue
		}
		if err != nil {
			return out, err
		}
		if changed {
			out.Settled++
		}
	}
	return out, nil
}
func (s *Store) recoverOne(ctx context.Context, authority RecoveryAuthority, id uuid.UUID) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	var p Peer
	var jobID, requestID uuid.UUID
	var keyID string
	var blob []byte
	err = tx.QueryRowContext(ctx, `SELECT l.worker_id,w.pool,w.certificate_fingerprint,l.job_id,l.claim_request_id,l.claim_reply_key_id,l.claim_reply_sealed FROM functions_job_leases l JOIN functions_workers w ON w.id=l.worker_id WHERE l.id=$1 AND l.state IN ('leased','running')`, id).Scan(&p.ID, &p.Pool, &p.CertificateFingerprint, &jobID, &requestID, &keyID, &blob)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if !kind(p.Pool) {
		return false, ErrStale
	}
	// Same pool fence as claims; recovery cannot release slots concurrently with a
	// count/admission from a half-settled transaction.
	if _, err = tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(1398097486,$1)`, poolOrdinal(p.Pool)); err != nil {
		return false, err
	}
	plain, err := s.Cipher.Open(ctx, keyID, ClaimBinding{p.ID, requestID, id}, blob)
	if err != nil {
		return false, ErrUnavailable
	}
	defer clear(plain)
	var original envelope
	if fnruntime.ValidateJSON(plain, 16<<10) != nil || json.Unmarshal(plain, &original) != nil {
		return false, ErrUnavailable
	}
	a, err := s.terminalTx(ctx, tx, p, jobID, Proof{LeaseID: id, Generation: original.Lease.Generation, LeaseToken: original.Lease.LeaseToken}, true)
	if err != nil {
		return false, err
	}
	if a.state != "leased" && a.state != "running" {
		return false, nil
	}
	var expired bool
	if err = tx.QueryRowContext(ctx, `SELECT lease_expires_at+interval '5 seconds'<=clock_timestamp() FROM functions_job_leases WHERE id=$1`, id).Scan(&expired); err != nil {
		return false, err
	}
	if !expired {
		return false, nil
	}
	var finish Finish
	unmetered := false
	if u, ok := authority.(UnmeteredRecovery); ok {
		finish, unmetered, err = u.ObserveRecovery(ctx, p, cloneJob(a.Job), cloneLease(a.Lease))
	} else {
		finish, err = authority.Observe(ctx, p, cloneJob(a.Job), cloneLease(a.Lease))
	}
	if err != nil {
		return false, ErrUnavailable
	}
	// Recovery observations can never manufacture a successful artifact/result.
	finish.Proof = Proof{LeaseID: id, Generation: a.Lease.Generation, LeaseToken: a.Lease.LeaseToken}
	if finish.Kind != a.Job.Kind || finish.Outcome == "succeeded" || validateFinish(finish) != nil {
		return false, ErrUnavailable
	}
	if unmetered {
		err = s.finishUnmetered(ctx, tx, p, a, finish)
	} else {
		err = s.finish(ctx, tx, p, a, finish, true)
	}
	if err != nil {
		return false, err
	}
	body, _ := json.Marshal(finish)
	defer clear(body)
	hash := terminalFingerprint(finish.LeaseToken, body)
	_, err = tx.ExecContext(ctx, `INSERT INTO functions_idempotency(project_id,environment,actor_hash,operation,function_id,key,request_hash,response_status,response_metadata,expires_at,created_at,updated_at) VALUES($1,$2,$3,$4,$5,$6,$7,200,'{"accepted":true}',clock_timestamp()+interval '7 days',clock_timestamp(),clock_timestamp())`, a.Job.ProjectID, a.Job.Environment, digest([]byte(p.ID.String())), completionOperation, a.Job.FunctionID, id, hash)
	if err != nil {
		return false, err
	}
	if err = tx.Commit(); err != nil {
		return false, err
	}
	return true, nil
}
