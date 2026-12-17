package accounting

import (
	"context"
	"database/sql"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/security"
	"testing"
)

// Actual disposable SQL quota/physical-row invariants; actor/key/lease metadata
// is SYNTHETIC. These tests neither prove native authentication nor call custody,
// ReadSource, a provider, guest or runtime. Cipher settlement is a separate gate.
func authCandidateSeed(t *testing.T) (*fixture, BrokerInitiation) {
	t.Helper()
	f, b := brokerSeed(t)
	f.exec(`UPDATE functions_executions SET actor_type='application',actor_key_id=$2,subject_id=$3 WHERE id=$1`, b.ExecutionID, uuid.New(), uuid.NewString())
	b.Service = "auth"
	b.Action = security.AuthSubjectMetadataAction
	b.Resource = security.AuthSubjectMetadataResource
	b.MaxResponseBytes = security.AuthSubjectCandidateMaxBytes
	return f, b
}
func TestAuthSubjectCandidateSQLSharedReserveAndExactQuota(t *testing.T) {
	f, b := authCandidateSeed(t)
	if e := f.tx(func(ctx context.Context, tx *sql.Tx) error { return f.l.ReserveBrokerResponse(ctx, tx, b) }); e == nil {
		t.Fatal("canonical reserve/parser registered candidate")
	}
	if used, reserved := f.counters(); used != 0 || reserved != 0 {
		t.Fatal("rejected canonical call changed quota")
	}
	if e := f.tx(func(ctx context.Context, tx *sql.Tx) error {
		return f.l.ReserveAuthSubjectCandidateResponse(ctx, tx, b)
	}); e != nil {
		t.Fatal("fixed candidate reserve", e)
	}
	if used, reserved := f.counters(); used != 0 || reserved != 512 {
		t.Fatal("candidate response hold not exact", used, reserved)
	}
	if e := f.tx(func(ctx context.Context, tx *sql.Tx) error {
		return f.l.ReserveAuthSubjectCandidateResponse(ctx, tx, b)
	}); e == nil {
		t.Fatal("duplicate initiation reserved again")
	}
	if used, reserved := f.counters(); used != 0 || reserved != 512 {
		t.Fatal("duplicate leaked hold", used, reserved)
	}
}
func TestAuthSubjectCandidateSQLActorByteQuotaAndPhysicalFenceDeny(t *testing.T) {
	f, base := authCandidateSeed(t)
	for _, branch := range []string{"owner", "trigger", "null-key", "zero-key", "null-subject", "empty-subject", "zero-bytes", "large-bytes", "wrong-service", "wrong-action", "wrong-resource", "canceled", "stale-generation", "wrong-lease", "quota"} {
		t.Run(branch, func(t *testing.T) {
			b := base
			b.ID = uuid.New()
			b.OperationID = uuid.New()
			tx, e := f.db.Begin()
			if e != nil {
				t.Fatal(e)
			}
			defer tx.Rollback()
			switch branch {
			case "owner", "trigger":
				_, e = tx.Exec(`UPDATE functions_executions SET actor_type=$2 WHERE id=$1`, b.ExecutionID, branch)
			case "null-key":
				_, e = tx.Exec(`UPDATE functions_executions SET actor_key_id=NULL WHERE id=$1`, b.ExecutionID)
			case "zero-key":
				_, e = tx.Exec(`UPDATE functions_executions SET actor_key_id='00000000-0000-0000-0000-000000000000' WHERE id=$1`, b.ExecutionID)
			case "null-subject":
				_, e = tx.Exec(`UPDATE functions_executions SET subject_id=NULL WHERE id=$1`, b.ExecutionID)
			case "empty-subject":
				_, e = tx.Exec(`UPDATE functions_executions SET subject_id='' WHERE id=$1`, b.ExecutionID)
			case "zero-bytes":
				b.MaxResponseBytes = 0
			case "large-bytes":
				b.MaxResponseBytes = 513
			case "wrong-service":
				b.Service = "database"
			case "wrong-action":
				b.Action = "auth.subject.get"
			case "wrong-resource":
				b.Resource = "auth/subjects/other"
			case "canceled":
				_, e = tx.Exec(`UPDATE functions_executions SET cancel_requested_at=clock_timestamp() WHERE id=$1`, b.ExecutionID)
			case "stale-generation":
				b.Generation++
			case "wrong-lease":
				b.LeaseID = uuid.New()
			case "quota":
				_, e = tx.Exec(`UPDATE functions_quotas SET reserved_storage_bytes=max_storage_bytes-511 WHERE project_id=$1`, b.Scope.ProjectID)
			}
			if e != nil {
				t.Fatal(e)
			}
			if e = f.l.ReserveAuthSubjectCandidateResponse(context.Background(), tx, b); e == nil {
				t.Fatal("invalid candidate initiated", branch)
			}
			tx.Rollback()
			if used, reserved := f.counters(); used != 0 || reserved != 0 {
				t.Fatal("rejected candidate committed quota", branch, used, reserved)
			}
		})
	}
}
func TestAuthSubjectCandidateSQLCanonicalSixCoreStillHolds(t *testing.T) {
	f, b := brokerSeed(t)
	if e := f.tx(func(ctx context.Context, tx *sql.Tx) error { return f.l.ReserveBrokerResponse(ctx, tx, b) }); e != nil {
		t.Fatal("canonical core changed", e)
	}
	if used, reserved := f.counters(); used != 0 || reserved != b.MaxResponseBytes {
		t.Fatal("canonical hold changed", used, reserved)
	}
	if e := f.tx(func(ctx context.Context, tx *sql.Tx) error { return f.l.reserveBrokerResponse(ctx, tx, b, nil) }); e == nil {
		t.Fatal("nil parser defaulted to broader ability")
	}
}
