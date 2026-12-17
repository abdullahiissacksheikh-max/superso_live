package workerengine_test

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"github.com/google/uuid"
	"strings"
	"superso.io/core/internal/modules/functions/accounting"
	"superso.io/core/internal/modules/functions/artifact"
	"superso.io/core/internal/modules/functions/buildplane"
	"superso.io/core/internal/modules/functions/workerengine"
	"testing"
)

// Metadata proof hooks below are trusted simulations only; no artifact bytes,
// handlers, host qualification or real tenant runtime is claimed.
func chargeBuildLog(t *testing.T, f fixture, l *workerengine.Lease, size int64) uuid.UUID {
	t.Helper()
	first := uuid.Nil
	err := f.store.WithAuthority(context.Background(), f.peer, l.JobID, proof(l), func(ctx context.Context, tx *sql.Tx, j workerengine.Job, _ workerengine.Lease) error {
		ledger := accounting.Ledger{Reservations: buildplane.BuildReservationValidator{}}
		scope := accounting.Scope{ProjectID: j.ProjectID, Environment: j.Environment}
		ids := []uuid.UUID{}
		for sequence := 0; size > 0; sequence++ {
			n := size
			if n > 64<<10 {
				n = 64 << 10
			}
			size -= n
			id := uuid.New()
			if first == uuid.Nil {
				first = id
			}
			payload := bytes.Repeat([]byte{' '}, int(n))
			copy(payload, []byte("fixture-log-"+id.String()))
			sha := artifact.Digest(payload)
			if e := ledger.InsertUncharged(ctx, tx, scope, accounting.Object{ID: id, Kind: "log", SHA256: sha, StorageKey: "fixture-log-" + id.String(), SizeBytes: n, State: "verified"}); e != nil {
				return e
			}
			if _, e := tx.ExecContext(ctx, `INSERT INTO functions_log_chunks(project_id,environment,build_id,object_id,sequence,sha256,lease_id) VALUES($1,$2,$3,$4,$5,$6,$7)`, j.ProjectID, j.Environment, j.BuildID, id, sequence, sha, l.LeaseID); e != nil {
				return e
			}
			ids = append(ids, id)
		}
		var rid uuid.UUID
		if e := tx.QueryRowContext(ctx, `SELECT id FROM functions_reservations WHERE build_id=$1`, j.BuildID).Scan(&rid); e != nil {
			return e
		}
		_, e := ledger.ChargeReserved(ctx, tx, scope, rid, ids)
		return e
	})
	if err != nil {
		t.Fatal(err)
	}
	return first
}

type ledgerArtifactSuccess struct {
	size    int64
	unknown bool
	shared  *uuid.UUID
}

func (h ledgerArtifactSuccess) Commit(ctx context.Context, tx *sql.Tx, _ workerengine.Peer, j workerengine.Job, _ workerengine.Lease, f workerengine.Finish) (workerengine.SuccessAccounting, error) {
	if f.ArtifactID == nil {
		return workerengine.SuccessAccounting{}, errors.New("fixture artifact missing")
	}
	id := *f.ArtifactID
	if h.shared == nil {
		if h.unknown {
			if _, e := tx.ExecContext(ctx, `INSERT INTO functions_objects(id,project_id,environment,kind,storage_key,sha256,size_bytes,state) VALUES($1,$2,$3,'artifact',$4,repeat('a',64),$5,'verified')`, id, j.ProjectID, j.Environment, "fixture-artifact-"+id.String(), h.size); e != nil {
				return workerengine.SuccessAccounting{}, e
			}
		} else {
			if e := (accounting.Ledger{}).InsertUncharged(ctx, tx, accounting.Scope{ProjectID: j.ProjectID, Environment: j.Environment}, accounting.Object{ID: id, Kind: "artifact", SHA256: strings.Repeat("a", 64), StorageKey: "fixture-artifact-" + id.String(), SizeBytes: h.size, State: "verified"}); e != nil {
				return workerengine.SuccessAccounting{}, e
			}
		}
	}
	var version uuid.UUID
	if e := tx.QueryRowContext(ctx, `INSERT INTO functions_versions(project_id,environment,function_id,build_id,runtime_id,object_id,number,manifest) VALUES($1,$2,$3,$4,$5,$6,1,'{}') RETURNING id`, j.ProjectID, j.Environment, j.FunctionID, j.BuildID, j.RuntimeID, id).Scan(&version); e != nil {
		return workerengine.SuccessAccounting{}, e
	}
	return workerengine.SuccessAccounting{VersionID: &version, StorageObjectIDs: []uuid.UUID{id}}, nil
}
func artifactFinish(l *workerengine.Lease, id uuid.UUID) workerengine.Finish {
	f := failed(l)
	f.Outcome = "succeeded"
	f.ErrorCode = ""
	f.ArtifactID = &id
	return f
}
func TestNativeLedgerV3ChargesLogsAndArtifactOnce(t *testing.T) {
	f := setup(t)
	l, e := f.store.Claim(context.Background(), f.peer, request())
	if e != nil || l == nil {
		t.Fatal(e)
	}
	chargeBuildLog(t, f, l, 1<<20)
	f.store.Teardown = fixtureTeardown{}
	f.store.Metering = fixtureMetering{}
	f.store.Successes = ledgerArtifactSuccess{size: 100 << 20}
	id := uuid.New()
	ack, e := f.store.Complete(context.Background(), f.peer, l.JobID, artifactFinish(l, id))
	if e != nil || !ack.Accepted {
		t.Fatal(ack, e)
	}
	var valid bool
	if e = f.db.QueryRow(`SELECT q.storage_bytes=105906176 AND q.reserved_storage_bytes=0 AND r.charged_storage_bytes=105906176 AND r.settled_at IS NOT NULL AND (SELECT sum(storage_charged_bytes) FROM functions_objects WHERE project_id=q.project_id AND storage_charge_state='charged')=105906176 FROM functions_quotas q JOIN functions_reservations r ON r.project_id=q.project_id WHERE r.build_id=$1`, f.build).Scan(&valid); e != nil || !valid {
		t.Fatal("v3 exact storage not settled", e)
	}
	if ack, e = f.store.Complete(context.Background(), f.peer, l.JobID, artifactFinish(l, id)); e != nil || !ack.Accepted {
		t.Fatal("terminal replay lost", e)
	}
}
func TestLegacyNativeBudgetKeepsExactHistoricalLimitsWithoutNewClaim(t *testing.T) {
	for _, schema := range []string{"superso.functions.build-reservation/1", "superso.functions.build-reservation/2"} {
		t.Run(schema, func(t *testing.T) {
			f := setup(t)
			pinBuildReservationFixture(t, f.db, f.build, schema)
			if l, e := f.store.Claim(context.Background(), f.peer, request()); e != nil || l != nil {
				t.Fatal("legacy newly claimed", l, e)
			}
			// Direct trusted SQL accounting fixture, NOT a physical build or old-engine
			// qualification: original100MiB hold must never silently become101MiB.
			ctx := context.Background()
			tx, e := f.db.Begin()
			if e != nil {
				t.Fatal(e)
			}
			defer tx.Rollback()
			ledger := accounting.Ledger{Reservations: buildplane.BuildReservationValidator{}}
			scope := accounting.Scope{ProjectID: f.project, Environment: "development"}
			var rid uuid.UUID
			if e = tx.QueryRow(`SELECT id FROM functions_reservations WHERE build_id=$1`, f.build).Scan(&rid); e != nil {
				t.Fatal(e)
			}
			logID := uuid.New()
			if e = ledger.InsertUncharged(ctx, tx, scope, accounting.Object{ID: logID, Kind: "log", State: "verified", SHA256: strings.Repeat("c", 64), SizeBytes: 1 << 20, StorageKey: "fixture/historical/log"}); e != nil {
				t.Fatal(e)
			}
			if _, e = ledger.ChargeReserved(ctx, tx, scope, rid, []uuid.UUID{logID}); e != nil {
				t.Fatal(e)
			}
			artifactID := uuid.New()
			if e = ledger.InsertUncharged(ctx, tx, scope, accounting.Object{ID: artifactID, Kind: "artifact", State: "verified", SHA256: strings.Repeat("d", 64), SizeBytes: 100 << 20, StorageKey: "fixture/historical/artifact"}); e != nil {
				t.Fatal(e)
			}
			_, e = ledger.ChargeReserved(ctx, tx, scope, rid, []uuid.UUID{artifactID})
			if strings.HasSuffix(schema, "/1") {
				if !errors.Is(e, accounting.ErrQuota) {
					t.Fatal("historical100MiB hold enlarged", e)
				}
			} else if e != nil {
				t.Fatal("historical101MiB exact hold denied", e)
			}
		})
	}
}
func TestNativeLedgerCanceledRevokedBuildSettlesOnlyRemainingHold(t *testing.T) {
	f := setup(t)
	l, e := f.store.Claim(context.Background(), f.peer, request())
	if e != nil || l == nil {
		t.Fatal(e)
	}
	logID := chargeBuildLog(t, f, l, 1024)
	if _, e = f.db.Exec(`UPDATE functions_functions SET policy_epoch=policy_epoch+1,enabled=false,state='disabled' WHERE id=$1`, f.function); e != nil {
		t.Fatal(e)
	}
	if _, e = f.db.Exec(`UPDATE functions_runtimes SET status='revoked' WHERE id=$1`, f.runtime); e != nil {
		t.Fatal(e)
	}
	if _, e = f.db.Exec(`UPDATE functions_builds SET cancel_requested_at=clock_timestamp() WHERE id=$1`, f.build); e != nil {
		t.Fatal(e)
	}
	f.store.Metering = fixtureMetering{}
	f.store.Teardown = fixtureTeardown{}
	finish := failed(l)
	finish.Outcome = "canceled"
	finish.ErrorCode = "CANCELED"
	if ack, e := f.store.Complete(context.Background(), f.peer, l.JobID, finish); e != nil || !ack.Accepted {
		t.Fatalf("revocation blocked accounting cleanup %v", e)
	}
	var exact bool
	if e = f.db.QueryRow(`SELECT q.storage_bytes=1024 AND q.reserved_storage_bytes=0 AND r.charged_storage_bytes=1024 AND r.settled_at IS NOT NULL AND o.storage_charge_state='charged' AND o.storage_charged_bytes=1024 FROM functions_quotas q JOIN functions_reservations r ON r.project_id=q.project_id JOIN functions_objects o ON o.id=$2 WHERE r.build_id=$1`, f.build, logID).Scan(&exact); e != nil || !exact {
		t.Fatalf("canceled storage refunded lifetime usage %v", e)
	}
}
func TestNativeLedgerUnknownArtifactNeverBecomesVersionOrCharge(t *testing.T) {
	f := setup(t)
	l, e := f.store.Claim(context.Background(), f.peer, request())
	if e != nil || l == nil {
		t.Fatal(e)
	}
	f.store.Metering = fixtureMetering{}
	f.store.Teardown = fixtureTeardown{}
	f.store.Successes = ledgerArtifactSuccess{size: 2, unknown: true}
	if ack, e := f.store.Complete(context.Background(), f.peer, l.JobID, artifactFinish(l, uuid.New())); e == nil || ack.Accepted {
		t.Fatal("unknown marker adopted as zero charge")
	}
	var held bool
	if e = f.db.QueryRow(`SELECT storage_bytes=0 AND reserved_storage_bytes=105906176 AND NOT EXISTS(SELECT 1 FROM functions_versions WHERE build_id=$2) FROM functions_quotas WHERE project_id=$1`, f.project, f.build).Scan(&held); e != nil || !held {
		t.Fatalf("unknown-marker rejection leaked writes %v", e)
	}
}
