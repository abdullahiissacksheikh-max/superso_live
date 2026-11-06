package tests

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

// pfield decodes a participant response into a generic map.
func pfield(t *testing.T, r *resp) map[string]any {
	t.Helper()
	var m map[string]any
	r.into(t, &m)
	if p, ok := m["participant"].(map[string]any); ok && m["id"] == nil {
		return p
	}
	return m
}

func wantField(t *testing.T, what string, m map[string]any, key string, want any) {
	t.Helper()
	if m[key] != want {
		t.Fatalf("%s: %s = %v, want %v", what, key, m[key], want)
	}
}

// TestReadEndpoints: every read route answers with its documented shape.
func TestReadEndpoints(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	host := newUser(t, e, a, "Host")
	s := createLiveSession(t, e, a, host, map[string]any{"visibility": "private"})
	mustJoin(t, e, a, s.ID, host, nil)
	keys := func(path string, wantKeys ...string) {
		t.Helper()
		r := do(t, e, req{Method: "GET", Path: path, APIKey: a.ReadKey, Bearer: host.Token})
		expect(t, r, 200, "")
		var m map[string]any
		r.into(t, &m)
		for _, k := range wantKeys {
			if _, ok := m[k]; !ok {
				t.Fatalf("%s: missing %q in %s", path, k, r.Raw)
			}
		}
	}
	page := []string{"items", "total", "limit", "offset", "has_more"}
	keys(sdk("/overview"), "active_sessions", "live_sessions", "media_enabled", "permission_stats")
	keys(sdk("/usage?days=7"), "usage", "days")
	keys(sdk("/settings"), "enabled", "max_sessions", "stun_urls", "moderation_enabled")
	keys(sdk("/participants?status=ready"), page...)
	keys(sdk("/voice-rooms"), page...)
	keys(sdk("/sessions/%s/speakers", s.ID), "speakers", "count")
	keys(sdk("/sessions/%s/timeline", s.ID), page...)
	keys(sdk("/sessions/%s/breakout-rooms", s.ID), "rooms", "total")
	keys(sdk("/sessions/%s/attendance/events", s.ID), page...)
	keys(sdk("/sessions/by-join-token?join_token=%s", *s.JoinToken), "session", "valid")
	r := do(t, e, req{Method: "GET", Path: sdk("/sessions/by-join-token?join_token=nope"), APIKey: a.ReadKey})
	expect(t, r, 404, "MEDIA_SESSION_NOT_FOUND")
	r = do(t, e, req{Method: "GET", Path: sdk("/sessions/by-join-token"), APIKey: a.ReadKey})
	expect(t, r, 400, "MEDIA_INVALID_REQUEST")
	// The join token is not exposed on the public view to a non-privileged caller.
	r = do(t, e, req{Method: "GET", Path: sdk("/sessions/%s", s.ID), APIKey: a.ReadKey})
	if strings.Contains(r.Raw, *s.JoinToken) {
		t.Fatal("join_token leaked to an anonymous reader")
	}
}

// TestModerationMatrix exercises every host action not covered elsewhere and
// asserts the resulting participant state.
func TestModerationMatrix(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	host, u := newUser(t, e, a, "Host"), newUser(t, e, a, "U")
	s := createLiveSession(t, e, a, host, map[string]any{"session_mode": "webinar"})
	mustJoin(t, e, a, s.ID, host, nil)
	ju := mustJoin(t, e, a, s.ID, u, nil)
	pid := ju.Participant.ID
	self := func(action string, body map[string]any) *resp {
		return do(t, e, req{Method: "POST", Path: sdk("/sessions/%s/participants/%s/%s", s.ID, pid, action), APIKey: a.WriteKey, PToken: ju.Token, Body: body})
	}
	host2 := func(action string) map[string]any {
		t.Helper()
		r := moderate(t, e, a, s.ID, pid, host, action, map[string]any{"reason": "matrix"})
		expect(t, r, 200, "")
		return pfield(t, r)
	}

	wantField(t, "revoke-camera", host2("revoke-camera"), "camera_permission", false)
	expect(t, self("request-camera", nil), 200, "")
	wantField(t, "approve-camera", host2("approve-camera"), "camera_permission", true)
	wantField(t, "revoke-microphone", host2("revoke-microphone"), "microphone_permission", false)
	expect(t, self("request-microphone", map[string]any{"reason": "talk"}), 200, "")
	host2("reject-microphone")
	expect(t, self("request-microphone", nil), 200, "")
	wantField(t, "approve-microphone", host2("approve-microphone"), "microphone_permission", true)
	expect(t, self("request-screen", nil), 200, "")
	host2("reject-screen")
	wantField(t, "hide-video", host2("hide-video"), "video_hidden", true)
	wantField(t, "show-video", host2("show-video"), "video_hidden", false)
	wantField(t, "pin", host2("pin"), "is_pinned", true)
	wantField(t, "unpin", host2("unpin"), "is_pinned", false)
	wantField(t, "spotlight", host2("spotlight"), "is_spotlighted", true)
	wantField(t, "unspotlight", host2("unspotlight"), "is_spotlighted", false)

	// Stage invitation round trips.
	wantField(t, "invite", host2("invite-to-stage"), "participant_state", "invited")
	r := self("decline-stage-invite", nil)
	expect(t, r, 200, "")
	wantField(t, "decline", pfield(t, r), "participant_state", "viewer")
	expect(t, self("accept-stage-invite", nil), 409, "MEDIA_INVALID_STATE") // no invitation
	host2("invite-to-stage")
	r = self("accept-stage-invite", nil)
	expect(t, r, 200, "")
	p := pfield(t, r)
	wantField(t, "accept", p, "participant_state", "publisher")
	wantField(t, "accept", p, "publish_permission", true)
	p = host2("demote")
	wantField(t, "demote", p, "participant_state", "viewer")
	wantField(t, "demote", p, "publish_permission", false)
	expect(t, self("request-stage", nil), 200, "")
	r = self("cancel-stage-request", nil)
	expect(t, r, 200, "")
	wantField(t, "cancel", pfield(t, r), "participant_state", "viewer")
	expect(t, self("cancel-stage-request", nil), 409, "MEDIA_INVALID_STATE")
	expect(t, self("request-stage", nil), 200, "")
	wantField(t, "reject-stage", host2("reject-stage"), "participant_state", "viewer")
	expect(t, self("stop-screen-share", nil), 200, "")
	expect(t, self("request-screen", nil), 200, "")
	wantField(t, "approve-screen", host2("approve-screen"), "screen_permission", true)
	wantField(t, "revoke-screen", host2("revoke-screen"), "screen_permission", false)
	wantField(t, "mute", host2("mute"), "is_muted", true)
	r = moderate(t, e, a, s.ID, pid, host, "assign-role", map[string]any{"role": "moderator"})
	expect(t, r, 200, "")
	wantField(t, "assign-role", pfield(t, r), "classroom_role", "moderator")
	for _, ev := range []string{"participant_state_changed", "participant_cancelled_request", "participant_stage_rejected",
		"participant_invited_to_stage", "participant_invite_accepted", "participant_invite_declined", "participant_promoted",
		"participant_demoted", "camera_requested", "microphone_requested", "screen_requested", "camera_permission_granted",
		"microphone_permission_granted", "microphone_permission_revoked", "microphone_permission_rejected",
		"screen_permission_granted", "screen_permission_revoked", "screen_permission_rejected", "screen_share_stopped",
		"participant_muted", "participant_video_hidden", "participant_video_visible", "participant_pinned",
		"participant_unpinned", "participant_spotlighted", "participant_unspotlighted", "participant_role_changed"} {
		if !e.events.waitEvent(s.ID, ev, time2s) {
			t.Fatalf("event %s not emitted", ev)
		}
	}

	// Every change is in the permission audit.
	r = do(t, e, req{Method: "GET", Path: sdk("/sessions/%s/permission-audit?limit=200", s.ID), APIKey: a.ReadKey, Bearer: host.Token})
	for _, act := range []string{"approve-camera", "reject-microphone", "revoke-microphone", "reject-screen", "hide-video", "invite-to-stage", "decline-stage-invite", "accept-stage-invite", "demote", "reject-stage"} {
		if !strings.Contains(r.Raw, `"action":"`+act+`"`) {
			t.Fatalf("permission audit missing %s", act)
		}
	}
}

// TestVoiceAndQueueMatrix covers the remaining voice-room and speaker-queue routes.
func TestVoiceAndQueueMatrix(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	host, u := newUser(t, e, a, "Host"), newUser(t, e, a, "U")
	r := do(t, e, req{Method: "POST", Path: sdk("/voice-rooms"), APIKey: a.WriteKey, Bearer: host.Token, Body: map[string]any{"title": "Room", "room_type": "stage"}})
	expect(t, r, 201, "")
	var vr sessionDTO
	r.into(t, &vr)
	expect(t, do(t, e, req{Method: "POST", Path: sdk("/voice-rooms/%s/start", vr.ID), APIKey: a.WriteKey, Bearer: host.Token}), 200, "")
	mustJoin(t, e, a, vr.ID, host, nil)
	ju := mustJoin(t, e, a, vr.ID, u, nil)
	pid := ju.Participant.ID
	act := func(actor *endUser, ptok, action string) *resp {
		return do(t, e, req{Method: "POST", Path: sdk("/voice-rooms/%s/participants/%s/%s", vr.ID, pid, action), APIKey: a.WriteKey, Bearer: tokenOf(actor), PToken: ptok})
	}
	r = do(t, e, req{Method: "PATCH", Path: sdk("/voice-rooms/%s", vr.ID), APIKey: a.WriteKey, Bearer: host.Token, Body: map[string]any{"title": "Renamed", "require_hand_raise": true}})
	expect(t, r, 200, "")
	if !strings.Contains(r.Raw, `"require_hand_raise":true`) {
		t.Fatalf("voice room not updated: %s", r.Raw)
	}
	r = do(t, e, req{Method: "GET", Path: sdk("/voice-rooms/%s/participants?voice_role=listener", vr.ID), APIKey: a.ReadKey})
	expect(t, r, 200, "")
	if !strings.Contains(r.Raw, pid.String()) || !strings.Contains(r.Raw, `"total":1`) {
		t.Fatalf("voice_role filter: %s", r.Raw)
	}
	expect(t, act(nil, ju.Token, "raise-hand"), 200, "")
	r = act(nil, ju.Token, "lower-hand")
	expect(t, r, 200, "")
	if pfield(t, r)["hand_raised_at"] != nil {
		t.Fatal("hand not lowered")
	}
	expect(t, act(nil, ju.Token, "raise-hand"), 200, "")
	expect(t, act(host, "", "reject-hand"), 200, "")
	wantField(t, "promote", pfield(t, act(host, "", "promote")), "voice_role", "speaker")
	expect(t, act(host, "", "mute"), 200, "")
	wantField(t, "unmute", pfield(t, act(host, "", "unmute")), "is_muted", false)
	expect(t, act(host, "", "add-moderator"), 200, "")
	wantField(t, "remove-moderator", pfield(t, act(host, "", "remove-moderator")), "voice_role", "speaker")
	vc := dialSignal(t, e, a, vr.ID, "subscriber", ju.Token)
	defer vc.close()
	for _, ev := range []string{"voice_room.updated", "voice.participant_joined", "voice.hand_lowered", "voice.unmuted", "voice.moderator_removed"} {
		if !e.events.waitEvent(vr.ID, ev, time2s) {
			t.Fatalf("event %s not emitted", ev)
		}
	}
	// A participant may not act on another participant's hand.
	expect(t, act(host, "", "raise-hand"), 403, "MEDIA_PARTICIPANT_MISMATCH")
	r = do(t, e, req{Method: "POST", Path: sdk("/voice-rooms/%s/end", vr.ID), APIKey: a.WriteKey, Bearer: host.Token})
	expect(t, r, 200, "")
	if !strings.Contains(r.Raw, `"status":"ended"`) {
		t.Fatalf("voice room not ended: %s", r.Raw)
	}
	expect(t, act(nil, ju.Token, "raise-hand"), 409, "MEDIA_SESSION_ENDED")

	// Speaker queue: end a turn and remove an entry by id.
	s := createLiveSession(t, e, a, host, nil)
	mustJoin(t, e, a, s.ID, host, nil)
	j1, j2 := mustJoin(t, e, a, s.ID, u, nil), mustJoin(t, e, a, s.ID, newUser(t, e, a, "V"), nil)
	enqueue := func(j *joinDTO) uuid.UUID {
		r := do(t, e, req{Method: "POST", Path: sdk("/sessions/%s/speaker-queue", s.ID), APIKey: a.WriteKey, PToken: j.Token, Body: map[string]any{"participant_id": j.Participant.ID}})
		expect(t, r, 201, "")
		var en struct {
			ID uuid.UUID `json:"id"`
		}
		r.into(t, &en)
		return en.ID
	}
	e1, e2 := enqueue(j1), enqueue(j2)
	expect(t, do(t, e, req{Method: "POST", Path: sdk("/sessions/%s/speaker-queue/promote", s.ID), APIKey: a.WriteKey, Bearer: host.Token, Body: map[string]any{"entry_id": e1}}), 200, "")
	statusOf := func(id uuid.UUID) string {
		var st string
		if err := e.db.QueryRowContext(context.Background(), `SELECT status FROM speaker_queue_entries WHERE id=$1`, id).Scan(&st); err != nil {
			t.Fatal(err)
		}
		return st
	}
	r = do(t, e, req{Method: "POST", Path: sdk("/sessions/%s/speaker-queue/entries/%s/end", s.ID, e1), APIKey: a.WriteKey, Bearer: host.Token})
	expect(t, r, 200, "")
	if st := statusOf(e1); st != "done" {
		t.Fatalf("turn not ended: %s", st)
	}
	r = do(t, e, req{Method: "DELETE", Path: sdk("/sessions/%s/speaker-queue/entries/%s", s.ID, e2), APIKey: a.WriteKey, Bearer: host.Token})
	expect(t, r, 200, "")
	if st := statusOf(e2); st != "removed" {
		t.Fatalf("entry not removed: %s", st)
	}
	r = do(t, e, req{Method: "DELETE", Path: sdk("/sessions/%s/speaker-queue/entries/%s", s.ID, uuid.New()), APIKey: a.WriteKey, Bearer: host.Token})
	expect(t, r, 404, "MEDIA_SPEAKER_ENTRY_NOT_FOUND")
}

func tokenOf(u *endUser) string {
	if u == nil {
		return ""
	}
	return u.Token
}

// TestDashboardEventStream: the admin SSE feeds deliver project and session
// events, are tenant-scoped, and require the project owner.
func TestDashboardEventStream(t *testing.T) {
	e := getEnv(t)
	a, b := newTenant(t, e), newTenant(t, e)
	host := newUser(t, e, a, "Host")
	s := createLiveSession(t, e, a, host, nil)

	open := func(path, jwt string) (*http.Response, context.CancelFunc) {
		ctx, cancel := context.WithCancel(context.Background())
		hr, _ := http.NewRequestWithContext(ctx, "GET", e.base+path, nil)
		hr.Header.Set("Authorization", "Bearer "+jwt)
		res, err := (&http.Client{}).Do(hr)
		if err != nil {
			cancel()
			t.Fatal(err)
		}
		return res, cancel
	}
	// Another admin cannot open this project's feed.
	res, cancel := open(adm(a, "/events"), b.AdminJWT)
	if res.StatusCode != 403 {
		t.Fatalf("foreign admin got %d", res.StatusCode)
	}
	res.Body.Close()
	cancel()

	for _, path := range []string{adm(a, "/events"), adm(a, "/sessions/%s/events", s.ID)} {
		res, cancel := open(path, a.AdminJWT)
		if res.StatusCode != 200 || !strings.HasPrefix(res.Header.Get("Content-Type"), "text/event-stream") {
			t.Fatalf("%s: %d %s", path, res.StatusCode, res.Header.Get("Content-Type"))
		}
		got := make(chan map[string]any, 4)
		go func() {
			sc := bufio.NewScanner(res.Body)
			for sc.Scan() {
				if line := sc.Text(); strings.HasPrefix(line, "data: ") {
					var m map[string]any
					if json.Unmarshal([]byte(line[6:]), &m) == nil {
						got <- m
					}
				}
			}
		}()
		time.Sleep(100 * time.Millisecond) // subscription registered
		// A tenant-B event must not appear; a tenant-A event must.
		createLiveSession(t, e, b, nil, nil)
		r := do(t, e, req{Method: "PATCH", Path: adm(a, "/sessions/%s", s.ID), Bearer: a.AdminJWT, Body: map[string]any{"topic": "t-" + uuid.NewString()[:4]}})
		expect(t, r, 200, "")
		select {
		case m := <-got:
			if m["event"] != "session_updated" || m["project_id"] != a.ProjectID.String() || m["session_id"] != s.ID.String() {
				t.Fatalf("%s: unexpected frame %v", path, m)
			}
		case <-time.After(3 * time.Second):
			t.Fatalf("%s: no event received", path)
		}
		cancel()
		res.Body.Close()
	}
}

// TestPresenceEvents: connection-driven presence events.
func TestPresenceEvents(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	host, u := newUser(t, e, a, "Host"), newUser(t, e, a, "U")
	s := createLiveSession(t, e, a, host, map[string]any{"host_leave_timeout_sec": 60})
	jh, ju := mustJoin(t, e, a, s.ID, host, nil), mustJoin(t, e, a, s.ID, u, nil)
	hc := dialSignal(t, e, a, s.ID, "subscriber", jh.Token)
	uc := dialSignal(t, e, a, s.ID, "subscriber", ju.Token)
	for _, ev := range []string{"participant_joined", "attendance.joined"} {
		if !e.events.waitEvent(s.ID, ev, time2s) {
			t.Fatalf("event %s not emitted", ev)
		}
	}
	hc.close()
	if !e.events.waitEvent(s.ID, "host_left", 3*time.Second) {
		t.Fatal("host_left not emitted")
	}
	hc = dialSignal(t, e, a, s.ID, "subscriber", jh.Token)
	if !e.events.waitEvent(s.ID, "host_returned", 3*time.Second) {
		t.Fatal("host_returned not emitted")
	}
	uc.close()
	for _, ev := range []string{"participant_left", "attendance.left"} {
		if !e.events.waitEvent(s.ID, ev, 3*time.Second) {
			t.Fatalf("event %s not emitted", ev)
		}
	}
	uc = dialSignal(t, e, a, s.ID, "subscriber", ju.Token)
	if !e.events.waitEvent(s.ID, "participant_reconnected", 3*time.Second) {
		t.Fatal("participant_reconnected not emitted")
	}
	uc.close()
	hc.close()
	if !e.events.waitEvent(s.ID, "room_empty", 3*time.Second) {
		t.Fatal("room_empty not emitted")
	}
}

// TestAttendanceAndAuditEndpoints is a regression test for the "no direct
// endpoint test" finding in MEDIA_ENGINE_AGENT_RECONCILIATION_AUDIT.md
// (§6/§19): /attendance, /attendance/events, /sessions/:id/permission-audit
// and the admin-only /audit endpoint had real implementations but were
// previously only exercised incidentally inside other tests. This exercises
// each directly: authorized access, non-host rejection, unauthenticated
// rejection, wrong session, and cross-tenant isolation (including the admin
// audit log's session_id filter not leaking another project's rows).
func TestAttendanceAndAuditEndpoints(t *testing.T) {
	e := getEnv(t)
	a, b := newTenant(t, e), newTenant(t, e)
	host, other := newUser(t, e, a, "Host"), newUser(t, e, a, "Other")
	s := createLiveSession(t, e, a, host, map[string]any{"attendance_enabled": true})
	jh := mustJoin(t, e, a, s.ID, host, nil)
	jo := mustJoin(t, e, a, s.ID, other, nil)
	// Attendance is recorded against real signaling connections (see
	// TestPresenceEvents), not the REST join/leave bookkeeping calls — open
	// and close real connections to generate "attendance.joined"/"left".
	hc := dialSignal(t, e, a, s.ID, "subscriber", jh.Token)
	oc := dialSignal(t, e, a, s.ID, "subscriber", jo.Token)
	if !e.events.waitEvent(s.ID, "attendance.joined", time2s) {
		t.Fatal("attendance.joined not emitted")
	}
	oc.close()
	if !e.events.waitEvent(s.ID, "attendance.left", time2s) {
		t.Fatal("attendance.left not emitted")
	}
	defer hc.close()

	// ── /sessions/:id/attendance (summary) ──
	r := do(t, e, req{Method: "GET", Path: sdk("/sessions/%s/attendance", s.ID), APIKey: a.ReadKey, Bearer: host.Token})
	expect(t, r, 200, "")
	var sum map[string]any
	r.into(t, &sum)
	if _, ok := sum["summary"]; !ok {
		t.Fatalf("attendance summary missing 'summary' key: %s", r.Raw)
	}
	if _, ok := sum["total"]; !ok {
		t.Fatalf("attendance summary missing 'total' key: %s", r.Raw)
	}
	// Non-host read is rejected.
	r = do(t, e, req{Method: "GET", Path: sdk("/sessions/%s/attendance", s.ID), APIKey: a.ReadKey, Bearer: other.Token})
	expect(t, r, 403, "MEDIA_NOT_HOST")
	// Unauthenticated (no API key at all).
	r = do(t, e, req{Method: "GET", Path: sdk("/sessions/%s/attendance", s.ID)})
	expect(t, r, 401, "")
	// Wrong session (random UUID, same tenant).
	r = do(t, e, req{Method: "GET", Path: sdk("/sessions/%s/attendance", uuid.New()), APIKey: a.ReadKey, Bearer: host.Token})
	expect(t, r, 404, "MEDIA_SESSION_NOT_FOUND")
	// Cross-tenant: tenant B's key cannot see tenant A's session attendance.
	r = do(t, e, req{Method: "GET", Path: sdk("/sessions/%s/attendance", s.ID), APIKey: b.ReadKey})
	expect(t, r, 404, "MEDIA_SESSION_NOT_FOUND")

	// ── /sessions/:id/attendance/events ──
	r = do(t, e, req{Method: "GET", Path: sdk("/sessions/%s/attendance/events", s.ID), APIKey: a.ReadKey, Bearer: host.Token})
	expect(t, r, 200, "")
	var evPage listDTO
	r.into(t, &evPage)
	if evPage.Total < 2 { // host joined + other joined + other left
		t.Fatalf("expected >=2 attendance events, got %d: %s", evPage.Total, r.Raw)
	}
	r = do(t, e, req{Method: "GET", Path: sdk("/sessions/%s/attendance/events", s.ID), APIKey: a.ReadKey, Bearer: other.Token})
	expect(t, r, 403, "MEDIA_NOT_HOST")
	r = do(t, e, req{Method: "GET", Path: sdk("/sessions/%s/attendance/events", s.ID), APIKey: b.ReadKey})
	expect(t, r, 404, "MEDIA_SESSION_NOT_FOUND")

	// ── /sessions/:id/permission-audit (session-scoped, SDK + Admin) ──
	r = do(t, e, req{Method: "GET", Path: sdk("/sessions/%s/permission-audit", s.ID), APIKey: a.ReadKey, Bearer: host.Token})
	expect(t, r, 200, "")
	r = do(t, e, req{Method: "GET", Path: sdk("/sessions/%s/permission-audit", s.ID), APIKey: a.ReadKey, Bearer: other.Token})
	expect(t, r, 403, "MEDIA_NOT_HOST")
	r = do(t, e, req{Method: "GET", Path: sdk("/sessions/%s/permission-audit", s.ID), APIKey: b.ReadKey})
	expect(t, r, 404, "MEDIA_SESSION_NOT_FOUND")

	// ── /audit (admin-only, project-scoped) ──
	r = do(t, e, req{Method: "GET", Path: adm(a, "/audit"), Bearer: a.AdminJWT})
	expect(t, r, 200, "")
	var logPage listDTO
	r.into(t, &logPage)
	if logPage.Total == 0 {
		t.Fatalf("expected at least one audit log entry for project %s: %s", a.ProjectID, r.Raw)
	}
	// Cross-tenant: tenant B's admin JWT cannot open tenant A's project audit log.
	r = do(t, e, req{Method: "GET", Path: adm(a, "/audit"), Bearer: b.AdminJWT})
	expect(t, r, 403, "MEDIA_PROJECT_ACCESS_DENIED")
	// Unauthenticated.
	r = do(t, e, req{Method: "GET", Path: adm(a, "/audit")})
	expect(t, r, 401, "")
	// The session_id filter is scoped by the caller's OWN project first: a
	// filter value naming tenant A's session, issued through tenant B's own
	// admin JWT/project path, must yield zero rows — never tenant A's logs.
	r = do(t, e, req{Method: "GET", Path: adm(b, "/audit?session_id=%s", s.ID), Bearer: b.AdminJWT})
	expect(t, r, 200, "")
	var bLogs listDTO
	r.into(t, &bLogs)
	if bLogs.Total != 0 {
		t.Fatalf("tenant B's audit log leaked tenant A's session_id filter: %s", r.Raw)
	}
}

// TestPinUnpinsOthers is a regression test for the "UnpinOthers silent
// error" finding in MEDIA_ENGINE_AGENT_RECONCILIATION_AUDIT.md (§6/§19):
// pinning a participant must leave exactly one participant pinned in the
// session, never two, and the pin+unpin-others step must be atomic (both
// committed or neither). It also exercises the ordinary case (nothing else
// was pinned) and the idempotent case (pinning the same participant twice).
func TestPinUnpinsOthers(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	host, x, y := newUser(t, e, a, "Host"), newUser(t, e, a, "X"), newUser(t, e, a, "Y")
	s := createLiveSession(t, e, a, host, map[string]any{"session_mode": "webinar"})
	mustJoin(t, e, a, s.ID, host, nil)
	jx, jy := mustJoin(t, e, a, s.ID, x, nil), mustJoin(t, e, a, s.ID, y, nil)

	get := func(pid uuid.UUID) map[string]any {
		t.Helper()
		r := do(t, e, req{Method: "GET", Path: sdk("/sessions/%s/participants/%s", s.ID, pid), APIKey: a.ReadKey, Bearer: host.Token})
		expect(t, r, 200, "")
		return pfield(t, r)
	}

	// Nothing pinned yet: pinning X is a no-op for everyone else.
	wantField(t, "pin x", pfield(t, moderate(t, e, a, s.ID, jx.Participant.ID, host, "pin", nil)), "is_pinned", true)
	wantField(t, "x still pinned", get(jx.Participant.ID), "is_pinned", true)
	wantField(t, "y untouched", get(jy.Participant.ID), "is_pinned", false)

	// Pinning Y must atomically unpin X — never both pinned at once.
	wantField(t, "pin y", pfield(t, moderate(t, e, a, s.ID, jy.Participant.ID, host, "pin", nil)), "is_pinned", true)
	wantField(t, "y pinned", get(jy.Participant.ID), "is_pinned", true)
	wantField(t, "x unpinned by y's pin", get(jx.Participant.ID), "is_pinned", false)

	// Re-pinning Y (already the pinned one) is idempotent and still leaves
	// X unpinned.
	wantField(t, "re-pin y", pfield(t, moderate(t, e, a, s.ID, jy.Participant.ID, host, "pin", nil)), "is_pinned", true)
	wantField(t, "x still unpinned", get(jx.Participant.ID), "is_pinned", false)
}
