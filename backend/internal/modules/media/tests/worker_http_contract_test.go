package tests

import (
	"context"
	"encoding/json"
	"testing"

	"superso.io/core/internal/modules/media/model"
)

// This is the raw, trusted project worker contract, not an application SDK.
func TestMediaWorkerHTTPContract(t *testing.T) {
	e := getEnv(t)
	ctx := context.Background()
	a, other := newTenant(t, e), newTenant(t, e)
	host := newUser(t, e, a, "host")
	room := createLiveSession(t, e, a, host, nil)
	mustJoin(t, e, a, room.ID, host, nil)
	if _, err := e.svcs.SetConsent(ctx, room.ID, a.ProjectID, nil, nil, model.ConsentGranted, json.RawMessage("[]")); err != nil {
		t.Fatal(err)
	}
	job, err := e.svcs.CreateJob(ctx, &model.LiveProcessingJob{SessionID: room.ID, ProjectID: a.ProjectID, JobType: model.JobTypeRecordComposite, SourceRef: json.RawMessage("{}"), MaxRetries: 2})
	if err != nil {
		t.Fatal(err)
	}
	call := func(op, key, worker string, status int, want model.JobState) {
		t.Helper()
		path := sdk("/worker/jobs/%s/%s", job.ID, op)
		body := map[string]any{"worker_id": worker}
		switch op {
		case "claim":
			path = sdk("/worker/claim")
			body["job_type"] = "record_composite"
		case "finish":
			body["result_ref"] = map[string]any{"result": "fixture"}
		case "fail":
			body["error"] = "synthetic failure"
		}
		result := do(t, e, req{Method: "POST", Path: path, APIKey: key, Body: body})
		if result.Status != status {
			t.Fatalf("%s status %d, want %d", op, result.Status, status)
		}
		if status == 200 {
			var got model.LiveProcessingJob
			result.into(t, &got)
			if got.ID != job.ID || got.ProjectID != a.ProjectID || got.State != want {
				t.Fatalf("%s wrong receipt %s", op, got.State)
			}
		}
		stored, err := e.svcs.GetJob(ctx, job.ID)
		if err != nil || stored.State != want {
			t.Fatalf("%s unexpected persisted state", op)
		}
	}
	state := model.JobStatePending
	for _, step := range []struct {
		op   string
		next model.JobState
	}{
		{"claim", model.JobStateClaimed}, {"start", model.JobStateRunning}, {"fail", model.JobStatePending},
		{"claim", model.JobStateClaimed}, {"start", model.JobStateRunning}, {"finish", model.JobStateDone},
	} {
		call(step.op, a.ReadKey, "fixture", 403, state)
		call(step.op, a.WriteKey, "fixture", 403, state)
		call(step.op, other.DeleteKey, "fixture", 404, state)
		call(step.op, a.DeleteKey, "fixture", 200, step.next)
		state = step.next
	}
}
