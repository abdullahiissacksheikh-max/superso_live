package workerengine_test

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/cursor"
	"superso.io/core/internal/modules/functions/logs"
	"superso.io/core/internal/modules/functions/workerengine"
)

// SIMULATED independent log-drain qualification only. No actual acknowledgments,
// ciphertext, sandbox/flush/signing service or handler executes in these tests.
type flushFixture struct {
	flushed bool
	deny    bool
}

func (f *flushFixture) VerifyFlush(context.Context, *sql.Tx, workerengine.Peer, workerengine.Job, workerengine.Lease, workerengine.Finish) (bool, error) {
	if f.deny {
		return false, errors.New("synthetic invalid drain receipt")
	}
	return f.flushed, nil
}
func closureFixture(t *testing.T) (fixture, *workerengine.Lease) {
	t.Helper()
	f := setup(t)
	l, e := f.store.Claim(context.Background(), f.peer, request())
	if e != nil || l == nil {
		t.Fatal(e)
	}
	f.store.Metering = fixtureMetering{}
	f.store.Teardown = fixtureTeardown{}
	return f, l
}
func TestPhysicalTerminalLogClosureMatchesNativeReader(t *testing.T) {
	for _, mode := range []string{"no-proof", "proof", "reported-loss", "prior-parent-loss", "typed-nil-proof"} {
		t.Run(mode, func(t *testing.T) {
			f, l := closureFixture(t)
			finish := failed(l)
			want := true
			switch mode {
			case "proof":
				f.store.LogFinalization = &flushFixture{flushed: true}
				want = false
			case "reported-loss":
				f.store.LogFinalization = &flushFixture{flushed: true}
				finish.LogsIncomplete = true
			case "prior-parent-loss":
				f.store.LogFinalization = &flushFixture{flushed: true}
				if _, e := f.db.Exec(`UPDATE functions_builds SET logs_incomplete=true WHERE id=$1`, f.build); e != nil {
					t.Fatal(e)
				}
			case "typed-nil-proof":
				var absent *flushFixture
				f.store.LogFinalization = absent
			}
			if _, e := f.store.Complete(context.Background(), f.peer, l.JobID, finish); e != nil {
				t.Fatal(e)
			}
			var closed, leaseLoss, parentLoss bool
			if e := f.db.QueryRow(`SELECT l.logs_closed_at IS NOT NULL,l.logs_incomplete,b.logs_incomplete FROM functions_job_leases l JOIN functions_jobs j ON j.id=l.job_id JOIN functions_builds b ON b.id=j.build_id WHERE l.id=$1`, l.LeaseID).Scan(&closed, &leaseLoss, &parentLoss); e != nil || !closed || parentLoss != want || (mode != "prior-parent-loss" && leaseLoss != want) {
				t.Fatal("closure/loss flags", closed, leaseLoss, parentLoss, e)
			}
			signer, e := cursor.New(bytes.Repeat([]byte{7}, 32))
			if e != nil {
				t.Fatal(e)
			}
			page, e := (&logs.Store{DB: f.db.DB, Cursors: signer}).Build(context.Background(), logs.Principal{ProjectID: f.project, DeveloperID: f.owner}, f.function, f.build, logs.Options{})
			if e != nil || !page.Complete || page.Truncated != want || len(page.Items) != 0 {
				t.Fatalf("native empty terminal log reader %+v %v", page, e)
			}
		})
	}
}
func TestPhysicalLogClosureRequiresStopAndValidOptionalProof(t *testing.T) {
	for _, mode := range []string{"no-stop", "invalid-flush"} {
		t.Run(mode, func(t *testing.T) {
			f, l := closureFixture(t)
			if mode == "no-stop" {
				f.store.Teardown = nil
			} else {
				f.store.LogFinalization = &flushFixture{deny: true}
			}
			if _, e := f.store.Complete(context.Background(), f.peer, l.JobID, failed(l)); !errors.Is(e, workerengine.ErrUnavailable) {
				t.Fatal(e)
			}
			var unknown bool
			if e := f.db.QueryRow(`SELECT logs_closed_at IS NULL AND logs_incomplete IS NULL AND state='leased' FROM functions_job_leases WHERE id=$1`, l.LeaseID).Scan(&unknown); e != nil || !unknown {
				t.Fatal("unproven stop/drain wrote closure", e)
			}
		})
	}
}
func TestLogClosureRollsBackWithLaterPhysicalTerminalFailure(t *testing.T) {
	f, l := closureFixture(t)
	_, e := f.db.Exec(`CREATE FUNCTION fixture_log_close_before_terminal() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN IF NOT EXISTS(SELECT 1 FROM functions_job_leases WHERE id=NEW.lease_id AND logs_closed_at IS NOT NULL AND logs_incomplete IS NOT NULL) THEN RAISE EXCEPTION 'missing closure'; END IF; RAISE EXCEPTION 'fixture failure after closure'; END $$; CREATE TRIGGER fixture_log_close_before_terminal AFTER UPDATE OF state ON functions_jobs FOR EACH ROW WHEN(NEW.state='terminal') EXECUTE FUNCTION fixture_log_close_before_terminal()`)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = f.store.Complete(context.Background(), f.peer, l.JobID, failed(l)); e == nil || !strings.Contains(e.Error(), "fixture failure after closure") {
		t.Fatal("did not reach terminal boundary after closure", e)
	}
	var okay bool
	if e = f.db.QueryRow(`SELECT l.logs_closed_at IS NULL AND l.logs_incomplete IS NULL AND l.state='leased' AND j.state='leased' AND q.reserved_storage_bytes=105906176 AND NOT EXISTS(SELECT 1 FROM functions_usage_records WHERE lease_id=l.id) FROM functions_job_leases l JOIN functions_jobs j ON j.id=l.job_id JOIN functions_quotas q ON q.project_id=l.project_id WHERE l.id=$1`, l.LeaseID).Scan(&okay); e != nil || !okay {
		t.Fatal("closure escaped terminal rollback", e)
	}
}
func TestTerminalReplayDoesNotBackfillUnknownHistoricalClosure(t *testing.T) {
	f, l := closureFixture(t)
	finish := failed(l)
	if _, e := f.store.Complete(context.Background(), f.peer, l.JobID, finish); e != nil {
		t.Fatal(e)
	}
	if _, e := f.db.Exec(`UPDATE functions_job_leases SET logs_closed_at=NULL,logs_incomplete=NULL WHERE id=$1`, l.LeaseID); e != nil {
		t.Fatal(e)
	}
	if _, e := f.store.Complete(context.Background(), f.peer, l.JobID, finish); e != nil {
		t.Fatal(e)
	}
	var unknown bool
	if e := f.db.QueryRow(`SELECT logs_closed_at IS NULL AND logs_incomplete IS NULL FROM functions_job_leases WHERE id=$1`, l.LeaseID).Scan(&unknown); e != nil || !unknown {
		t.Fatal("terminal replay invented historical flush", e)
	}
}
func TestLogAuthorityDeniesClosedAndExpiredStreams(t *testing.T) {
	for _, mode := range []string{"terminal", "closed-live", "deadline"} {
		t.Run(mode, func(t *testing.T) {
			f, l := closureFixture(t)
			if mode == "terminal" {
				if _, e := f.store.Complete(context.Background(), f.peer, l.JobID, failed(l)); e != nil {
					t.Fatal(e)
				}
			}
			if mode == "closed-live" {
				if _, e := f.db.Exec(`UPDATE functions_job_leases SET logs_closed_at=clock_timestamp(),logs_incomplete=true WHERE id=$1`, l.LeaseID); e != nil {
					t.Fatal(e)
				}
			}
			if mode == "deadline" {
				if _, e := f.db.Exec(`WITH t AS(SELECT clock_timestamp()+interval '250 milliseconds' AS e) UPDATE functions_job_leases SET lease_expires_at=t.e FROM t WHERE id=$1`, l.LeaseID); e != nil {
					t.Fatal(e)
				}
				if _, e := f.db.Exec(`UPDATE functions_jobs SET lease_expires_at=(SELECT lease_expires_at FROM functions_job_leases WHERE id=$1) WHERE id=$2`, l.LeaseID, l.JobID); e != nil {
					t.Fatal(e)
				}
			}
			called := false
			e := f.store.WithLogAuthority(context.Background(), f.peer, l.JobID, proof(l), func(ctx context.Context, tx *sql.Tx, j workerengine.Job, _ workerengine.Lease) error {
				called = true
				if _, e := tx.ExecContext(ctx, `UPDATE functions_builds SET logs_incomplete=true WHERE id=$1`, j.BuildID); e != nil {
					return e
				}
				_, e := tx.ExecContext(ctx, `SELECT pg_sleep(0.35)`)
				return e
			})
			if !errors.Is(e, workerengine.ErrStale) {
				t.Fatal("closed/expired stream gained append authority", e)
			}
			if mode != "deadline" && called {
				t.Fatal("closed stream reached writer")
			}
			if mode == "deadline" {
				var loss bool
				f.db.QueryRow(`SELECT logs_incomplete FROM functions_builds WHERE id=$1`, f.build).Scan(&loss)
				if !called || loss {
					t.Fatal("deadline callback mutation was committed")
				}
			}
		})
	}
}
func TestCanceledPhysicalLogsRemainIncompleteWithoutDrainProof(t *testing.T) {
	f, l := closureFixture(t)
	finish := failed(l)
	finish.Outcome = "canceled"
	finish.ErrorCode = "CANCELED"
	if _, e := f.store.Complete(context.Background(), f.peer, l.JobID, finish); e != nil {
		t.Fatal(e)
	}
	var incomplete bool
	if e := f.db.QueryRow(`SELECT logs_closed_at IS NOT NULL AND logs_incomplete IS TRUE FROM functions_job_leases WHERE id=$1`, l.LeaseID).Scan(&incomplete); e != nil || !incomplete {
		t.Fatal("canceled report falsely claimed lossless logs", e)
	}
}

var _ = uuid.Nil
