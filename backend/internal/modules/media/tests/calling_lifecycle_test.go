package tests

// AT-10 and F12 security tests: calling lifecycle edge-cases and F12 access control.
// AT-10: "One acceptance winner per recipient, correct durable outcomes, dismissed
//         losing rings and no join from expired invitation. Other group recipients
//         keep independent states."

import (
	"context"
	"testing"

	"github.com/google/uuid"
)

// TestCallGroupInviteIndependentStates (AT-10): when a call session is created
// with two invite_subjects, their invitations are independent — one accepting
// does NOT affect the other's ability to decide.
func TestCallGroupInviteIndependentStates(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	caller := newUser(t, e, a, "Caller")
	callee1 := newUser(t, e, a, "Callee1")
	callee2 := newUser(t, e, a, "Callee2")

	// Create call session with two invitees.
	r := do(t, e, req{
		Method: "POST", Path: sdk("/sessions"),
		APIKey: a.WriteKey, Bearer: caller.Token,
		Body: map[string]any{
			"title":           "Group Call",
			"session_mode":    "call",
			"invite_subjects": []string{callee1.ID.String(), callee2.ID.String()},
		},
	})
	expect(t, r, 201, "")
	var sess sessionDTO
	r.into(t, &sess)

	// Start the session.
	r = do(t, e, req{
		Method: "POST", Path: sdk("/sessions/%s/start", sess.ID),
		APIKey: a.WriteKey, Bearer: caller.Token,
	})
	expect(t, r, 200, "")

	mustJoin(t, e, a, sess.ID, caller, nil)
	jc1 := mustJoin(t, e, a, sess.ID, callee1, nil)
	jc2 := mustJoin(t, e, a, sess.ID, callee2, nil)

	// Callee1 accepts.
	r = do(t, e, req{
		Method: "POST",
		Path:   sdk("/sessions/%s/participants/%s/accept-call", sess.ID, jc1.Participant.ID),
		APIKey: a.WriteKey, PToken: jc1.Token,
	})
	expect(t, r, 200, "")

	// Callee2 can still decline independently.
	r = do(t, e, req{
		Method: "POST",
		Path:   sdk("/sessions/%s/participants/%s/decline-call", sess.ID, jc2.Participant.ID),
		APIKey: a.WriteKey, PToken: jc2.Token,
	})
	expect(t, r, 200, "")

	// Callee1 cannot accept again (terminal state).
	r = do(t, e, req{
		Method: "POST",
		Path:   sdk("/sessions/%s/participants/%s/accept-call", sess.ID, jc1.Participant.ID),
		APIKey: a.WriteKey, PToken: jc1.Token,
	})
	expect(t, r, 409, "MEDIA_INVALID_STATE")

	// Callee2 cannot accept after declining (terminal state).
	r = do(t, e, req{
		Method: "POST",
		Path:   sdk("/sessions/%s/participants/%s/accept-call", sess.ID, jc2.Participant.ID),
		APIKey: a.WriteKey, PToken: jc2.Token,
	})
	expect(t, r, 409, "MEDIA_INVALID_STATE")
}

// TestCallDeclineIsTerminal (AT-10): a declined invitation cannot be re-accepted.
func TestCallDeclineIsTerminal(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	caller := newUser(t, e, a, "Caller")
	callee := newUser(t, e, a, "Callee")

	r := do(t, e, req{
		Method: "POST", Path: sdk("/sessions"),
		APIKey: a.WriteKey, Bearer: caller.Token,
		Body: map[string]any{
			"title":           "Call",
			"session_mode":    "call",
			"invite_subjects": []string{callee.ID.String()},
		},
	})
	expect(t, r, 201, "")
	var sess sessionDTO
	r.into(t, &sess)
	r = do(t, e, req{Method: "POST", Path: sdk("/sessions/%s/start", sess.ID), APIKey: a.WriteKey, Bearer: caller.Token})
	expect(t, r, 200, "")

	mustJoin(t, e, a, sess.ID, caller, nil)
	jcallee := mustJoin(t, e, a, sess.ID, callee, nil)

	// First: decline.
	r = do(t, e, req{
		Method: "POST",
		Path:   sdk("/sessions/%s/participants/%s/decline-call", sess.ID, jcallee.Participant.ID),
		APIKey: a.WriteKey, PToken: jcallee.Token,
	})
	expect(t, r, 200, "")

	// Now: accept must fail — terminal state.
	r = do(t, e, req{
		Method: "POST",
		Path:   sdk("/sessions/%s/participants/%s/accept-call", sess.ID, jcallee.Participant.ID),
		APIKey: a.WriteKey, PToken: jcallee.Token,
	})
	expect(t, r, 409, "MEDIA_INVALID_STATE")
}

// TestCallCancelledOnSessionEnd (AT-10): when the caller ends the session, any
// pending invites transition to cancelled.
func TestCallCancelledOnSessionEnd(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	caller := newUser(t, e, a, "Caller")
	callee := newUser(t, e, a, "Callee")

	r := do(t, e, req{
		Method: "POST", Path: sdk("/sessions"),
		APIKey: a.WriteKey, Bearer: caller.Token,
		Body: map[string]any{
			"title":           "Call",
			"session_mode":    "call",
			"invite_subjects": []string{callee.ID.String()},
		},
	})
	expect(t, r, 201, "")
	var sess sessionDTO
	r.into(t, &sess)
	r = do(t, e, req{Method: "POST", Path: sdk("/sessions/%s/start", sess.ID), APIKey: a.WriteKey, Bearer: caller.Token})
	expect(t, r, 200, "")

	mustJoin(t, e, a, sess.ID, caller, nil)
	jcallee := mustJoin(t, e, a, sess.ID, callee, nil)

	// End the session before callee responds.
	r = do(t, e, req{
		Method: "POST", Path: sdk("/sessions/%s/end", sess.ID),
		APIKey: a.WriteKey, Bearer: caller.Token,
	})
	expect(t, r, 200, "")

	// Accept must now fail — invite is cancelled; session is ended.
	r = do(t, e, req{
		Method: "POST",
		Path:   sdk("/sessions/%s/participants/%s/accept-call", sess.ID, jcallee.Participant.ID),
		APIKey: a.WriteKey, PToken: jcallee.Token,
	})
	if r.Status != 409 && r.Status != 403 {
		t.Fatalf("accept after session end: expected 409 or 403, got %d: %s", r.Status, r.Raw)
	}
}

// TestRtmpSourceHostOnly (F12-RTMP security): only the host can create, regenerate,
// or delete RTMP sources; a non-host participant must be rejected.
func TestRtmpSourceHostOnly(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	host := newUser(t, e, a, "Host")
	guest := newUser(t, e, a, "Guest")

	s := createLiveSession(t, e, a, host, nil)
	mustJoin(t, e, a, s.ID, host, nil)
	jg := mustJoin(t, e, a, s.ID, guest, nil)

	// Non-host cannot create an RTMP source.
	r := do(t, e, req{
		Method: "POST", Path: sdk("/sessions/%s/rtmp-sources", s.ID),
		APIKey: a.WriteKey, Bearer: guest.Token,
		Body: map[string]any{"name": "test-src"},
	})
	if r.Status != 403 {
		t.Errorf("non-host create rtmp: expected 403, got %d: %s", r.Status, r.Raw)
	}

	// Host creates one (should succeed).
	rCreate := do(t, e, req{
		Method: "POST", Path: sdk("/sessions/%s/rtmp-sources", s.ID),
		APIKey: a.WriteKey, Bearer: host.Token,
		Body: map[string]any{"name": "host-src"},
	})
	expect(t, rCreate, 201, "")
	var src map[string]any
	rCreate.into(t, &src)
	srcID, _ := src["id"].(string)

	// Non-host cannot regenerate the key.
	r = do(t, e, req{
		Method: "POST", Path: sdk("/sessions/%s/rtmp-sources/%s/regenerate-key", s.ID, srcID),
		APIKey: a.WriteKey, Bearer: guest.Token,
	})
	if r.Status != 403 {
		t.Errorf("non-host regenerate key: expected 403, got %d: %s", r.Status, r.Raw)
	}

	// Non-host cannot delete the source.
	r = do(t, e, req{
		Method: "DELETE", Path: sdk("/sessions/%s/rtmp-sources/%s", s.ID, srcID),
		APIKey: a.WriteKey, Bearer: guest.Token,
	})
	if r.Status != 403 {
		t.Errorf("non-host delete rtmp: expected 403, got %d: %s", r.Status, r.Raw)
	}

	// But read (list) is allowed for a non-host (read-key scope).
	r = do(t, e, req{
		Method: "GET", Path: sdk("/sessions/%s/rtmp-sources", s.ID),
		APIKey: a.ReadKey,
	})
	expect(t, r, 200, "")
	_ = jg
}

// TestAIJobHostOnly (F12-AI security): only the host can create or cancel AI jobs;
// a non-host participant must be rejected.
func TestAIJobHostOnly(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	host := newUser(t, e, a, "Host")
	guest := newUser(t, e, a, "Guest")

	s := createLiveSession(t, e, a, host, nil)
	mustJoin(t, e, a, s.ID, host, nil)
	mustJoin(t, e, a, s.ID, guest, nil)

	// Non-host cannot request an AI job.
	r := do(t, e, req{
		Method: "POST", Path: sdk("/sessions/%s/ai-jobs", s.ID),
		APIKey: a.WriteKey, Bearer: guest.Token,
		Body: map[string]any{"purpose": "summary"},
	})
	if r.Status != 403 {
		t.Errorf("non-host create AI job: expected 403, got %d: %s", r.Status, r.Raw)
	}

	// Host creates one.
	rCreate := do(t, e, req{
		Method: "POST", Path: sdk("/sessions/%s/ai-jobs", s.ID),
		APIKey: a.WriteKey, Bearer: host.Token,
		Body: map[string]any{"purpose": "summary"},
	})
	expect(t, rCreate, 201, "")
	var job map[string]any
	rCreate.into(t, &job)
	jobID, _ := job["id"].(string)

	// Non-host cannot cancel.
	r = do(t, e, req{
		Method: "DELETE", Path: sdk("/sessions/%s/ai-jobs/%s", s.ID, jobID),
		APIKey: a.WriteKey, Bearer: guest.Token,
	})
	if r.Status != 403 {
		t.Errorf("non-host cancel AI job: expected 403, got %d: %s", r.Status, r.Raw)
	}

	// Invalid purpose must be rejected with 422.
	r = do(t, e, req{
		Method: "POST", Path: sdk("/sessions/%s/ai-jobs", s.ID),
		APIKey: a.WriteKey, Bearer: host.Token,
		Body: map[string]any{"purpose": "hallucination"},
	})
	if r.Status != 422 && r.Status != 400 {
		t.Errorf("invalid AI purpose: expected 422 or 400, got %d: %s", r.Status, r.Raw)
	}
}

// TestSipDialOutHostOnly (F12-SIP security): only the host can dial SIP;
// a non-host participant must be rejected.
func TestSipDialOutHostOnly(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	host := newUser(t, e, a, "Host")
	guest := newUser(t, e, a, "Guest")

	s := createLiveSession(t, e, a, host, nil)
	mustJoin(t, e, a, s.ID, host, nil)
	mustJoin(t, e, a, s.ID, guest, nil)

	// Non-host cannot dial.
	r := do(t, e, req{
		Method: "POST", Path: sdk("/sessions/%s/sip/dial", s.ID),
		APIKey: a.WriteKey, Bearer: guest.Token,
		Body: map[string]any{"phone_number": "+12125551234"},
	})
	if r.Status != 403 {
		t.Errorf("non-host dial SIP: expected 403, got %d: %s", r.Status, r.Raw)
	}

	// Host dials — should succeed.
	rDial := do(t, e, req{
		Method: "POST", Path: sdk("/sessions/%s/sip/dial", s.ID),
		APIKey: a.WriteKey, Bearer: host.Token,
		Body: map[string]any{"phone_number": "+12125551234"},
	})
	expect(t, rDial, 201, "")
	var leg map[string]any
	rDial.into(t, &leg)
	legID, _ := leg["id"].(string)

	// Non-host cannot hang up.
	r = do(t, e, req{
		Method: "DELETE", Path: sdk("/sessions/%s/sip/legs/%s", s.ID, legID),
		APIKey: a.WriteKey, Bearer: guest.Token,
	})
	if r.Status != 403 {
		t.Errorf("non-host hangup SIP: expected 403, got %d: %s", r.Status, r.Raw)
	}
}

// TestF12CrossTenantIsolation (AT-02/F12): tenant B cannot read or modify
// tenant A's RTMP sources, AI jobs, or SIP legs.
func TestF12CrossTenantIsolation(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	b := newTenant(t, e)
	hostA := newUser(t, e, a, "HostA")
	hostB := newUser(t, e, b, "HostB")

	sA := createLiveSession(t, e, a, hostA, nil)
	mustJoin(t, e, a, sA.ID, hostA, nil)

	// Tenant A creates an RTMP source.
	rSrc := do(t, e, req{
		Method: "POST", Path: sdk("/sessions/%s/rtmp-sources", sA.ID),
		APIKey: a.WriteKey, Bearer: hostA.Token,
		Body: map[string]any{"name": "src"},
	})
	expect(t, rSrc, 201, "")
	var src map[string]any
	rSrc.into(t, &src)
	srcID, _ := src["id"].(string)

	// Tenant A creates an AI job.
	rJob := do(t, e, req{
		Method: "POST", Path: sdk("/sessions/%s/ai-jobs", sA.ID),
		APIKey: a.WriteKey, Bearer: hostA.Token,
		Body: map[string]any{"purpose": "summary"},
	})
	expect(t, rJob, 201, "")

	// Tenant B using their write key against Tenant A's session must get 403/404.
	r := do(t, e, req{
		Method: "GET", Path: sdk("/sessions/%s/rtmp-sources", sA.ID),
		APIKey: b.ReadKey,
	})
	if r.Status != 403 && r.Status != 404 {
		t.Errorf("cross-tenant RTMP list: expected 403 or 404, got %d: %s", r.Status, r.Raw)
	}

	r = do(t, e, req{
		Method: "DELETE", Path: sdk("/sessions/%s/rtmp-sources/%s", sA.ID, srcID),
		APIKey: b.WriteKey, Bearer: hostB.Token,
	})
	if r.Status != 403 && r.Status != 404 {
		t.Errorf("cross-tenant RTMP delete: expected 403 or 404, got %d: %s", r.Status, r.Raw)
	}

	r = do(t, e, req{
		Method: "GET", Path: sdk("/sessions/%s/ai-jobs", sA.ID),
		APIKey: b.ReadKey,
	})
	if r.Status != 403 && r.Status != 404 {
		t.Errorf("cross-tenant AI list: expected 403 or 404, got %d: %s", r.Status, r.Raw)
	}

	r = do(t, e, req{
		Method: "POST", Path: sdk("/sessions/%s/sip/dial", sA.ID),
		APIKey: b.WriteKey, Bearer: hostB.Token,
		Body: map[string]any{"phone_number": "+12125551234"},
	})
	if r.Status != 403 && r.Status != 404 {
		t.Errorf("cross-tenant SIP dial: expected 403 or 404, got %d: %s", r.Status, r.Raw)
	}
}

// TestRtmpWebhookPlainKey (F12-RTMP integration): the internal webhook accepts
// both a pre-hashed key_hash and a plain_key, with the backend performing the
// SHA-256 hash. This covers the mediamtx runOnPublish integration path where
// the ingest server forwards the raw stream key from the RTMP URL path.
func TestRtmpWebhookPlainKey(t *testing.T) {
	const testWebhookSecret = "rtmp-test-webhook-secret-integration"
	t.Setenv("MEDIA_RTMP_WEBHOOK_SECRET", testWebhookSecret)

	e := getEnv(t)
	a := newTenant(t, e)
	host := newUser(t, e, a, "Host")

	s := createLiveSession(t, e, a, host, nil)
	mustJoin(t, e, a, s.ID, host, nil)

	// Create RTMP source, capture the plain stream key (returned once on creation).
	rCreate := do(t, e, req{
		Method: "POST", Path: sdk("/sessions/%s/rtmp-sources", s.ID),
		APIKey: a.WriteKey, Bearer: host.Token,
		Body: map[string]any{"name": "mediamtx-test"},
	})
	expect(t, rCreate, 201, "")
	var src map[string]any
	rCreate.into(t, &src)
	plainKey, _ := src["stream_key"].(string)
	if plainKey == "" {
		t.Fatal("stream_key not returned on create")
	}

	// 1. Secret env var IS set, but no header sent → 401 (no-match).
	r := do(t, e, req{
		Method: "POST", Path: "/internal/rtmp/webhook",
		Body: map[string]any{"plain_key": plainKey, "event": "publish"},
	})
	if r.Status != 401 {
		t.Errorf("no header with secret set: expected 401, got %d", r.Status)
	}

	// 2. Wrong secret → 401.
	r = do(t, e, req{
		Method: "POST", Path: "/internal/rtmp/webhook",
		Headers: map[string]string{"X-Rtmp-Secret": "wrong"},
		Body:    map[string]any{"plain_key": plainKey, "event": "publish"},
	})
	if r.Status != 401 {
		t.Errorf("wrong secret: expected 401, got %d", r.Status)
	}

	// 3. Correct secret + plain_key → state becomes live.
	r = do(t, e, req{
		Method: "POST", Path: "/internal/rtmp/webhook",
		Headers: map[string]string{"X-Rtmp-Secret": testWebhookSecret},
		Body:    map[string]any{"plain_key": plainKey, "event": "publish"},
	})
	expect(t, r, 200, "")

	// 4. Verify state is live via list endpoint.
	// ListRtmpSources returns a JSON array directly as `data`.
	rList := do(t, e, req{Method: "GET", Path: sdk("/sessions/%s/rtmp-sources", s.ID), APIKey: a.ReadKey})
	expect(t, rList, 200, "")
	var sources []map[string]any
	rList.into(t, &sources)
	if len(sources) == 0 {
		t.Fatal("no sources returned")
	}
	if state, _ := sources[0]["state"].(string); state != "live" {
		t.Errorf("expected state=live after publish, got %q", state)
	}

	// 5. publish_done → state becomes ended.
	r = do(t, e, req{
		Method: "POST", Path: "/internal/rtmp/webhook",
		Headers: map[string]string{"X-Rtmp-Secret": testWebhookSecret},
		Body:    map[string]any{"plain_key": plainKey, "event": "publish_done"},
	})
	expect(t, r, 200, "")

	rList = do(t, e, req{Method: "GET", Path: sdk("/sessions/%s/rtmp-sources", s.ID), APIKey: a.ReadKey})
	rList.into(t, &sources)
	if len(sources) == 0 {
		t.Fatal("no sources returned")
	}
	if state, _ := sources[0]["state"].(string); state != "ended" {
		t.Errorf("expected state=ended after publish_done, got %q", state)
	}
}

// TestSipWebhookLifecycle (F12-SIP integration): the internal SIP webhook
// drives the leg state machine through ringing → connected → ended.
func TestSipWebhookLifecycle(t *testing.T) {
	const testWebhookSecret = "sip-test-webhook-secret-integration"
	t.Setenv("MEDIA_SIP_WEBHOOK_SECRET", testWebhookSecret)

	e := getEnv(t)
	a := newTenant(t, e)
	host := newUser(t, e, a, "Host")

	s := createLiveSession(t, e, a, host, nil)
	mustJoin(t, e, a, s.ID, host, nil)

	// Create a SIP dial-out leg.
	rDial := do(t, e, req{
		Method: "POST", Path: sdk("/sessions/%s/sip/dial", s.ID),
		APIKey: a.WriteKey, Bearer: host.Token,
		Body: map[string]any{
			"phone_number": "+12125551234",
			"provider":     "internal",
		},
	})
	expect(t, rDial, 201, "")
	var leg map[string]any
	rDial.into(t, &leg)
	legID, _ := leg["id"].(string)
	if legID == "" {
		t.Fatal("leg id not returned")
	}
	if state, _ := leg["state"].(string); state != "dialing" {
		t.Errorf("initial state: expected dialing, got %q", state)
	}

	// 1. Wrong secret → 401.
	r := do(t, e, req{
		Method: "POST", Path: "/internal/sip/webhook",
		Headers: map[string]string{"X-Sip-Secret": "wrong"},
		Body:    map[string]any{"leg_id": legID, "event": "ringing"},
	})
	if r.Status != 401 {
		t.Errorf("wrong secret: expected 401, got %d", r.Status)
	}

	// 2. ringing event.
	r = do(t, e, req{
		Method: "POST", Path: "/internal/sip/webhook",
		Headers: map[string]string{"X-Sip-Secret": testWebhookSecret},
		Body:    map[string]any{"leg_id": legID, "event": "ringing"},
	})
	expect(t, r, 200, "")

	// 3. connected event.
	r = do(t, e, req{
		Method: "POST", Path: "/internal/sip/webhook",
		Headers: map[string]string{"X-Sip-Secret": testWebhookSecret},
		Body:    map[string]any{"leg_id": legID, "event": "connected", "carrier_ref": "call-abc-123"},
	})
	expect(t, r, 200, "")

	// Verify connected state via list.
	var legs []map[string]any
	rList := do(t, e, req{Method: "GET", Path: sdk("/sessions/%s/sip/legs", s.ID), APIKey: trustedKey(t, e, a)})
	expect(t, rList, 200, "")
	rList.into(t, &legs)
	if len(legs) == 0 {
		t.Fatal("no legs returned")
	}
	if state, _ := legs[0]["state"].(string); state != "connected" {
		t.Errorf("expected state=connected, got %q", state)
	}

	// 4. ended event.
	r = do(t, e, req{
		Method: "POST", Path: "/internal/sip/webhook",
		Headers: map[string]string{"X-Sip-Secret": testWebhookSecret},
		Body:    map[string]any{"leg_id": legID, "event": "ended"},
	})
	expect(t, r, 200, "")

	rList = do(t, e, req{Method: "GET", Path: sdk("/sessions/%s/sip/legs", s.ID), APIKey: trustedKey(t, e, a)})
	rList.into(t, &legs)
	if len(legs) == 0 {
		t.Fatal("no legs returned")
	}
	if state, _ := legs[0]["state"].(string); state != "ended" {
		t.Errorf("expected state=ended after ended event, got %q", state)
	}
}

// Seed historical carrier state without requesting a real or simulated dial.
func seedATLeg(t *testing.T, e *env, session, project uuid.UUID) string {
	t.Helper()
	id := uuid.NewString()
	mustExec(t, e, `INSERT INTO live_sip_legs(id,session_id,project_id,direction,phone_number,state,carrier_provider)
 VALUES($1,$2,$3,'outbound','+12025550123','dialing','africastalking')`, id, session, project)
	return id
}

func ringATLeg(t *testing.T, e *env, id, secret string) string {
	t.Helper()
	ref := "ATVid_" + uuid.NewString()
	if err := e.svcs.ActiveRepository().SetSipLegCarrierRef(context.Background(), uuid.MustParse(id), ref); err != nil {
		t.Fatal(err)
	}
	headers := map[string]string{"X-Sip-Secret": secret}
	expect(t, do(t, e, req{Method: "POST", Path: "/internal/sip/webhook", Headers: headers, Body: map[string]any{"leg_id": id, "event": "connected", "carrier_ref": ref}}), 404, "")
	expect(t, doForm(t, e, formReq{Method: "POST", Path: "/internal/sip/africastalking/webhook", Headers: headers, Form: map[string]string{"callSessionState": "Ringing", "sessionId": ref, "direction": "Outbound", "destinationNumber": "+12025550123"}}), 200, "")
	var state string
	if err := e.db.QueryRow("SELECT state FROM live_sip_legs WHERE id=$1", id).Scan(&state); err != nil || state != "ringing" {
		t.Fatal("missing carrier ringing transition", err)
	}
	return ref
}

// TestAfricasTalkingSipWebhook (F12-SIP AT carrier): Africa's Talking Voice webhook
// form-encoded callbacks drive the SIP state machine via /internal/sip/africastalking/webhook.
func TestAfricasTalkingSipWebhook(t *testing.T) {
	const testWebhookSecret = "at-sip-test-secret"
	t.Setenv("MEDIA_SIP_WEBHOOK_SECRET", testWebhookSecret)

	e := getEnv(t)
	a := newTenant(t, e)
	host := newUser(t, e, a, "Host")
	s := createLiveSession(t, e, a, host, nil)
	mustJoin(t, e, a, s.ID, host, nil)

	// Explicit carrier requests must fail before inserting an unusable leg.
	t.Setenv("AFRICAS_TALKING_API_KEY", "")
	for provider, status := range map[string]int{"africastalking": 403, "unknown": 400} {
		r := do(t, e, req{Method: "POST", Path: sdk("/sessions/%s/sip/dial", s.ID), APIKey: a.WriteKey, Bearer: host.Token, Body: map[string]any{"phone_number": "+12025550123", "provider": provider}})
		expect(t, r, status, "")
	}
	var count int
	if err := e.db.QueryRow("SELECT count(*) FROM live_sip_legs WHERE session_id=$1", s.ID).Scan(&count); err != nil || count != 0 {
		t.Fatal("rejected dial persisted a leg", err)
	}
	legID := seedATLeg(t, e, s.ID, a.ProjectID)

	atSessionID := ringATLeg(t, e, legID, testWebhookSecret)

	// A mismatched destination or direction must not connect the leg.
	for _, wrong := range []map[string]string{{"destinationNumber": "+12025550199"}, {"direction": "Inbound"}} {
		wrong["callSessionState"] = "Active"
		wrong["sessionId"] = atSessionID
		expect(t, doForm(t, e, formReq{Method: "POST", Path: "/internal/sip/africastalking/webhook", Headers: map[string]string{"X-Sip-Secret": testWebhookSecret}, Form: wrong}), 400, "")
		var state string
		if err := e.db.QueryRow("SELECT state FROM live_sip_legs WHERE id=$1", legID).Scan(&state); err != nil || state != "ringing" {
			t.Fatal("mismatched callback changed state", err)
		}
	}

	// Simulate AT Active callback via the AT-specific form-encoded endpoint.
	r := doForm(t, e, formReq{
		Method: "POST", Path: "/internal/sip/africastalking/webhook",
		Headers: map[string]string{"X-Sip-Secret": testWebhookSecret},
		Form: map[string]string{
			"callSessionState":  "Active",
			"sessionId":         atSessionID,
			"direction":         "Outbound",
			"callerNumber":      "+19175551234",
			"destinationNumber": "+12025550123",
			"isActive":          "1",
		},
	})
	expect(t, r, 200, "")

	// Verify connected state.
	var legs []map[string]any
	rList := do(t, e, req{Method: "GET", Path: sdk("/sessions/%s/sip/legs", s.ID), APIKey: trustedKey(t, e, a)})
	expect(t, rList, 200, "")
	rList.into(t, &legs)
	if len(legs) == 0 {
		t.Fatal("no legs returned")
	}
	if state, _ := legs[0]["state"].(string); state != "connected" {
		t.Errorf("expected state=connected after AT Active, got %q", state)
	}

	// Simulate AT Completed callback.
	r = doForm(t, e, formReq{
		Method: "POST", Path: "/internal/sip/africastalking/webhook",
		Headers: map[string]string{"X-Sip-Secret": testWebhookSecret},
		Form: map[string]string{
			"callSessionState": "Completed",
			"sessionId":        atSessionID,
		},
	})
	expect(t, r, 200, "")

	rList = do(t, e, req{Method: "GET", Path: sdk("/sessions/%s/sip/legs", s.ID), APIKey: trustedKey(t, e, a)})
	rList.into(t, &legs)
	if len(legs) == 0 {
		t.Fatal("no legs after Completed")
	}
	if state, _ := legs[0]["state"].(string); state != "ended" {
		t.Errorf("expected state=ended after AT Completed, got %q", state)
	}
	t.Logf("AT SIP webhook lifecycle OK: %s → ringing → connected → ended", legID)
}

// TestAfricasTalkingWebhookAuthGuard (F12-SIP): the AT webhook endpoint rejects
// requests with wrong or missing webhook secret.
func TestAfricasTalkingWebhookAuthGuard(t *testing.T) {
	const testWebhookSecret = "at-auth-guard-secret"
	t.Setenv("MEDIA_SIP_WEBHOOK_SECRET", testWebhookSecret)

	e := getEnv(t)

	// No secret header → 401.
	r1 := doForm(t, e, formReq{
		Method: "POST", Path: "/internal/sip/africastalking/webhook",
		Form: map[string]string{
			"callSessionState": "Active",
			"sessionId":        "ATVid_missing_secret",
		},
	})
	expect(t, r1, 401, "")

	// Wrong secret → 401.
	r2 := doForm(t, e, formReq{
		Method: "POST", Path: "/internal/sip/africastalking/webhook",
		Headers: map[string]string{"X-Sip-Secret": "wrong-secret"},
		Form: map[string]string{
			"callSessionState": "Active",
			"sessionId":        "ATVid_wrong_secret",
		},
	})
	expect(t, r2, 401, "")

	// Correct secret with unknown sessionId → 200 (non-fatal; AT retries;
	// carrier_ref may not be persisted yet when AT first fires the callback).
	r3 := doForm(t, e, formReq{
		Method: "POST", Path: "/internal/sip/africastalking/webhook",
		Headers: map[string]string{"X-Sip-Secret": testWebhookSecret},
		Form: map[string]string{
			"callSessionState": "Active",
			"sessionId":        "ATVid_nonexistent_session",
		},
	})
	expect(t, r3, 200, "")

	t.Log("AT webhook auth guard OK: missing/wrong secret → 401, unknown session → ignored")
}

// TestAfricasTalkingFailureHandling (F12-SIP): AT Failed/Rejected/Busy/NoAnswer
// events all transition the leg to the "failed" state.
func TestAfricasTalkingFailureHandling(t *testing.T) {
	const testWebhookSecret = "at-failure-test-secret"
	t.Setenv("MEDIA_SIP_WEBHOOK_SECRET", testWebhookSecret)

	for _, state := range []string{"Failed", "Rejected", "Busy", "NoAnswer"} {
		state := state
		t.Run(state, func(t *testing.T) {
			e := getEnv(t)
			a := newTenant(t, e)
			host := newUser(t, e, a, "Host")
			s := createLiveSession(t, e, a, host, nil)
			mustJoin(t, e, a, s.ID, host, nil)

			legID := seedATLeg(t, e, s.ID, a.ProjectID)

			atSessionID := ringATLeg(t, e, legID, testWebhookSecret)

			// Send the failure state via AT webhook.
			r := doForm(t, e, formReq{
				Method: "POST", Path: "/internal/sip/africastalking/webhook",
				Headers: map[string]string{"X-Sip-Secret": testWebhookSecret},
				Form:    map[string]string{"callSessionState": state, "sessionId": atSessionID},
			})
			expect(t, r, 200, "")

			// Verify leg is now "failed".
			var legs []map[string]any
			rList := do(t, e, req{Method: "GET", Path: sdk("/sessions/%s/sip/legs", s.ID), APIKey: trustedKey(t, e, a)})
			expect(t, rList, 200, "")
			rList.into(t, &legs)
			if len(legs) != 1 {
				t.Fatal("missing or duplicate failed leg")
			} else {
				if gotState, _ := legs[0]["state"].(string); gotState != "failed" {
					t.Errorf("AT %s: expected state=failed, got %q", state, gotState)
				}
			}
		})
	}
}
