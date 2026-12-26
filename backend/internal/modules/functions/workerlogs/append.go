package workerlogs

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"reflect"
	"unicode/utf8"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/accounting"
	"superso.io/core/internal/modules/functions/buildplane"
	"superso.io/core/internal/modules/functions/execution"
	"superso.io/core/internal/modules/functions/workerengine"
)

func available(v any) bool {
	if v == nil {
		return false
	}
	r := reflect.ValueOf(v)
	switch r.Kind() {
	case reflect.Ptr, reflect.Map, reflect.Func, reflect.Interface, reflect.Slice, reflect.Chan:
		return !r.IsNil()
	}
	return true
}
func valid(a Append) bool {
	sum := sha256.Sum256([]byte(a.Content))
	return a.LeaseID != uuid.Nil && a.Generation > 0 && len(a.LeaseToken) >= 32 && len(a.LeaseToken) <= 256 && a.Sequence >= 0 && a.Sequence <= 1<<53-1 && len(a.Content) > 0 && len(a.Content) <= 64<<10 && utf8.ValidString(a.Content) && a.SHA256 == hex.EncodeToString(sum[:])
}
func (s *Store) Append(ctx context.Context, p workerengine.Peer, id uuid.UUID, a Append) (Ack, error) {
	if !valid(a) || id == uuid.Nil {
		return Ack{}, ErrInvalid
	}
	if s == nil || s.DB == nil || s.Engine == nil || s.Engine.DB != s.DB || !available(s.Publisher) || s.Publisher.Database() != s.DB || !available(s.Redactor) {
		return Ack{}, ErrUnavailable
	}
	e := s.Engine.WithLogAuthority(ctx, p, id, workerengine.Proof{LeaseID: a.LeaseID, Generation: a.Generation, LeaseToken: a.LeaseToken}, func(ctx context.Context, tx *sql.Tx, j workerengine.Job, l workerengine.Lease) error {
		scope := Scope{j, l}
		// Readiness has no admitted build/execution storage reservation. A native
		// readiness log cap must be approved and wired before enabling its append.
		if j.Kind != "build" && j.Kind != "execution" {
			return ErrUnavailable
		}
		if e := s.redact(ctx, tx, scope, a.Content); e != nil {
			return ErrUnavailable
		}
		if e := producerGraph(ctx, tx, j, l); e != nil {
			return e
		}
		rows, e := tx.QueryContext(ctx, `SELECT c.sequence,c.sha256,c.object_id,c.project_id=$2 AND c.environment=$3 AND c.build_id IS NOT DISTINCT FROM $4::uuid AND c.attempt_id IS NOT DISTINCT FROM $5::uuid AND c.deployment_id IS NULL AND o.project_id=$2 AND o.environment=$3,c.truncated,o.kind,o.sha256,o.size_bytes,o.state,o.storage_key,o.storage_charge_state,o.storage_charged_bytes,o.manifest_sha256,o.signing_key_id FROM functions_log_chunks c JOIN functions_objects o ON o.id=c.object_id WHERE c.lease_id=$1 ORDER BY c.sequence LIMIT 10001`, l.LeaseID, j.ProjectID, j.Environment, LogBuildID(j), l.ExecutionAttemptID)
		if e != nil {
			return ErrUnavailable
		}
		var objects []accounting.Object
		var seq int64
		var total int64
		var duplicate *accounting.Object
		for rows.Next() {
			var n int64
			var sha, charge string
			var o accounting.Object
			var ancestry, truncated bool
			var charged sql.NullInt64
			if e = rows.Scan(&n, &sha, &o.ID, &ancestry, &truncated, &o.Kind, &o.SHA256, &o.SizeBytes, &o.State, &o.StorageKey, &charge, &charged, &o.ManifestSHA256, &o.SigningKeyID); e != nil {
				rows.Close()
				return ErrUnavailable
			}
			if len(objects) >= 10000 || !ancestry || truncated || n != seq || o.Kind != "log" || o.State != "verified" || o.SHA256 != sha || o.SizeBytes < 1 || o.SizeBytes > 64<<10 || charge != "charged" || !charged.Valid || charged.Int64 != o.SizeBytes {
				rows.Close()
				return ErrUnavailable
			}
			total += o.SizeBytes
			if total > 1<<20 {
				rows.Close()
				return ErrUnavailable
			}
			seq++
			objects = append(objects, o)
			if n == a.Sequence {
				if sha != a.SHA256 || o.SizeBytes != int64(len(a.Content)) {
					rows.Close()
					return ErrConflict
				}
				copy := o
				duplicate = &copy
			}
		}
		e = rows.Err()
		rows.Close()
		if e != nil {
			return ErrUnavailable
		}
		// Revalidate retained object custody, including exact replay, rather than
		// returning a false acknowledgement for missing/revoked prior content.
		for _, o := range objects {
			if e = s.verify(ctx, tx, scope, o, false); e != nil {
				return ErrUnavailable
			}
		}
		if duplicate != nil {
			return nil
		}
		if a.Sequence != seq {
			return ErrConflict
		}
		if total+int64(len(a.Content)) > 1<<20 {
			return ErrQuota
		}
		if e = consume(ctx, tx, j, l, p.ID, len(a.Content), seq, total); e != nil {
			return e
		}
		o, e := s.publish(ctx, tx, scope, a.Content)
		if e != nil {
			return ErrUnavailable
		}
		if o.ID == uuid.Nil || o.Kind != "log" || o.SHA256 != a.SHA256 || o.SizeBytes != int64(len(a.Content)) || o.State != "verified" {
			return ErrUnavailable
		}
		var exact, fresh bool
		e = tx.QueryRowContext(ctx, `SELECT kind='log' AND state='verified' AND sha256=$4 AND size_bytes=$5 AND storage_key=$6, storage_charge_state='uncharged' FROM functions_objects WHERE id=$1 AND project_id=$2 AND environment=$3 FOR UPDATE`, o.ID, j.ProjectID, j.Environment, a.SHA256, len(a.Content), o.StorageKey).Scan(&exact, &fresh)
		if e != nil || !exact || s.verify(ctx, tx, scope, o, fresh) != nil {
			return ErrUnavailable
		}
		var rid uuid.UUID
		e = tx.QueryRowContext(ctx, `SELECT id FROM functions_reservations WHERE project_id=$1 AND environment=$2 AND kind=$3 AND build_id IS NOT DISTINCT FROM $4::uuid AND execution_id IS NOT DISTINCT FROM $5::uuid AND settled_at IS NULL FOR UPDATE`, j.ProjectID, j.Environment, j.Kind, LogBuildID(j), j.ExecutionID).Scan(&rid)
		if e != nil {
			return ErrUnavailable
		}
		_, e = (accounting.Ledger{Reservations: reservationValidator{}}).ChargeReserved(ctx, tx, accounting.Scope{ProjectID: j.ProjectID, Environment: j.Environment}, rid, []uuid.UUID{o.ID})
		if errors.Is(e, accounting.ErrQuota) {
			return ErrQuota
		}
		if e != nil {
			return ErrUnavailable
		}
		_, e = tx.ExecContext(ctx, `INSERT INTO functions_log_chunks(project_id,environment,build_id,attempt_id,object_id,sequence,sha256,lease_id,created_at,updated_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8,clock_timestamp(),clock_timestamp())`, j.ProjectID, j.Environment, LogBuildID(j), l.ExecutionAttemptID, o.ID, a.Sequence, a.SHA256, l.LeaseID)
		return e
	})
	if e != nil {
		return Ack{}, e
	}
	return Ack{true}, nil
}

type reservationValidator struct{}

func (reservationValidator) Validate(ctx context.Context, tx *sql.Tx, r accounting.Reservation) (int64, error) {
	switch r.Kind {
	case "build":
		return (buildplane.BuildReservationValidator{}).Validate(ctx, tx, r)
	case "execution":
		return (execution.ExecutionReservationValidator{}).Validate(ctx, tx, r)
	}
	return 0, accounting.ErrUnknown
}

// No older producer may append late behind a reader's ordered cursor. Unknown
// historical closure is not silently interpreted as delivered/truncated logs.
func producerGraph(ctx context.Context, tx *sql.Tx, j workerengine.Job, l workerengine.Lease) error {
	var ok bool
	e := tx.QueryRowContext(ctx, `SELECT NOT EXISTS(SELECT 1 FROM functions_jobs newer WHERE newer.project_id=$1 AND newer.environment=$2 AND newer.kind=$3 AND newer.id!=$4 AND newer.build_id IS NOT DISTINCT FROM $5::uuid AND newer.execution_id IS NOT DISTINCT FROM $6::uuid AND (newer.created_at,newer.id)>(SELECT created_at,id FROM functions_jobs WHERE id=$4)) AND NOT EXISTS(SELECT 1 FROM functions_job_leases old JOIN functions_jobs oj ON oj.id=old.job_id WHERE oj.project_id=$1 AND oj.environment=$2 AND oj.kind=$3 AND oj.build_id IS NOT DISTINCT FROM $5::uuid AND oj.execution_id IS NOT DISTINCT FROM $6::uuid AND old.id!=$7 AND (old.logs_closed_at IS NULL OR old.logs_incomplete IS NULL OR old.state IN ('leased','running')))`, j.ProjectID, j.Environment, j.Kind, j.ID, LogBuildID(j), j.ExecutionID, l.LeaseID).Scan(&ok)
	if e != nil || !ok {
		return ErrUnavailable
	}
	return nil
}
