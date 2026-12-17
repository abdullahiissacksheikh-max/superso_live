package workerengine_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"strings"
	"superso.io/core/internal/modules/functions/deployments"
	"superso.io/core/internal/modules/functions/management"
	"testing"

	"superso.io/core/internal/modules/functions/workerengine"
)

type mutatedReadinessResolver struct{}

func (mutatedReadinessResolver) Resolve(ctx context.Context, tx *sql.Tx, p workerengine.Peer, j workerengine.Job) (workerengine.Assignment, error) {
	// This callback is a defective trusted adapter fixture, not a real worker.
	// It must not acquire authority to redefine the original signed allocation by
	// mutating a pointer exposed through its by-value Job argument.
	j.ReadinessProfile.Candidate.Resources.MemoryMiB = 512
	return (readinessAssignment{}).Resolve(ctx, tx, p, j)
}
func TestReviewReadinessResolverCannotMutatePinnedAllocation(t *testing.T) {
	f, _ := readinessSetup(t)
	ctx := context.Background()
	lease, e := f.store.Claim(ctx, f.peer, readinessRequest())
	if e != nil || lease == nil {
		t.Fatal(lease, e)
	}
	f.store.Assignments = mutatedReadinessResolver{}
	out, e := f.store.Assignment(ctx, f.peer, lease.JobID, proof(lease))
	if !errors.Is(e, workerengine.ErrUnavailable) {
		t.Fatalf("mutable resolver changed original384MiB allocation: resources=%+v config=%+v err=%v", out.PhysicalResources, out.Configuration, e)
	}
}

type mutatedReadinessQualifications struct{}

func (mutatedReadinessQualifications) Peer(context.Context, *sql.Tx, workerengine.Peer, []string) error {
	return nil
}
func (mutatedReadinessQualifications) Job(_ context.Context, _ *sql.Tx, _ workerengine.Peer, j workerengine.Job) error {
	j.ReadinessProfile.Candidate.Resources.MemoryMiB = 512
	return nil
}
func TestReviewReadinessQualifierCannotRewriteSealedAllocation(t *testing.T) {
	f, _ := readinessSetup(t)
	f.store.Qualifications = mutatedReadinessQualifications{}
	ctx := context.Background()
	lease, e := f.store.Claim(ctx, f.peer, readinessRequest())
	if e != nil || lease == nil {
		if e == nil || errors.Is(e, workerengine.ErrUnavailable) {
			return
		}
		t.Fatal(e)
	}
	out, e := f.store.Assignment(ctx, f.peer, lease.JobID, proof(lease))
	if e != nil || out.PhysicalResources == nil || out.PhysicalResources.MemoryMiB != 384 {
		t.Fatal("qualification callback corrupted sealed original", out.PhysicalResources, e)
	}
}

type readinessInjection struct{ mode string }

func (a readinessInjection) Resolve(ctx context.Context, tx *sql.Tx, p workerengine.Peer, j workerengine.Job) (workerengine.Assignment, error) {
	out, e := (readinessAssignment{}).Resolve(ctx, tx, p, j)
	if e != nil {
		return out, e
	}
	switch a.mode {
	case "secrets":
		out.Configuration.Secrets = []management.SecretBinding{{Name: "SECRET", SecretID: uuid.New(), VersionID: uuid.New()}}
	case "grants":
		out.Configuration.Grants = []management.Grant{{Service: "database"}}
	case "subject":
		s := "unexpected-subject"
		out.Context.SubjectID = &s
	case "execution":
		id := uuid.New()
		out.Context.ExecutionID = &id
	case "input":
		out.Input = json.RawMessage(`{"user":"payload"}`)
	case "physical":
		out.PhysicalResources = &deployments.Resources{MemoryMiB: 1024}
	}
	return out, nil
}
func TestReviewReadinessAssignmentsCannotLeakIdentityInputOrAuthority(t *testing.T) {
	f, _ := readinessSetup(t)
	ctx := context.Background()
	lease, e := f.store.Claim(ctx, f.peer, readinessRequest())
	if e != nil || lease == nil {
		t.Fatal(lease, e)
	}
	for _, mode := range []string{"secrets", "grants", "subject", "execution", "input"} {
		t.Run(mode, func(t *testing.T) {
			f.store.Assignments = readinessInjection{mode}
			out, e := f.store.Assignment(ctx, f.peer, lease.JobID, proof(lease))
			if !errors.Is(e, workerengine.ErrUnavailable) || out.Configuration != nil || out.PhysicalResources != nil {
				t.Fatal("readiness authority injection", out, e)
			}
		})
	}
	f.store.Assignments = readinessInjection{"physical"}
	out, e := f.store.Assignment(ctx, f.peer, lease.JobID, proof(lease))
	if e != nil || out.PhysicalResources == nil || out.PhysicalResources.MemoryMiB != 384 {
		t.Fatal("caller-supplied physical allocation trusted", out, e)
	}
	b, e := json.Marshal(out)
	if e != nil {
		t.Fatal(e)
	}
	var wire map[string]json.RawMessage
	if json.Unmarshal(b, &wire) != nil || len(wire) != 6 || wire["PhysicalResources"] != nil || wire["physical_resources"] != nil || wire["input"] != nil {
		t.Fatal("W10 extended", string(b))
	}
	var c map[string]json.RawMessage
	if json.Unmarshal(wire["context"], &c) != nil || len(c) != 4 || c["subject_id"] != nil || c["execution_id"] != nil || c["execution_attempt_id"] != nil {
		t.Fatal("probe context changed", string(wire["context"]))
	}
}
func TestReviewReadinessHistoricalSettlementIgnoresCurrentMutableConfig(t *testing.T) {
	f, d := readinessSetup(t)
	ctx := context.Background()
	lease, e := f.store.Claim(ctx, f.peer, readinessRequest())
	if e != nil || lease == nil {
		t.Fatal(lease, e)
	}
	if _, e = f.db.Exec(`UPDATE functions_deployments SET cancel_requested_at=clock_timestamp() WHERE id=$1`, d); e != nil {
		t.Fatal(e)
	}
	if _, e = f.db.Exec(`UPDATE functions_configurations SET limits='{"memory_mib":128,"cpu_millis":100,"deadline_seconds":1,"tmp_mib":1}',environment_variables='{"CHANGED":"yes"}' WHERE function_id=$1`, f.function); e != nil {
		t.Fatal(e)
	}
	f.store.Qualifications = nil
	f.store.ReadinessPolicyHash = strings.Repeat("0", 64)
	finish := failed(lease)
	finish.Kind = "readiness"
	finish.Outcome = "canceled"
	finish.ErrorCode = "CANCELED"
	ack, e := f.store.Complete(ctx, f.peer, lease.JobID, finish)
	if e != nil || !ack.Accepted {
		t.Fatal(ack, e)
	}
	var quantity int64
	if e = f.db.QueryRow(`SELECT quantity FROM functions_usage_records WHERE lease_id=$1 AND meter='memory_mib_ms'`, lease.LeaseID).Scan(&quantity); e != nil || quantity != 384*finish.DurationMS {
		t.Fatal("historical charge changed", quantity, e)
	}
}

type nilReadinessAuthorityLists struct{}

func (nilReadinessAuthorityLists) Resolve(ctx context.Context, tx *sql.Tx, p workerengine.Peer, j workerengine.Job) (workerengine.Assignment, error) {
	out, e := (readinessAssignment{}).Resolve(ctx, tx, p, j)
	if e == nil {
		out.Configuration.Secrets = nil
		out.Configuration.Grants = nil
	}
	return out, e
}
func TestReviewReadinessWireUsesEmptyAuthorityArraysOrDenies(t *testing.T) {
	f, _ := readinessSetup(t)
	ctx := context.Background()
	lease, e := f.store.Claim(ctx, f.peer, readinessRequest())
	if e != nil || lease == nil {
		t.Fatal(lease, e)
	}
	f.store.Assignments = nilReadinessAuthorityLists{}
	out, e := f.store.Assignment(ctx, f.peer, lease.JobID, proof(lease))
	if errors.Is(e, workerengine.ErrUnavailable) {
		return
	}
	if e != nil {
		t.Fatal(e)
	}
	b, _ := json.Marshal(out.Configuration)
	var c map[string]json.RawMessage
	if json.Unmarshal(b, &c) != nil || string(c["secrets"]) != "[]" || string(c["grants"]) != "[]" {
		t.Fatal("canonical Configuration requires nonnull empty arrays", string(b))
	}
}
