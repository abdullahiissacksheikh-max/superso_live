package workerengine_test

import (
	"context"
	"github.com/google/uuid"
	"strings"
	"superso.io/core/internal/modules/functions/deployments"
	"testing"
)

// Historical teardown/meter settlement must retain the original signed physical
// allocation even when today's exact retained object identity no longer admits
// any new readiness work. Native metadata/crypto only, no guest or host runner.
func TestRecoveryReadinessHistoricalCleanupSurvivesCurrentIdentityDrift(t *testing.T) {
	f, d := readinessSetup(t)
	lease, e := f.store.Claim(context.Background(), f.peer, readinessRequest())
	if e != nil || lease == nil {
		t.Fatal(e)
	}
	if _, e = f.db.Exec(`UPDATE functions_deployments SET cancel_requested_at=clock_timestamp() WHERE id=$1`, d); e != nil {
		t.Fatal(e)
	}
	if _, e = f.db.Exec(`UPDATE functions_objects SET manifest_sha256=repeat('9',64) WHERE id=(SELECT v.object_id FROM functions_versions v JOIN functions_deployments d ON d.version_id=v.id WHERE d.id=$1)`, d); e != nil {
		t.Fatal(e)
	}
	var version string
	if e = f.db.QueryRow(`SELECT version_id FROM functions_deployments WHERE id=$1`, d).Scan(&version); e != nil {
		t.Fatal(e)
	}
	tx, e := f.db.Begin()
	if e != nil {
		t.Fatal(e)
	}
	// New work is failclosed for this actual current identity; historical cleanup
	// must not call that live gate and thereby strand its admitted reservation.
	if _, e = deployments.ManifestIdentityDigest(context.Background(), tx, lease.ProjectID, lease.Environment, lease.FunctionID, uuid.MustParse(version)); e == nil {
		tx.Rollback()
		t.Fatal("fixture did not invalidate current identity")
	}
	tx.Rollback()
	if _, e = f.db.Exec(`UPDATE functions_runtimes SET status='revoked' WHERE id=$1`, f.runtime); e != nil {
		t.Fatal(e)
	}
	f.store.ReadinessPolicyHash = strings.Repeat("0", 64)
	f.store.Qualifications = nil
	finish := failed(lease)
	finish.Kind = "readiness"
	finish.Outcome = "canceled"
	finish.ErrorCode = "CANCELED"
	ack, e := f.store.Complete(context.Background(), f.peer, lease.JobID, finish)
	if e != nil || !ack.Accepted {
		t.Fatal("current identity blocked original cleanup", ack, e)
	}
	var memory int64
	if e = f.db.QueryRow(`SELECT quantity FROM functions_usage_records WHERE lease_id=$1 AND meter='memory_mib_ms'`, lease.LeaseID).Scan(&memory); e != nil || memory != 384*finish.DurationMS {
		t.Fatal("original physical allocation changed", memory, e)
	}
}
