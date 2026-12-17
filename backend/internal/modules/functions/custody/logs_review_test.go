package custody

import (
	"context"
	"errors"
	"testing"
)

func TestReviewCipherLogReadRejectsPhysicalLeaseKindMismatch(t *testing.T) {
	f, s, write, read := logFixture(t)
	obj := publishChargedLog(t, f, s, write, []byte("trusted physical ancestry fixture"))
	// Observer008 protects installed physical ancestry before the reader can
	// encounter a rewritten kind. Assert the stronger early denial and no drift.
	var before, after string
	if e := s.DB.QueryRow(`SELECT to_jsonb(l)::text FROM functions_job_leases l WHERE id=$1`, read.LeaseID).Scan(&before); e != nil {
		t.Fatal(e)
	}
	_, mutation := s.DB.Exec(`UPDATE functions_job_leases SET kind='readiness' WHERE id=$1`, read.LeaseID)
	var state interface{ SQLState() string }
	if !errors.As(mutation, &state) || state.SQLState() != "23514" {
		t.Fatal("physical kind mutation was not rejected by native immutability", mutation)
	}
	if e := s.DB.QueryRow(`SELECT to_jsonb(l)::text FROM functions_job_leases l WHERE id=$1`, read.LeaseID).Scan(&after); e != nil || before != after {
		t.Fatal("rejected physical kind mutation changed installed metadata", e)
	}
	tx, e := s.DB.BeginTx(context.Background(), nil)
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback()
	forged := read
	forged.Kind = "deployment"
	if raw, e := s.Read(context.Background(), tx, forged, obj); e == nil {
		clear(raw)
		t.Fatal("build log decrypted through a forged readiness resource kind")
	}
	if raw, e := s.Read(context.Background(), tx, read, obj); e != nil {
		clear(raw)
		t.Fatal("early mutation denial damaged the original build log", e)
	} else {
		clear(raw)
	}
}
