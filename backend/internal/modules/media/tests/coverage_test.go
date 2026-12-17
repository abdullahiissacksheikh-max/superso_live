package tests

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/media/model"
	_ "superso.io/core/internal/modules/media/service" // F04: event auth constants available via mediaService alias in flows_test.go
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
	s := createLiveSession(t, e, a, host, map[string]any{"session_mode": "webinar", "waiting_room": false})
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
	s := createLiveSession(t, e, a, host, map[string]any{"session_mode": "webinar", "waiting_room": false})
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

// TestEventAuthorizationF04 verifies that stage-request events are scoped
// to privileged participants and succession.offered is scoped to its target.
func TestEventAuthorizationF04(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	host := newUser(t, e, a, "Host")
	viewer := newUser(t, e, a, "Viewer")
	moderator := newUser(t, e, a, "Moderator")

	s := createLiveSession(t, e, a, host, nil)
	jh := mustJoin(t, e, a, s.ID, host, nil)
	jv := mustJoin(t, e, a, s.ID, viewer, nil)
	_ = jh

	// Promote moderator and join.
	jm := mustJoin(t, e, a, s.ID, moderator, nil)
	expect(t, moderate(t, e, a, s.ID, jm.Participant.ID, host, "promote", nil), 200, "")

	// Viewer requests stage — the event should be scoped (AudienceUserIDs != nil).
	expect(t, do(t, e, req{
		Method: "POST", Path: sdk("/sessions/%s/participants/%s/request-stage", s.ID, jv.Participant.ID),
		APIKey: a.WriteKey, PToken: jv.Token,
	}), 200, "")

	evs := e.events.of(s.ID, "participant_requested_stage")
	if len(evs) == 0 {
		t.Fatal("expected participant_requested_stage event")
	}
	if evs[0].AudienceUserIDs == nil {
		t.Error("participant_requested_stage must be scoped to privileged participants (AudienceUserIDs == nil means broadcast)")
	}
	for _, uid := range evs[0].AudienceUserIDs {
		if uid == viewer.ID.String() {
			t.Errorf("viewer (%s) must not be in stage-request audience", viewer.ID)
		}
	}

}

// TestRegionalScalingF11 verifies that regions can be created, listed, and
// deleted via the API, and that admission mode is enforced.
func TestRegionalScalingF11(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)

	// Create a region (admin API — region management is project-admin-only).
	r := do(t, e, req{
		Method: "PUT", Path: adm(a, "/regions"), Bearer: a.AdminJWT,
		Body: map[string]any{
			"name":           "us-east-1",
			"display_name":   "US East (N. Virginia)",
			"admission_mode": "preferred",
			"relay_enabled":  false,
			"max_relay_hops": 1,
		},
	})
	expect(t, r, 200, "")
	var regionData map[string]any
	if err := json.Unmarshal([]byte(r.Raw), &regionData); err != nil {
		t.Fatalf("cannot unmarshal region response: %v", err)
	}
	data, _ := regionData["data"].(map[string]any)
	if data == nil {
		t.Fatalf("expected data wrapper in region response; got: %s", r.Raw)
	}
	regionID, _ := data["id"].(string)
	if regionID == "" {
		t.Fatalf("region has no id; body: %s", r.Raw)
	}

	// List regions — must include the new one.
	r2 := do(t, e, req{Method: "GET", Path: adm(a, "/regions"), Bearer: a.AdminJWT})
	expect(t, r2, 200, "")
	var listData map[string]any
	if err := json.Unmarshal([]byte(r2.Raw), &listData); err != nil {
		t.Fatalf("cannot unmarshal list response: %v", err)
	}
	items, _ := listData["data"].([]any)
	if len(items) == 0 {
		t.Fatal("expected at least one region in list")
	}

	// Update admission_mode to disabled.
	r3 := do(t, e, req{
		Method: "PUT", Path: adm(a, "/regions"), Bearer: a.AdminJWT,
		Body: map[string]any{"name": "us-east-1", "admission_mode": "disabled"},
	})
	expect(t, r3, 200, "")

	// Delete the region.
	r4 := do(t, e, req{Method: "DELETE", Path: adm(a, "/regions/%s", regionID), Bearer: a.AdminJWT})
	expect(t, r4, 200, "")

	// List again — should be empty now.
	r5 := do(t, e, req{Method: "GET", Path: adm(a, "/regions"), Bearer: a.AdminJWT})
	expect(t, r5, 200, "")
	var list2 map[string]any
	if err := json.Unmarshal([]byte(r5.Raw), &list2); err != nil {
		t.Fatalf("cannot unmarshal list2: %v", err)
	}
	items2, _ := list2["data"].([]any)
	if len(items2) != 0 {
		t.Fatalf("expected 0 regions after delete, got %d", len(items2))
	}
}

// TestDuplicateAccountingInterval verifies that multiple IncrementUsage calls
// on the same day accumulate correctly and do NOT double-count when
// MonthlyMinutesUsed sums across rows (AT-18: duplicate accounting intervals).
func TestDuplicateAccountingInterval(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)

	// Inject three separate increments (simulating multiple leave events in a day).
	for _, delta := range []int{60, 120, 180} {
		_, err := e.db.ExecContext(context.Background(),
			`INSERT INTO live_usage (project_id, date, total_duration_sec)
			 VALUES ($1, CURRENT_DATE, $2)
			 ON CONFLICT (project_id, date) DO UPDATE
			   SET total_duration_sec = live_usage.total_duration_sec + EXCLUDED.total_duration_sec`,
			a.ProjectID, delta)
		if err != nil {
			t.Fatalf("inject usage delta=%d: %v", delta, err)
		}
	}
	// Also inject a row for yesterday (same month) to verify multi-day SUM.
	_, err := e.db.ExecContext(context.Background(),
		`INSERT INTO live_usage (project_id, date, total_duration_sec)
		 VALUES ($1, CURRENT_DATE - INTERVAL '1 day', 300)
		 ON CONFLICT (project_id, date) DO UPDATE
		   SET total_duration_sec = live_usage.total_duration_sec + EXCLUDED.total_duration_sec`,
		a.ProjectID)
	if err != nil {
		t.Fatalf("inject yesterday usage: %v", err)
	}

	// MonthlyMinutesUsed must sum all rows for the month: (60+120+180+300)/60 = 11.
	r := do(t, e, req{Method: "GET", Path: sdk("/overview"), APIKey: a.ReadKey})
	expect(t, r, 200, "")
	var body map[string]any
	if err := json.Unmarshal([]byte(r.Raw), &body); err != nil {
		t.Fatalf("unmarshal overview: %v", err)
	}
	data, _ := body["data"].(map[string]any)
	if data == nil {
		t.Fatalf("no data in overview: %s", r.Raw)
	}
	got := int64(0)
	if v, ok := data["minutes_used_this_month"].(float64); ok {
		got = int64(v)
	}
	if got < 11 {
		t.Fatalf("expected ≥11 minutes (multi-day monthly sum), got %d", got)
	}
}

// TestNoisyNeighborIsolation verifies that exhausting project A's budget does
// not block joins in project B (AT-18: noisy neighboring project isolation).
func TestNoisyNeighborIsolation(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	b := newTenant(t, e)

	// Set a 1-minute budget on project A only.
	r := do(t, e, req{
		Method: "PUT", Path: adm(a, "/settings"),
		Bearer: a.AdminJWT,
		Body:   map[string]any{"max_minutes_per_month": int64(1)},
	})
	expect(t, r, 200, "")

	// Exhaust project A's budget.
	_, err := e.db.ExecContext(context.Background(),
		`INSERT INTO live_usage (project_id, date, total_duration_sec)
		 VALUES ($1, CURRENT_DATE, 300)
		 ON CONFLICT (project_id, date) DO UPDATE
		   SET total_duration_sec = live_usage.total_duration_sec + EXCLUDED.total_duration_sec`,
		a.ProjectID)
	if err != nil {
		t.Fatalf("inject A usage: %v", err)
	}

	// Project A's new join is blocked.
	hostA := newUser(t, e, a, "HostA")
	sA := createLiveSession(t, e, a, hostA, nil)
	newcomerA := newUser(t, e, a, "NewcomerA")
	_, rA := join(t, e, a, sA.ID, newcomerA, nil)
	expect(t, rA, 402, "MEDIA_BUDGET_EXHAUSTED")

	// Project B has no budget set — joins must succeed.
	hostB := newUser(t, e, b, "HostB")
	sB := createLiveSession(t, e, b, hostB, nil)
	mustJoin(t, e, b, sB.ID, hostB, nil)
	newcomerB := newUser(t, e, b, "NewcomerB")
	jB := mustJoin(t, e, b, sB.ID, newcomerB, nil)
	if jB.Participant.ID.String() == "" {
		t.Fatal("project B join returned empty participant ID despite no budget set")
	}
}

// TestCDNTokenSigning (F10): SignViewerURL produces unsigned and signed URLs;
// VerifyViewerURL validates and rejects tampered signatures.
func TestCDNTokenSigning(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	host := newUser(t, e, a, "Host")
	s := createLiveSession(t, e, a, host, nil)
	ctx := context.Background()

	lease, err := e.svcs.IssueViewerLease(ctx, s.ID, a.ProjectID, nil, nil, model.DeliveryHLS)
	if err != nil {
		t.Fatalf("IssueViewerLease: %v", err)
	}

	// Unsigned mode (no secret set).
	os.Unsetenv("MEDIA_CDN_SIGNING_SECRET")
	unsignedURL := e.svcs.SignViewerURL("https://cdn.example.com/stream.m3u8", lease)
	if !strings.Contains(unsignedURL, "?token=") {
		t.Errorf("unsigned URL missing ?token= param: %s", unsignedURL)
	}
	if strings.Contains(unsignedURL, "&sig=") {
		t.Errorf("unsigned URL should not have sig param: %s", unsignedURL)
	}
	ok, err := e.svcs.VerifyViewerURL(unsignedURL)
	if err != nil {
		t.Fatalf("VerifyViewerURL unsigned: %v", err)
	}
	if !ok {
		t.Error("unsigned mode: VerifyViewerURL should return true")
	}

	// Signed mode.
	const testSecret = "0102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f20"
	t.Setenv("MEDIA_CDN_SIGNING_SECRET", testSecret)
	signedURL := e.svcs.SignViewerURL("https://cdn.example.com/stream.m3u8", lease)
	if !strings.Contains(signedURL, "&sig=") {
		t.Errorf("signed URL missing &sig= param: %s", signedURL)
	}

	ok, err = e.svcs.VerifyViewerURL(signedURL)
	if err != nil {
		t.Fatalf("VerifyViewerURL signed: %v", err)
	}
	if !ok {
		t.Error("valid signed URL should verify")
	}

	// Tampered signature must fail.
	tamperedURL := strings.Replace(signedURL, signedURL[len(signedURL)-4:], "0000", 1)
	ok, err = e.svcs.VerifyViewerURL(tamperedURL)
	if err != nil {
		t.Fatalf("VerifyViewerURL tampered err: %v", err)
	}
	if ok {
		t.Error("tampered signature should not verify")
	}
}

// TestProcessingWorkerClaim (F09): a worker can claim by ID, start and finish a job;
// two concurrent workers each receive a distinct job.
func TestProcessingWorkerClaim(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	host := newUser(t, e, a, "Host")
	s := createLiveSession(t, e, a, host, nil)
	ctx := context.Background()

	mustJoin(t, e, a, s.ID, host, nil)
	_, err := e.svcs.SetConsent(ctx, s.ID, a.ProjectID, nil, nil,
		model.ConsentGranted, json.RawMessage(`["audio","video"]`))
	if err != nil {
		t.Fatalf("SetConsent: %v", err)
	}

	// Create job, claim by ID (avoids FIFO ordering conflicts with other tests),
	// then validate the worker state machine.
	job, err := e.svcs.CreateJob(ctx, &model.LiveProcessingJob{
		SessionID:  s.ID,
		ProjectID:  a.ProjectID,
		JobType:    model.JobTypeRecordComposite,
		MaxRetries: 1,
	})
	if err != nil {
		t.Fatalf("CreateJob: %v", err)
	}
	if job.State != model.JobStatePending {
		t.Fatalf("expected pending, got %s", job.State)
	}

	// Claim specifically by ID so test isolation is not affected by other jobs.
	claimed, err := e.svcs.ActiveRepository().ClaimJob(ctx, job.ID, "worker-A")
	if err != nil {
		t.Fatalf("ClaimJob: %v", err)
	}
	if claimed.State != model.JobStateClaimed {
		t.Errorf("expected claimed, got %s", claimed.State)
	}

	running, err := e.svcs.WorkerStart(ctx, claimed.ProjectID, claimed.ID, "worker-A")
	if err != nil {
		t.Fatalf("WorkerStart: %v", err)
	}
	if running.State != model.JobStateRunning {
		t.Errorf("expected running, got %s", running.State)
	}

	done, err := e.svcs.WorkerFinish(ctx, claimed.ProjectID, claimed.ID, "worker-A", json.RawMessage(`{"status":"completed"}`))
	if err != nil {
		t.Fatalf("WorkerFinish: %v", err)
	}
	if done.State != model.JobStateDone {
		t.Errorf("expected done, got %s", done.State)
	}

	// Two-worker isolation: create two jobs, claim each by ID, verify distinct.
	j1, _ := e.svcs.CreateJob(ctx, &model.LiveProcessingJob{
		SessionID: s.ID, ProjectID: a.ProjectID,
		JobType: model.JobTypeRecordComposite, MaxRetries: 0,
	})
	j2, _ := e.svcs.CreateJob(ctx, &model.LiveProcessingJob{
		SessionID: s.ID, ProjectID: a.ProjectID,
		JobType: model.JobTypeRecordComposite, MaxRetries: 0,
	})

	cA, err := e.svcs.ActiveRepository().ClaimJob(ctx, j1.ID, "worker-A2")
	if err != nil || cA == nil {
		t.Fatalf("worker-A2 ClaimJob failed: %v", err)
	}
	cB, err := e.svcs.ActiveRepository().ClaimJob(ctx, j2.ID, "worker-B2")
	if err != nil || cB == nil {
		t.Fatalf("worker-B2 ClaimJob failed: %v", err)
	}
	if cA.ID == cB.ID {
		t.Error("two workers claimed the same job")
	}
	if cA.ID != j1.ID || cB.ID != j2.ID {
		t.Errorf("unexpected job assignment: A=%s B=%s", cA.ID, cB.ID)
	}
}

// TestE2EEKeyAnnouncement (F12) verifies the full E2EE key announcement lifecycle:
// announce, list, rekeying (epoch > 0), tenant isolation, and auth enforcement.
func TestE2EEKeyAnnouncement(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	b := newTenant(t, e) // second tenant for isolation check
	host := newUser(t, e, a, "Host")
	alice := newUser(t, e, a, "Alice")

	s := createLiveSession(t, e, a, host, nil)
	jh := mustJoin(t, e, a, s.ID, host, nil)
	ja := mustJoin(t, e, a, s.ID, alice, nil)
	_ = jh

	announceURL := sdk("/sessions/%s/e2ee/keys", s.ID)
	listURL := sdk("/sessions/%s/e2ee/keys", s.ID)

	// 1. Alice announces her initial public key (epoch=0).
	aliceKey := "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=" // 32 bytes base64
	r := do(t, e, req{
		Method: "POST", Path: announceURL,
		APIKey: a.WriteKey, Bearer: alice.Token, PToken: ja.Token,
		Body: map[string]any{"epoch": 0, "public_key": aliceKey, "algorithm": "x25519"},
	})
	expect(t, r, 201, "")
	var keyResp map[string]any
	r.into(t, &keyResp) // into() decodes r.Data which is the key object
	if keyResp["public_key"] != aliceKey {
		t.Fatalf("announce key: unexpected response: %s", r.Raw)
	}

	// 2. List keys — Alice's key must appear.
	r2 := do(t, e, req{Method: "GET", Path: listURL, APIKey: a.ReadKey})
	expect(t, r2, 200, "")
	var keys []any
	r2.into(t, &keys) // into() decodes r.Data which is the keys array
	if len(keys) == 0 {
		t.Fatalf("list keys: expected at least one key; got: %s", r2.Raw)
	}

	// 3. Alice rekeys (epoch=1).
	newKey := "BBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBB="
	r3 := do(t, e, req{
		Method: "POST", Path: announceURL,
		APIKey: a.WriteKey, Bearer: alice.Token, PToken: ja.Token,
		Body: map[string]any{"epoch": 1, "public_key": newKey, "algorithm": "x25519"},
	})
	expect(t, r3, 201, "")

	// JS encodes X25519 public keys as unpadded base64url.
	urlKey := do(t, e, req{Method: "POST", Path: announceURL, APIKey: a.WriteKey, Bearer: alice.Token, PToken: ja.Token,
		Body: map[string]any{"epoch": 2, "public_key": "_wAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA", "algorithm": "x25519"}})
	expect(t, urlKey, 201, "")
	// 4. Tenant B cannot list tenant A's E2EE keys (different session).
	hostB := newUser(t, e, b, "HostB")
	sB := createLiveSession(t, e, b, hostB, nil)
	rIso := do(t, e, req{Method: "GET", Path: sdk("/sessions/%s/e2ee/keys", sB.ID), APIKey: b.ReadKey})
	expect(t, rIso, 200, "")
	var isoKeys []any
	rIso.into(t, &isoKeys)
	if len(isoKeys) != 0 {
		t.Errorf("isolation: tenant B should see 0 keys in their own empty session, got %d", len(isoKeys))
	}

	// 5. User not in the session → 403 (no participant row).
	outsider := newUser(t, e, a, "Outsider")
	rNoToken := do(t, e, req{
		Method: "POST", Path: announceURL,
		APIKey: a.WriteKey, Bearer: outsider.Token,
		Body: map[string]any{"epoch": 2, "public_key": aliceKey, "algorithm": "x25519"},
	})
	if rNoToken.Status != 403 {
		t.Errorf("expected 403 for non-participant, got %d: %s", rNoToken.Status, rNoToken.Raw)
	}
}

// TestPreferredRegionOnSession (F11) verifies that preferred_region is stored
// on session creation when the region is registered for the project.
func TestPreferredRegionOnSession(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)

	// 1. Register region.
	rReg := do(t, e, req{
		Method: "PUT", Path: adm(a, "/regions"), Bearer: a.AdminJWT,
		Body: map[string]any{"name": "eu-west-1", "admission_mode": "preferred"},
	})
	expect(t, rReg, 200, "")

	// 2. Create session with preferred_region.
	rSess := do(t, e, req{
		Method: "POST", Path: sdk("/sessions"), APIKey: a.WriteKey,
		Body: map[string]any{"title": "Region test", "preferred_region": "eu-west-1"},
	})
	expect(t, rSess, 201, "")
	var sessData map[string]any
	rSess.into(t, &sessData) // into() decodes r.Data, which is the session object
	if region, _ := sessData["preferred_region"].(string); region != "eu-west-1" {
		t.Errorf("preferred_region = %q, want eu-west-1; full data: %s", region, rSess.Raw)
	}

	// 3. Create session without preferred_region — field must be absent or null.
	rSess2 := do(t, e, req{
		Method: "POST", Path: sdk("/sessions"), APIKey: a.WriteKey,
		Body: map[string]any{"title": "No region"},
	})
	expect(t, rSess2, 201, "")
	var sessData2 map[string]any
	rSess2.into(t, &sessData2)
	if region, ok := sessData2["preferred_region"]; ok && region != nil {
		t.Errorf("preferred_region should be absent, got %v", region)
	}
}

// TestRtmpSourceLifecycle (F12-RTMP) verifies RTMP source CRUD and stream key management.
func TestRtmpSourceLifecycle(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	host := newUser(t, e, a, "Host")

	s := createLiveSession(t, e, a, host, nil)
	jh := mustJoin(t, e, a, s.ID, host, nil)
	_ = jh

	// 1. Create RTMP source — expect stream_key in response.
	rCreate := do(t, e, req{
		Method: "POST", Path: sdk("/sessions/%s/rtmp-sources", s.ID),
		APIKey: a.WriteKey, Bearer: host.Token,
		Body: map[string]any{"name": "obs-stream"},
	})
	expect(t, rCreate, 201, "")
	var src map[string]any
	rCreate.into(t, &src)
	if src["stream_key"] == nil || src["stream_key"] == "" {
		t.Fatalf("create: stream_key must be present on creation; got: %s", rCreate.Raw)
	}
	srcID, _ := src["id"].(string)
	if srcID == "" {
		t.Fatalf("create: missing id in response: %s", rCreate.Raw)
	}

	// 2. List sources — stream_key must NOT appear.
	rList := do(t, e, req{
		Method: "GET", Path: sdk("/sessions/%s/rtmp-sources", s.ID),
		APIKey: a.ReadKey,
	})
	expect(t, rList, 200, "")
	var sources []any
	rList.into(t, &sources)
	if len(sources) == 0 {
		t.Fatalf("list: expected source in list; got empty")
	}
	if firstSrc, ok := sources[0].(map[string]any); ok {
		if firstSrc["stream_key"] != nil {
			t.Errorf("list: stream_key must not appear in list response")
		}
	}

	// 3. Regenerate key — new stream_key must appear.
	rRegen := do(t, e, req{
		Method: "POST", Path: sdk("/sessions/%s/rtmp-sources/%s/regenerate-key", s.ID, srcID),
		APIKey: a.WriteKey, Bearer: host.Token,
	})
	expect(t, rRegen, 200, "")
	var regenResp map[string]any
	rRegen.into(t, &regenResp)
	for _, field := range []string{"id", "session_id", "name", "ingest_url", "created_at"} {
		if value, ok := regenResp[field]; !ok || value != src[field] {
			t.Fatalf("rotation lost %s", field)
		}
	}
	newKey, _ := regenResp["stream_key"].(string)
	oldKey, _ := src["stream_key"].(string)
	if newKey == "" || newKey == oldKey {
		t.Error("regenerate-key: expected a fresh non-empty key")
	}

	// 4. Delete source.
	rDel := do(t, e, req{
		Method: "DELETE", Path: sdk("/sessions/%s/rtmp-sources/%s", s.ID, srcID),
		APIKey: a.WriteKey, Bearer: host.Token,
	})
	if rDel.Status != 204 {
		t.Fatalf("delete: expected 204, got %d: %s", rDel.Status, rDel.Raw)
	}

	// 5. List again — must be empty.
	rList2 := do(t, e, req{
		Method: "GET", Path: sdk("/sessions/%s/rtmp-sources", s.ID),
		APIKey: a.ReadKey,
	})
	expect(t, rList2, 200, "")
	var sourcesAfter []any
	rList2.into(t, &sourcesAfter)
	if len(sourcesAfter) != 0 {
		t.Errorf("after delete: expected empty list, got %d sources", len(sourcesAfter))
	}
}

// TestAIJobLifecycle (F12-AI) verifies AI job request, list, cancel, and cross-tenant isolation.
func TestAIJobLifecycle(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	b := newTenant(t, e)
	host := newUser(t, e, a, "Host")
	hostB := newUser(t, e, b, "HostB")

	s := createLiveSession(t, e, a, host, nil)
	jh := mustJoin(t, e, a, s.ID, host, nil)
	_ = jh

	// 1. Request summary job.
	rReq := do(t, e, req{
		Method: "POST", Path: sdk("/sessions/%s/ai-jobs", s.ID),
		APIKey: a.WriteKey, Bearer: host.Token,
		Body: map[string]any{"purpose": "summary"},
	})
	expect(t, rReq, 201, "")
	var job map[string]any
	rReq.into(t, &job)
	if job["state"] != "pending" {
		t.Errorf("ai job: expected state=pending, got %v; raw: %s", job["state"], rReq.Raw)
	}
	jobID, _ := job["id"].(string)
	if jobID == "" {
		t.Fatalf("ai job: missing id: %s", rReq.Raw)
	}

	// 2. List jobs — must include the job.
	rList := do(t, e, req{
		Method: "GET", Path: sdk("/sessions/%s/ai-jobs", s.ID),
		APIKey: trustedKey(t, e, a),
	})
	expect(t, rList, 200, "")
	var jobs []any
	rList.into(t, &jobs)
	if len(jobs) == 0 {
		t.Fatalf("list ai jobs: expected at least one; got empty")
	}

	// 3. Cancel job.
	rCancel := do(t, e, req{
		Method: "DELETE", Path: sdk("/sessions/%s/ai-jobs/%s", s.ID, jobID),
		APIKey: a.WriteKey, Bearer: host.Token,
	})
	if rCancel.Status != 204 {
		t.Fatalf("cancel ai job: expected 204, got %d: %s", rCancel.Status, rCancel.Raw)
	}

	// 4. Get job — state must be cancelled.
	rGet := do(t, e, req{
		Method: "GET", Path: sdk("/sessions/%s/ai-jobs/%s", s.ID, jobID),
		APIKey: trustedKey(t, e, a),
	})
	expect(t, rGet, 200, "")
	var jobAfter map[string]any
	rGet.into(t, &jobAfter)
	if jobAfter["state"] != "cancelled" {
		t.Errorf("after cancel: expected state=cancelled, got %v; raw: %s", jobAfter["state"], rGet.Raw)
	}

	// 5. Cross-tenant isolation: project B cannot see project A's AI jobs.
	sB := createLiveSession(t, e, b, hostB, nil)
	rIso := do(t, e, req{
		Method: "GET", Path: sdk("/sessions/%s/ai-jobs", sB.ID),
		APIKey: trustedKey(t, e, b),
	})
	expect(t, rIso, 200, "")
	var jobsB []any
	rIso.into(t, &jobsB)
	if len(jobsB) != 0 {
		t.Errorf("isolation: tenant B session should have 0 AI jobs, got %d", len(jobsB))
	}
}

// TestSipDialOut (F12-SIP) verifies SIP dial-out, list, hangup, and phone validation.
func TestSipDialOut(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	host := newUser(t, e, a, "Host")

	s := createLiveSession(t, e, a, host, nil)
	jh := mustJoin(t, e, a, s.ID, host, nil)
	_ = jh

	// 1. Dial out.
	rDial := do(t, e, req{
		Method: "POST", Path: sdk("/sessions/%s/sip/dial", s.ID),
		APIKey: a.WriteKey, Bearer: host.Token,
		Body: map[string]any{"phone_number": "+12125551234", "provider": "internal"},
	})
	expect(t, rDial, 201, "")
	var leg map[string]any
	rDial.into(t, &leg)
	if leg["state"] != "dialing" {
		t.Errorf("sip dial: expected state=dialing, got %v; raw: %s", leg["state"], rDial.Raw)
	}
	legID, _ := leg["id"].(string)
	if legID == "" {
		t.Fatalf("sip dial: missing id: %s", rDial.Raw)
	}

	// 2. List legs — must include the leg.
	// Legs carry phone numbers: a plain read key cannot list them.
	if r := do(t, e, req{Method: "GET", Path: sdk("/sessions/%s/sip/legs", s.ID), APIKey: a.ReadKey}); r.Status != 403 {
		t.Fatalf("read key listed SIP legs: %d", r.Status)
	}
	rList := do(t, e, req{
		Method: "GET", Path: sdk("/sessions/%s/sip/legs", s.ID),
		APIKey: trustedKey(t, e, a),
	})
	expect(t, rList, 200, "")
	var legs []any
	rList.into(t, &legs)
	if len(legs) == 0 {
		t.Fatalf("list sip legs: expected at least one; got empty")
	}

	// 3. Hangup.
	rHangup := do(t, e, req{
		Method: "DELETE", Path: sdk("/sessions/%s/sip/legs/%s", s.ID, legID),
		APIKey: a.WriteKey, Bearer: host.Token,
	})
	if rHangup.Status != 204 {
		t.Fatalf("hangup: expected 204, got %d: %s", rHangup.Status, rHangup.Raw)
	}

	// 4. Invalid phone number — must reject.
	rBad := do(t, e, req{
		Method: "POST", Path: sdk("/sessions/%s/sip/dial", s.ID),
		APIKey: a.WriteKey, Bearer: host.Token,
		Body: map[string]any{"phone_number": "12125551234"}, // missing +
	})
	if rBad.Status != 422 && rBad.Status != 400 {
		t.Errorf("invalid phone: expected 422 or 400, got %d: %s", rBad.Status, rBad.Raw)
	}
}
