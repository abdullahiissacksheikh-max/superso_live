package tests

// Regressions for access that one tenant, session or participant had to
// another's records.

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/media/model"
)

func TestJobsAndSessionResourcesStayIsolated(t *testing.T) {
	e := getEnv(t)
	ctx := context.Background()
	victim, attacker := newTenant(t, e), newTenant(t, e)
	owner, guest := newUser(t, e, victim, "Owner"), newUser(t, e, victim, "Guest")
	intruder := newUser(t, e, attacker, "Intruder")

	sess := createLiveSession(t, e, victim, owner, nil)
	ownerToken := mustJoin(t, e, victim, sess.ID, owner, nil).Token
	guestJoin := mustJoin(t, e, victim, sess.ID, guest, nil)
	other := createLiveSession(t, e, victim, owner, nil)
	theirs := createLiveSession(t, e, attacker, intruder, nil)
	serverKey, attackerServer := trustedKey(t, e, victim), trustedKey(t, e, attacker)

	if _, err := e.svcs.SetConsent(ctx, sess.ID, victim.ProjectID, nil, nil, model.ConsentGranted, json.RawMessage(`[]`)); err != nil {
		t.Fatal(err)
	}
	job, err := e.svcs.CreateJob(ctx, &model.LiveProcessingJob{SessionID: sess.ID, ProjectID: victim.ProjectID,
		JobType: model.JobTypeRecordComposite, SourceRef: json.RawMessage(`{}`), MaxRetries: 3})
	if err != nil {
		t.Fatal(err)
	}
	status := func(want int, rq req) {
		t.Helper()
		if r := do(t, e, rq); r.Status != want {
			t.Errorf("%s %s: %d, want %d (%s)", rq.Method, rq.Path, r.Status, want, r.Raw)
		}
	}
	pending := func() {
		t.Helper()
		j, err := e.svcs.GetJob(ctx, job.ID)
		if err != nil || j.State != model.JobStatePending {
			t.Fatalf("job changed: %v %v", j, err)
		}
	}

	// Another tenant cannot reach the job through its own session or workers.
	mine := sdk("/sessions/%s/jobs/%s", theirs.ID, job.ID)
	status(404, req{Method: "GET", Path: mine, APIKey: attacker.ReadKey})
	status(404, req{Method: "POST", Path: mine + "/cancel", APIKey: attackerServer})
	status(404, req{Method: "DELETE", Path: mine, APIKey: attacker.DeleteKey})
	for _, jobType := range []string{"record_composite"} {
		r := do(t, e, req{Method: "POST", Path: sdk("/worker/claim"), APIKey: attacker.DeleteKey,
			Body: map[string]any{"job_type": jobType, "worker_id": "thief"}})
		if r.Status == 200 {
			var claimed model.LiveProcessingJob
			r.into(t, &claimed)
			if claimed.ProjectID != attacker.ProjectID {
				t.Fatalf("claimed another tenant's job: %s", r.Raw)
			}
		}
	}
	for _, step := range []string{"start", "finish", "fail"} {
		status(404, req{Method: "POST", Path: sdk("/worker/jobs/%s/%s", job.ID, step), APIKey: attacker.DeleteKey,
			Body: map[string]any{"worker_id": "thief", "result_ref": map[string]any{"output_ref": "https://evil.example/x"}}})
	}
	// Another session of the same project cannot either.
	status(404, req{Method: "GET", Path: sdk("/sessions/%s/jobs/%s", other.ID, job.ID), APIKey: victim.ReadKey})
	pending()

	// A client key with no participant cannot create or cancel jobs.
	jobs := sdk("/sessions/%s/jobs", sess.ID)
	status(403, req{Method: "POST", Path: jobs, APIKey: victim.WriteKey, Body: map[string]any{"job_type": "record_composite"}})
	status(403, req{Method: "POST", Path: jobs + "/" + job.ID.String() + "/cancel", APIKey: victim.WriteKey})
	status(403, req{Method: "POST", Path: jobs, APIKey: victim.WriteKey, Bearer: guest.Token, Body: map[string]any{"job_type": "record_composite"}})
	status(400, req{Method: "POST", Path: jobs, APIKey: serverKey, Body: map[string]any{"job_type": "thumbnail"}})
	pending()

	// Consent is personal.
	consent := sdk("/sessions/%s/consent", sess.ID)
	grant := func(extra map[string]any) map[string]any {
		body := map[string]any{"consent_state": "granted"}
		for k, v := range extra {
			body[k] = v
		}
		return body
	}
	ownerParticipant := do(t, e, req{Method: "GET", Path: sdk("/sessions/%s/participants", sess.ID), APIKey: serverKey})
	var people struct {
		Items []struct {
			ID     uuid.UUID  `json:"id"`
			UserID *uuid.UUID `json:"user_id"`
		} `json:"items"`
	}
	ownerParticipant.into(t, &people)
	var ownerID uuid.UUID
	for _, p := range people.Items {
		if p.UserID != nil && *p.UserID == owner.ID {
			ownerID = p.ID
		}
	}
	if ownerID == uuid.Nil {
		t.Fatalf("owner participant not found: %s", ownerParticipant.Raw)
	}
	status(403, req{Method: "PUT", Path: consent, APIKey: victim.WriteKey, Body: grant(map[string]any{"participant_id": ownerID})})
	status(403, req{Method: "PUT", Path: consent, APIKey: victim.WriteKey, Bearer: guest.Token, Body: grant(map[string]any{"participant_id": ownerID})})
	status(403, req{Method: "PUT", Path: consent, APIKey: victim.WriteKey, Bearer: guest.Token, Body: grant(map[string]any{"user_id": owner.ID})})
	status(403, req{Method: "GET", Path: consent + "?participant_id=" + ownerID.String(), APIKey: victim.ReadKey, Bearer: guest.Token})
	status(200, req{Method: "PUT", Path: consent, APIKey: victim.WriteKey, Bearer: guest.Token, Body: grant(nil)})
	status(200, req{Method: "GET", Path: consent, APIKey: victim.ReadKey, PToken: guestJoin.Token})

	// A host of one session cannot touch another session's sources or legs.
	create := func(path string, body map[string]any) string {
		r := do(t, e, req{Method: "POST", Path: path, APIKey: victim.WriteKey, Bearer: owner.Token, PToken: ownerToken, Body: body})
		var out struct {
			ID string `json:"id"`
		}
		if r.Status != 201 {
			t.Fatalf("create %s: %d %s", path, r.Status, r.Raw)
		}
		r.into(t, &out)
		return out.ID
	}
	source := create(sdk("/sessions/%s/rtmp-sources", sess.ID), map[string]any{"name": "obs"})
	leg := create(sdk("/sessions/%s/sip/dial", sess.ID), map[string]any{"phone_number": "+254711000001", "provider": "internal"})
	guestHosted := createLiveSession(t, e, victim, guest, nil)
	mustJoin(t, e, victim, guestHosted.ID, guest, nil)
	asGuest := func(method, path string) req {
		return req{Method: method, Path: path, APIKey: victim.WriteKey, Bearer: guest.Token}
	}
	status(404, asGuest("POST", sdk("/sessions/%s/rtmp-sources/%s/regenerate-key", guestHosted.ID, source)))
	status(404, asGuest("DELETE", sdk("/sessions/%s/rtmp-sources/%s", guestHosted.ID, source)))
	status(404, asGuest("DELETE", sdk("/sessions/%s/sip/legs/%s", guestHosted.ID, leg)))
	status(403, req{Method: "GET", Path: sdk("/sessions/%s/sip/legs", sess.ID), APIKey: victim.ReadKey, Bearer: guest.Token})

	// Shared media nodes are not managed by ordinary developers.
	status(403, req{Method: "POST", Path: adm(victim, "/nodes/embedded-0/drain"), Bearer: victim.AdminJWT})
	status(403, req{Method: "GET", Path: adm(victim, "/nodes"), Bearer: victim.AdminJWT})

	// Carrier calls need the operator's opt-in and, in sandbox mode, the sandbox account.
	t.Setenv("AFRICAS_TALKING_API_KEY", "not-a-real-key")
	t.Setenv("AFRICAS_TALKING_USERNAME", "live-account")
	t.Setenv("AFRICAS_TALKING_SANDBOX", "true")
	for _, allowed := range []string{"", victim.ProjectID.String()} {
		t.Setenv("MEDIA_SIP_CARRIER_PROJECTS", allowed)
		status(403, req{Method: "POST", Path: sdk("/sessions/%s/sip/dial", sess.ID), APIKey: victim.WriteKey,
			Bearer: owner.Token, PToken: ownerToken, Body: map[string]any{"phone_number": "+254711000001", "provider": "africastalking"}})
	}
	// Hanging up does not end a carrier call, so past calls still count against
	// the hourly limit. Legs are seeded: nothing is dialled.
	t.Setenv("AFRICAS_TALKING_SANDBOX", "false")
	// Live calls must fail before quota evaluation, including implicit selection.
	for _, body := range []map[string]any{
		{"phone_number": "+254711000001", "provider": "africastalking"},
		{"phone_number": "+254711000001"},
	} {
		status(403, req{Method: "POST", Path: sdk("/sessions/%s/sip/dial", sess.ID), APIKey: victim.WriteKey,
			Bearer: owner.Token, PToken: ownerToken, Body: body})
	}
	// Only an eligible synthetic sandbox account reaches the quota gate.
	t.Setenv("AFRICAS_TALKING_USERNAME", "sandbox")
	t.Setenv("AFRICAS_TALKING_SANDBOX", "true")
	for range 5 {
		mustExec(t, e, `INSERT INTO live_sip_legs (session_id, project_id, direction, phone_number, state, carrier_provider)
			VALUES ($1,$2,'outbound','+254711000001','ended','africastalking')`, sess.ID, victim.ProjectID)
	}
	status(409, req{Method: "POST", Path: sdk("/sessions/%s/sip/dial", sess.ID), APIKey: victim.WriteKey,
		Bearer: owner.Token, PToken: ownerToken, Body: map[string]any{"phone_number": "+254711000001", "provider": "africastalking"}})
	// Leaving the provider out resolves to the carrier and meets the same limit.
	status(409, req{Method: "POST", Path: sdk("/sessions/%s/sip/dial", sess.ID), APIKey: victim.WriteKey,
		Bearer: owner.Token, PToken: ownerToken, Body: map[string]any{"phone_number": "+254711000001"}})

	// AI results are for the people running the session, and job sources are not
	// shown to other readers.
	aiJobs := sdk("/sessions/%s/ai-jobs", sess.ID)
	status(403, req{Method: "GET", Path: aiJobs, APIKey: victim.ReadKey})
	status(403, req{Method: "GET", Path: aiJobs, APIKey: victim.ReadKey, Bearer: guest.Token})
	status(200, req{Method: "GET", Path: aiJobs, APIKey: victim.ReadKey, Bearer: owner.Token})
	status(200, req{Method: "GET", Path: aiJobs, APIKey: serverKey})
	sourced, err := e.svcs.CreateJob(ctx, &model.LiveProcessingJob{SessionID: sess.ID, ProjectID: victim.ProjectID,
		JobType: model.JobTypeTranscode, SourceRef: json.RawMessage(`{"type":"local_file","path":"/operator/secret.mp4"}`)})
	if err != nil {
		t.Fatal(err)
	}
	for key, shown := range map[string]bool{victim.ReadKey: false, serverKey: true} {
		for _, path := range []string{sdk("/sessions/%s/jobs", sess.ID), sdk("/sessions/%s/jobs/%s", sess.ID, sourced.ID)} {
			r := do(t, e, req{Method: "GET", Path: path, APIKey: key})
			if r.Status != 200 || strings.Contains(r.Raw, "secret.mp4") != shown {
				t.Errorf("%s shown=%v: %d %s", path, shown, r.Status, r.Raw)
			}
		}
	}
	if _, err := e.svcs.CancelJob(ctx, sourced.ID, sess.ID, victim.ProjectID); err != nil {
		t.Fatal(err)
	}
}
