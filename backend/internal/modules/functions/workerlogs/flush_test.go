package workerlogs

import (
	"database/sql"
	"strings"
	"testing"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/accounting"
	"superso.io/core/internal/modules/functions/workerengine"
)

func TestFlushChunksBoundedAndCanonical(t *testing.T) {
	hash := strings.Repeat("ab", 32)
	good := FlushChunk{SHA256: hash, Bytes: 64 << 10}
	if !validFlushChunks(nil) || !validFlushChunks([]FlushChunk{good}) {
		t.Fatal("valid bounded final stream")
	}
	for _, bad := range []FlushChunk{{SHA256: strings.ToUpper(hash), Bytes: 1}, {SHA256: "bad", Bytes: 1}, {SHA256: hash, Bytes: 0}, {SHA256: hash, Bytes: 1 + (64 << 10)}} {
		if validFlushChunks([]FlushChunk{bad}) {
			t.Fatal("malformed chunk accepted")
		}
	}
	if validFlushChunks(make([]FlushChunk, maxFlushChunks+1)) {
		t.Fatal("too many chunks")
	}
	stream := make([]FlushChunk, 17)
	for i := range stream {
		stream[i] = good
	}
	if !validFlushChunks(stream[:16]) || validFlushChunks(stream) {
		t.Fatal("total byte limit")
	}
}

func TestFlushRequiresOriginalScopeAndExecutionAttempt(t *testing.T) {
	execution, attempt := uuid.New(), uuid.New()
	job := workerengine.Job{ID: uuid.New(), ProjectID: uuid.New(), FunctionID: uuid.New(), ResourceID: execution, Kind: "execution", Environment: "development", ExecutionID: &execution, PolicyEpoch: 0}
	lease := workerengine.Lease{LeaseID: uuid.New(), JobID: job.ID, ProjectID: job.ProjectID, FunctionID: job.FunctionID, ResourceID: job.ResourceID, Kind: job.Kind, Environment: job.Environment, Generation: 2, ExecutionAttemptID: &attempt}
	finish := workerengine.Finish{Kind: job.Kind, Proof: workerengine.Proof{LeaseID: lease.LeaseID, Generation: lease.Generation}}
	binding := FlushBinding{JobID: job.ID, LeaseID: lease.LeaseID, WorkerID: uuid.New(), ProjectID: job.ProjectID, Environment: job.Environment, Kind: job.Kind, Generation: lease.Generation, PolicyEpoch: job.PolicyEpoch}
	if !validFlushScope(binding, job, lease, finish) {
		t.Fatal("valid settlement scope refused")
	}
	negative := binding
	negative.PolicyEpoch = -1
	if validFlushScope(negative, job, lease, finish) {
		t.Fatal("negative policy epoch accepted")
	}
	foreign := lease
	foreign.ProjectID = uuid.New()
	if validFlushScope(binding, job, foreign, finish) {
		t.Fatal("foreign project accepted")
	}
	foreign = lease
	foreign.ExecutionAttemptID = nil
	if validFlushScope(binding, job, foreign, finish) {
		t.Fatal("missing attempt accepted")
	}
	stale := finish
	stale.Generation--
	if validFlushScope(binding, job, lease, stale) {
		t.Fatal("stale completion accepted")
	}
}
func TestFlushRowMatchesOnlyExactPersistedChargeAndDigest(t *testing.T) {
	chunk := FlushChunk{SHA256: strings.Repeat("ab", 32), Bytes: 512}
	obj := accounting.Object{ID: uuid.New(), Kind: "log", State: "verified", SHA256: chunk.SHA256, SizeBytes: chunk.Bytes}
	charge := sql.NullInt64{Int64: chunk.Bytes, Valid: true}
	if !flushRowMatches(0, 0, chunk, chunk.SHA256, obj, true, false, "charged", charge) {
		t.Fatal("exact row")
	}
	if flushRowMatches(0, 1, chunk, chunk.SHA256, obj, true, false, "charged", charge) ||
		flushRowMatches(0, 0, chunk, chunk.SHA256, obj, false, false, "charged", charge) ||
		flushRowMatches(0, 0, chunk, chunk.SHA256, obj, true, true, "charged", charge) ||
		flushRowMatches(0, 0, chunk, chunk.SHA256, obj, true, false, "pending", charge) ||
		flushRowMatches(0, 0, chunk, chunk.SHA256, obj, true, false, "charged", sql.NullInt64{}) ||
		flushRowMatches(0, 0, chunk, strings.Repeat("cd", 32), obj, true, false, "charged", charge) {
		t.Fatal("mismatched row accepted")
	}
}
