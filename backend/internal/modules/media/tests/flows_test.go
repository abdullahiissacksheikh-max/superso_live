package tests

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	mediaService "superso.io/core/internal/modules/media/service"
)

func TestSessionLifecycle(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	owner, other := newUser(t, e, a, "Owner"), newUser(t, e, a, "Other")

	// Owned session: a stranger cannot start it.
	r := do(t, e, req{Method: "POST", Path: sdk("/sessions"), APIKey: a.WriteKey, Bearer: owner.Token, Body: map[string]any{"title": "Owned"}})
	expect(t, r, 201, "")
	var s sessionDTO
	r.into(t, &s)
	if s.CreatedBy == nil || *s.CreatedBy != owner.ID {
		t.Fatalf("owner not recorded: %s", r.Raw)
	}
	r = do(t, e, req{Method: "POST", Path: sdk("/sessions/%s/start", s.ID), APIKey: a.WriteKey, Bearer: other.Token})
	expect(t, r, 403, "MEDIA_NOT_HOST")
	_, r = join(t, e, a, s.ID, owner, nil)
	expect(t, r, 409, "MEDIA_INVALID_STATE") // not started yet
	r = do(t, e, req{Method: "POST", Path: sdk("/sessions/%s/start", s.ID), APIKey: a.WriteKey, Bearer: owner.Token})
	expect(t, r, 200, "")
	r = do(t, e, req{Method: "POST", Path: sdk("/sessions/%s/start", s.ID), APIKey: a.WriteKey, Bearer: owner.Token})
	expect(t, r, 200, "") // idempotent
	mustJoin(t, e, a, s.ID, owner, nil)

	// Validation.
	r = do(t, e, req{Method: "POST", Path: sdk("/sessions"), APIKey: a.WriteKey, Body: map[string]any{"title": ""}})
	expect(t, r, 422, "MEDIA_VALIDATION_FAILED")
	r = do(t, e, req{Method: "POST", Path: sdk("/sessions"), APIKey: a.WriteKey, Body: map[string]any{"title": "x", "visibility": "password_protected"}})
	expect(t, r, 422, "MEDIA_VALIDATION_FAILED")

	// Update (host).
	r = do(t, e, req{Method: "PATCH", Path: sdk("/sessions/%s", s.ID), APIKey: a.WriteKey, Bearer: owner.Token, Body: map[string]any{"room_locked": true, "title": "Renamed"}})
	expect(t, r, 200, "")
	if !strings.Contains(r.Raw, `"room_locked":true`) || !strings.Contains(r.Raw, "Renamed") {
		t.Fatalf("patch not applied: %s", r.Raw)
	}
	_, r = join(t, e, a, s.ID, other, nil)
	expect(t, r, 403, "MEDIA_ROOM_LOCKED")
	if !e.events.waitEvent(s.ID, "session_updated", time2s) {
		t.Fatal("session_updated not emitted")
	}

	// End: idempotent; restart refused; join refused; archive & purge (admin).
	r = do(t, e, req{Method: "POST", Path: sdk("/sessions/%s/end", s.ID), APIKey: a.WriteKey, Bearer: owner.Token})
	expect(t, r, 200, "")
	r.into(t, &s)
	if s.Status != "ended" || s.EndedReason == nil || *s.EndedReason != "host_ended" {
		t.Fatalf("bad end state: %+v", s)
	}
	r = do(t, e, req{Method: "POST", Path: sdk("/sessions/%s/end", s.ID), APIKey: a.WriteKey, Bearer: owner.Token})
	expect(t, r, 200, "")
	r = do(t, e, req{Method: "POST", Path: sdk("/sessions/%s/start", s.ID), APIKey: a.WriteKey, Bearer: owner.Token})
	expect(t, r, 409, "MEDIA_SESSION_ENDED")
	_, r = join(t, e, a, s.ID, owner, nil)
	expect(t, r, 409, "MEDIA_SESSION_ENDED")
	r = do(t, e, req{Method: "DELETE", Path: adm(a, "/sessions/%s/purge", createLiveSession(t, e, a, nil, nil).ID), Bearer: a.AdminJWT})
	expect(t, r, 409, "MEDIA_INVALID_STATE") // live session cannot be purged
	r = do(t, e, req{Method: "POST", Path: adm(a, "/sessions/%s/archive", s.ID), Bearer: a.AdminJWT})
	expect(t, r, 200, "")
	r = do(t, e, req{Method: "DELETE", Path: adm(a, "/sessions/%s/purge", s.ID), Bearer: a.AdminJWT})
	expect(t, r, 200, "")
	r = do(t, e, req{Method: "GET", Path: sdk("/sessions/%s", s.ID), APIKey: a.ReadKey})
	expect(t, r, 404, "MEDIA_SESSION_NOT_FOUND")
	// Audit trail survives the purge.
	r = do(t, e, req{Method: "GET", Path: adm(a, "/audit?event_type=session.purged"), Bearer: a.AdminJWT})
	expect(t, r, 200, "")
	var l listDTO
	r.into(t, &l)
	if l.Total < 1 {
		t.Fatalf("purge not audited: %s", r.Raw)
	}

	for _, ev := range []string{"session_started", "session_ended", "session_archived"} {
		if !e.events.waitEvent(s.ID, ev, time2s) {
			t.Fatalf("event %s not emitted", ev)
		}
	}

	// Cancel a scheduled session.
	r = do(t, e, req{Method: "POST", Path: sdk("/sessions"), APIKey: a.WriteKey, Body: map[string]any{"title": "Later"}})
	var s3 sessionDTO
	r.into(t, &s3)
	r = do(t, e, req{Method: "DELETE", Path: adm(a, "/sessions/%s", s3.ID), Bearer: a.AdminJWT})
	expect(t, r, 200, "")
	if !strings.Contains(r.Raw, `"status":"cancelled"`) {
		t.Fatalf("not cancelled: %s", r.Raw)
	}
}

func TestAccessRules(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	owner, u := newUser(t, e, a, "Owner"), newUser(t, e, a, "U")
	// Password protected.
	s := createLiveSession(t, e, a, owner, map[string]any{"visibility": "password_protected", "password": "s3cret!"})
	_, r := join(t, e, a, s.ID, u, nil)
	expect(t, r, 403, "MEDIA_INVALID_PASSWORD")
	_, r = join(t, e, a, s.ID, u, map[string]any{"password": "wrong"})
	expect(t, r, 403, "MEDIA_INVALID_PASSWORD")
	mustJoin(t, e, a, s.ID, u, map[string]any{"password": "s3cret!"})
	mustJoin(t, e, a, s.ID, owner, nil) // owner needs no password
	// Private: join token.
	p := createLiveSession(t, e, a, owner, map[string]any{"visibility": "private"})
	_, r = join(t, e, a, p.ID, u, nil)
	expect(t, r, 403, "MEDIA_FORBIDDEN")
	mustJoin(t, e, a, p.ID, u, map[string]any{"join_token": *p.JoinToken})
	// Guests disabled.
	g := createLiveSession(t, e, a, owner, map[string]any{"guest_allowed": false})
	_, r = join(t, e, a, g.ID, nil, nil)
	expect(t, r, 403, "MEDIA_GUESTS_NOT_ALLOWED")
	// Media disabled for the project.
	r = do(t, e, req{Method: "PUT", Path: adm(a, "/settings"), Bearer: a.AdminJWT, Body: map[string]any{"enabled": false}})
	expect(t, r, 200, "")
	r = do(t, e, req{Method: "POST", Path: sdk("/sessions"), APIKey: a.WriteKey, Body: map[string]any{"title": "x"}})
	expect(t, r, 403, "MEDIA_DISABLED")
	_, r = join(t, e, a, s.ID, newUser(t, e, a, "Late"), map[string]any{"password": "s3cret!"})
	expect(t, r, 403, "MEDIA_DISABLED")
	r = do(t, e, req{Method: "PUT", Path: adm(a, "/settings"), Bearer: a.AdminJWT, Body: map[string]any{"enabled": true, "max_sessions": 1}})
	expect(t, r, 200, "")
	// max_sessions: the tenant already has live sessions, so a new start is refused.
	r = do(t, e, req{Method: "POST", Path: sdk("/sessions"), APIKey: a.WriteKey, Body: map[string]any{"title": "y"}})
	var y sessionDTO
	r.into(t, &y)
	r = do(t, e, req{Method: "POST", Path: sdk("/sessions/%s/start", y.ID), APIKey: a.WriteKey})
	expect(t, r, 409, "MEDIA_SESSION_LIMIT_REACHED")
}

func TestWaitingRoom(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	host, stu, bad, rej := newUser(t, e, a, "Host"), newUser(t, e, a, "Student"), newUser(t, e, a, "Bad"), newUser(t, e, a, "Rejected")
	s := createLiveSession(t, e, a, host, map[string]any{"waiting_room": true})
	jh := mustJoin(t, e, a, s.ID, host, nil)
	if jh.Admission != "admitted" {
		t.Fatal("host must bypass the waiting room")
	}
	js := mustJoin(t, e, a, s.ID, stu, nil)
	if js.Admission != "waiting" || js.WaitingEntry == nil {
		t.Fatalf("student not waiting: %+v", js)
	}
	// Not admitted → cannot signal (token or implicit join).
	if st := wsStatus(t, e, "/v1/media/signal?session_id="+s.ID.String()+"&role=subscriber&api_key="+a.ReadKey+"&participant_token="+js.Token); st != 403 {
		t.Fatalf("waiting participant reached signaling: %d", st)
	}
	if st := wsStatus(t, e, "/v1/media/signal?session_id="+s.ID.String()+"&role=subscriber&api_key="+a.ReadKey+"&token="+stu.Token); st != 403 {
		t.Fatalf("implicit join bypassed the waiting room: %d", st)
	}
	// Student can read own entry; another participant cannot.
	r := do(t, e, req{Method: "GET", Path: sdk("/sessions/%s/waiting-room/%s", s.ID, js.WaitingEntry.ID), APIKey: a.ReadKey, PToken: js.Token})
	expect(t, r, 200, "")
	jb := mustJoin(t, e, a, s.ID, bad, nil)
	r = do(t, e, req{Method: "GET", Path: sdk("/sessions/%s/waiting-room/%s", s.ID, js.WaitingEntry.ID), APIKey: a.ReadKey, PToken: jb.Token})
	expect(t, r, 404, "MEDIA_WAITING_ENTRY_NOT_FOUND")
	// Waiting participants cannot admit themselves or see the queue.
	r = do(t, e, req{Method: "POST", Path: sdk("/sessions/%s/waiting-room/%s/admit", s.ID, js.WaitingEntry.ID), APIKey: a.WriteKey, Bearer: stu.Token})
	expect(t, r, 403, "MEDIA_NOT_HOST")
	// Host sees the queue (with participant), admits.
	r = do(t, e, req{Method: "GET", Path: sdk("/sessions/%s/waiting-room/queue", s.ID), APIKey: a.ReadKey, Bearer: host.Token})
	expect(t, r, 200, "")
	if !strings.Contains(r.Raw, js.Participant.ID.String()) || !strings.Contains(r.Raw, `"participant":`) {
		t.Fatalf("queue missing student: %s", r.Raw)
	}
	r = do(t, e, req{Method: "POST", Path: sdk("/sessions/%s/waiting-room/%s/admit", s.ID, js.WaitingEntry.ID), APIKey: a.WriteKey, Bearer: host.Token})
	expect(t, r, 200, "")
	r = do(t, e, req{Method: "POST", Path: sdk("/sessions/%s/waiting-room/%s/admit", s.ID, js.WaitingEntry.ID), APIKey: a.WriteKey, Bearer: host.Token})
	expect(t, r, 409, "MEDIA_CONFLICT")
	if !e.events.waitEvent(s.ID, "waiting.admitted", time2s) {
		t.Fatal("waiting.admitted not emitted")
	}
	again := mustJoin(t, e, a, s.ID, stu, nil)
	if again.Admission != "admitted" {
		t.Fatal("admitted student must not wait again")
	}
	// Reject: rejoining waits again (no bypass).
	jr := mustJoin(t, e, a, s.ID, rej, nil)
	r = do(t, e, req{Method: "POST", Path: sdk("/sessions/%s/waiting-room/%s/reject", s.ID, jr.WaitingEntry.ID), APIKey: a.WriteKey, Bearer: host.Token})
	expect(t, r, 200, "")
	jr2 := mustJoin(t, e, a, s.ID, rej, nil)
	if jr2.Admission != "waiting" {
		t.Fatal("rejected participant bypassed the waiting room")
	}
	// Ban: permanent for the session, cannot be bypassed via token resume.
	r = do(t, e, req{Method: "POST", Path: sdk("/sessions/%s/waiting-room/%s/ban", s.ID, jb.WaitingEntry.ID), APIKey: a.WriteKey, Bearer: host.Token, Body: map[string]any{"reason": "abuse"}})
	expect(t, r, 200, "")
	_, r = join(t, e, a, s.ID, bad, nil)
	expect(t, r, 403, "MEDIA_BANNED")
	_, r = join(t, e, a, s.ID, nil, map[string]any{"participant_token": jb.Token})
	expect(t, r, 403, "MEDIA_BANNED")
	// Admit-all.
	r = do(t, e, req{Method: "POST", Path: sdk("/sessions/%s/waiting-room/admit-all", s.ID), APIKey: a.WriteKey, Bearer: host.Token})
	expect(t, r, 200, "")
	if !strings.Contains(r.Raw, `"admitted":1`) {
		t.Fatalf("admit-all: %s", r.Raw)
	}
	for _, ev := range []string{"waiting.participant_joined", "waiting.rejected", "waiting.banned"} {
		if !e.events.waitEvent(s.ID, ev, time2s) {
			t.Fatalf("event %s not emitted", ev)
		}
	}
	// Audit rows exist for every decision.
	r = do(t, e, req{Method: "GET", Path: adm(a, "/audit?session_id=%s", s.ID), Bearer: a.AdminJWT})
	for _, ev := range []string{"waiting.admit", "waiting.reject", "waiting.ban", "waiting.enqueued"} {
		if !strings.Contains(r.Raw, ev) {
			t.Fatalf("audit missing %s: %s", ev, r.Raw)
		}
	}
}

func TestBreakoutRooms(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	host, u := newUser(t, e, a, "Host"), newUser(t, e, a, "U")
	s := createLiveSession(t, e, a, host, nil)
	mustJoin(t, e, a, s.ID, host, nil)
	ju := mustJoin(t, e, a, s.ID, u, nil)
	other := createLiveSession(t, e, a, host, nil)
	mustJoin(t, e, a, other.ID, host, nil)

	r := do(t, e, req{Method: "POST", Path: sdk("/sessions/%s/breakout-rooms", s.ID), APIKey: a.WriteKey, Bearer: u.Token, Body: map[string]any{"title": "x"}})
	expect(t, r, 403, "MEDIA_NOT_HOST")
	r = do(t, e, req{Method: "POST", Path: sdk("/sessions/%s/breakout-rooms", s.ID), APIKey: a.WriteKey, Bearer: host.Token, Body: map[string]any{"title": ""}})
	expect(t, r, 422, "MEDIA_VALIDATION_FAILED")
	r = do(t, e, req{Method: "POST", Path: sdk("/sessions/%s/breakout-rooms", s.ID), APIKey: a.WriteKey, Bearer: host.Token, Body: map[string]any{"title": "Room A"}})
	expect(t, r, 201, "")
	var room struct {
		ID uuid.UUID `json:"id"`
	}
	r.into(t, &room)
	// A room of session s is not reachable through another session (breakout spoofing).
	r = do(t, e, req{Method: "POST", Path: sdk("/sessions/%s/breakout-rooms/%s/close", other.ID, room.ID), APIKey: a.WriteKey, Bearer: host.Token})
	expect(t, r, 404, "MEDIA_BREAKOUT_NOT_FOUND")
	r = do(t, e, req{Method: "PATCH", Path: sdk("/sessions/%s/breakout-rooms/%s", s.ID, room.ID), APIKey: a.WriteKey, Bearer: host.Token, Body: map[string]any{"title": "Room A1"}})
	expect(t, r, 200, "")
	r = do(t, e, req{Method: "POST", Path: sdk("/sessions/%s/breakout-rooms/%s/participants/%s/move", s.ID, room.ID, ju.Participant.ID), APIKey: a.WriteKey, Bearer: host.Token})
	expect(t, r, 200, "")
	r = do(t, e, req{Method: "GET", Path: sdk("/sessions/%s/breakout-rooms/%s", s.ID, room.ID), APIKey: a.ReadKey})
	if !strings.Contains(r.Raw, ju.Participant.ID.String()) || !strings.Contains(r.Raw, `"participant_count":1`) {
		t.Fatalf("member not listed: %s", r.Raw)
	}
	// The assigned participant can only connect to its breakout room.
	if st := wsStatus(t, e, "/v1/media/signal?session_id="+s.ID.String()+"&role=subscriber&api_key="+a.ReadKey+"&participant_token="+ju.Token); st != 409 {
		t.Fatalf("assigned participant connected to the main room: %d", st)
	}
	jj := mustJoin(t, e, a, s.ID, u, nil)
	if jj.BreakoutRoomID == nil || *jj.BreakoutRoomID != room.ID {
		t.Fatal("join does not report the breakout assignment")
	}
	// Cannot delete a room with members; return, then close and delete.
	r = do(t, e, req{Method: "DELETE", Path: sdk("/sessions/%s/breakout-rooms/%s", s.ID, room.ID), APIKey: a.WriteKey, Bearer: host.Token})
	expect(t, r, 409, "MEDIA_CONFLICT")
	r = do(t, e, req{Method: "POST", Path: sdk("/sessions/%s/breakout-rooms/participants/%s/return", s.ID, ju.Participant.ID), APIKey: a.WriteKey, Bearer: host.Token})
	expect(t, r, 200, "")
	r = do(t, e, req{Method: "POST", Path: sdk("/sessions/%s/breakout-rooms/participants/%s/return", s.ID, ju.Participant.ID), APIKey: a.WriteKey, Bearer: host.Token})
	expect(t, r, 409, "MEDIA_INVALID_STATE")
	r = do(t, e, req{Method: "POST", Path: sdk("/sessions/%s/breakout-rooms/%s/participants/%s/move", s.ID, room.ID, ju.Participant.ID), APIKey: a.WriteKey, Bearer: host.Token})
	expect(t, r, 200, "")
	r = do(t, e, req{Method: "POST", Path: sdk("/sessions/%s/breakout-rooms/close-all", s.ID), APIKey: a.WriteKey, Bearer: host.Token})
	expect(t, r, 200, "")
	r = do(t, e, req{Method: "POST", Path: sdk("/sessions/%s/breakout-rooms/%s/participants/%s/move", s.ID, room.ID, ju.Participant.ID), APIKey: a.WriteKey, Bearer: host.Token})
	expect(t, r, 409, "MEDIA_INVALID_STATE") // closed room
	r = do(t, e, req{Method: "DELETE", Path: sdk("/sessions/%s/breakout-rooms/%s", s.ID, room.ID), APIKey: a.WriteKey, Bearer: host.Token})
	expect(t, r, 200, "")
	for _, ev := range []string{"breakout.created", "breakout.updated", "breakout.participant_joined", "breakout.participant_left", "breakout.closed", "breakout.deleted"} {
		if !e.events.waitEvent(s.ID, ev, time2s) {
			t.Fatalf("event %s not emitted", ev)
		}
	}
}

func TestStageMediaStateAndForceMute(t *testing.T) {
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
	// Webinar: audience cannot publish.
	if st := wsStatus(t, e, "/v1/media/signal?session_id="+s.ID.String()+"&role=publisher&api_key="+a.ReadKey+"&participant_token="+ju.Token); st != 403 {
		t.Fatalf("webinar audience got a publisher connection: %d", st)
	}
	expect(t, self("request-stage", map[string]any{"reason": "question"}), 200, "")
	expect(t, self("request-stage", nil), 200, "") // re-request is idempotent
	expect(t, self("cancel-request", map[string]any{"request_type": "speaking"}), 422, "MEDIA_VALIDATION_FAILED")
	r := do(t, e, req{Method: "GET", Path: sdk("/sessions/%s/permission-requests", s.ID), APIKey: a.ReadKey, Bearer: host.Token})
	if !strings.Contains(r.Raw, `"request_type":"stage"`) || !strings.Contains(r.Raw, `"total":1`) {
		t.Fatalf("pending request missing: %s", r.Raw)
	}
	expect(t, moderate(t, e, a, s.ID, pid, host, "approve-stage", nil), 200, "")
	expect(t, moderate(t, e, a, s.ID, pid, host, "approve-stage", nil), 409, "MEDIA_INVALID_STATE")
	if st := wsStatus(t, e, "/v1/media/signal?session_id="+s.ID.String()+"&role=publisher&api_key="+a.ReadKey+"&participant_token="+ju.Token); st != 101 {
		t.Fatalf("approved participant cannot publish: %d", st)
	}
	// Force mute: the participant cannot re-enable the microphone.
	expect(t, moderate(t, e, a, s.ID, pid, host, "force-mute", nil), 200, "")
	r = do(t, e, req{Method: "PATCH", Path: sdk("/sessions/%s/participants/%s/media-state", s.ID, pid), APIKey: a.WriteKey, PToken: ju.Token, Body: map[string]any{"microphone_enabled": true}})
	expect(t, r, 403, "MEDIA_FORBIDDEN")
	expect(t, moderate(t, e, a, s.ID, pid, host, "unmute", nil), 409, "MEDIA_INVALID_STATE")
	expect(t, moderate(t, e, a, s.ID, pid, host, "clear-force-mute", nil), 200, "")
	r = do(t, e, req{Method: "PATCH", Path: sdk("/sessions/%s/participants/%s/media-state", s.ID, pid), APIKey: a.WriteKey, PToken: ju.Token, Body: map[string]any{"microphone_enabled": true, "camera_enabled": true}})
	expect(t, r, 200, "")
	var p participantDTO
	r.into(t, &p)
	if !p.MicrophoneEnabled || p.IsMuted || !p.CameraEnabled {
		t.Fatalf("self-unmute not applied: %+v", p)
	}
	// Camera revoked → cannot enable camera.
	expect(t, moderate(t, e, a, s.ID, pid, host, "revoke-camera", nil), 200, "")
	r = do(t, e, req{Method: "PATCH", Path: sdk("/sessions/%s/participants/%s/media-state", s.ID, pid), APIKey: a.WriteKey, PToken: ju.Token, Body: map[string]any{"camera_enabled": true}})
	expect(t, r, 403, "MEDIA_FORBIDDEN")
	expect(t, self("request-camera", nil), 200, "")
	expect(t, moderate(t, e, a, s.ID, pid, host, "reject-camera", nil), 200, "")
	expect(t, moderate(t, e, a, s.ID, pid, host, "reject-camera", nil), 404, "MEDIA_REQUEST_NOT_FOUND")
	// Screen in a webinar requires a grant.
	r = do(t, e, req{Method: "PATCH", Path: sdk("/sessions/%s/participants/%s/media-state", s.ID, pid), APIKey: a.WriteKey, PToken: ju.Token, Body: map[string]any{"screen_share_active": true}})
	expect(t, r, 403, "MEDIA_FORBIDDEN")
	expect(t, self("request-screen", nil), 200, "")
	expect(t, moderate(t, e, a, s.ID, pid, host, "approve-screen", nil), 200, "")
	r = do(t, e, req{Method: "PATCH", Path: sdk("/sessions/%s/participants/%s/media-state", s.ID, pid), APIKey: a.WriteKey, PToken: ju.Token, Body: map[string]any{"screen_share_active": true}})
	expect(t, r, 200, "")
	// Demote → stage left, publish revoked.
	expect(t, moderate(t, e, a, s.ID, pid, host, "remove-from-stage", nil), 200, "")
	// Permission audit trail contains every change.
	r = do(t, e, req{Method: "GET", Path: sdk("/sessions/%s/permission-audit?limit=100", s.ID), APIKey: a.ReadKey, Bearer: host.Token})
	for _, act := range []string{"request-stage", "approve-stage", "force-mute", "revoke-camera", "approve-screen", "remove-from-stage"} {
		if !strings.Contains(r.Raw, `"action":"`+act+`"`) {
			t.Fatalf("permission audit missing %s", act)
		}
	}
	for _, ev := range []string{"participant_requested_stage", "participant_stage_approved", "participant_force_muted",
		"participant_force_mute_cleared", "camera_permission_revoked", "camera_permission_rejected", "screen_permission_granted",
		"participant_removed_stage", "participant_media_state_changed", "participant_unmuted"} {
		if !e.events.waitEvent(s.ID, ev, time2s) {
			t.Fatalf("event %s not emitted", ev)
		}
	}
	// Event payloads never carry private fields.
	for _, ev := range e.events.of(s.ID, "") {
		b, _ := json.Marshal(ev.Data)
		if strings.Contains(string(b), "ip_address") || strings.Contains(string(b), "user_agent") {
			t.Fatalf("event %s leaks private data: %s", ev.Event, b)
		}
		if ev.Data["session_id"] == nil {
			t.Fatalf("event %s without session_id", ev.Event)
		}
	}
}

func TestSpeakerQueueAndAttendance(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	host, u1, u2 := newUser(t, e, a, "Host"), newUser(t, e, a, "U1"), newUser(t, e, a, "U2")
	s := createLiveSession(t, e, a, host, map[string]any{"session_mode": "classroom"})
	mustJoin(t, e, a, s.ID, host, nil)
	j1, j2 := mustJoin(t, e, a, s.ID, u1, nil), mustJoin(t, e, a, s.ID, u2, nil)
	q := func(token string, pid uuid.UUID) *resp {
		return do(t, e, req{Method: "POST", Path: sdk("/sessions/%s/speaker-queue", s.ID), APIKey: a.WriteKey, PToken: token, Body: map[string]any{"participant_id": pid}})
	}
	expect(t, q(j1.Token, j1.Participant.ID), 201, "")
	expect(t, q(j1.Token, j1.Participant.ID), 201, "") // idempotent
	expect(t, q(j2.Token, j2.Participant.ID), 201, "")
	r := do(t, e, req{Method: "GET", Path: sdk("/sessions/%s/speaker-queue", s.ID), APIKey: a.ReadKey})
	var sq struct {
		Entries []struct {
			ID            uuid.UUID `json:"id"`
			ParticipantID uuid.UUID `json:"participant_id"`
			Position      int       `json:"position"`
			Status        string    `json:"status"`
		} `json:"entries"`
		Total int `json:"total"`
	}
	r.into(t, &sq)
	if sq.Total != 2 || sq.Entries[0].ParticipantID != j1.Participant.ID {
		t.Fatalf("queue order wrong: %s", r.Raw)
	}
	// Priority bump puts u2 first; participants cannot manage the queue.
	r = do(t, e, req{Method: "PATCH", Path: sdk("/sessions/%s/speaker-queue/entries/%s/priority", s.ID, sq.Entries[1].ID), APIKey: a.WriteKey, Bearer: u1.Token, Body: map[string]any{"priority": 5}})
	expect(t, r, 403, "MEDIA_NOT_HOST")
	r = do(t, e, req{Method: "PATCH", Path: sdk("/sessions/%s/speaker-queue/entries/%s/priority", s.ID, sq.Entries[1].ID), APIKey: a.WriteKey, Bearer: host.Token, Body: map[string]any{"priority": 5}})
	expect(t, r, 200, "")
	r = do(t, e, req{Method: "POST", Path: sdk("/sessions/%s/speaker-queue/promote", s.ID), APIKey: a.WriteKey, Bearer: host.Token})
	expect(t, r, 200, "")
	if !strings.Contains(r.Raw, j2.Participant.ID.String()) || !strings.Contains(r.Raw, `"status":"speaking"`) {
		t.Fatalf("wrong speaker promoted: %s", r.Raw)
	}
	// Promote next ends the current speaker's turn.
	r = do(t, e, req{Method: "POST", Path: sdk("/sessions/%s/speaker-queue/promote", s.ID), APIKey: a.WriteKey, Bearer: host.Token})
	expect(t, r, 200, "")
	r = do(t, e, req{Method: "POST", Path: sdk("/sessions/%s/speaker-queue/promote", s.ID), APIKey: a.WriteKey, Bearer: host.Token})
	expect(t, r, 409, "MEDIA_INVALID_STATE")
	// Leave by self; other participant cannot remove someone else.
	r = do(t, e, req{Method: "DELETE", Path: sdk("/sessions/%s/speaker-queue/%s", s.ID, j1.Participant.ID), APIKey: a.WriteKey, PToken: j2.Token})
	expect(t, r, 403, "MEDIA_PARTICIPANT_MISMATCH")
	r = do(t, e, req{Method: "DELETE", Path: sdk("/sessions/%s/speaker-queue/%s", s.ID, j1.Participant.ID), APIKey: a.WriteKey, PToken: j1.Token})
	expect(t, r, 200, "")
	// Attendance is host-only.
	r = do(t, e, req{Method: "GET", Path: sdk("/sessions/%s/attendance", s.ID), APIKey: a.ReadKey, Bearer: u1.Token})
	expect(t, r, 403, "MEDIA_NOT_HOST")
	r = do(t, e, req{Method: "GET", Path: sdk("/sessions/%s/attendance", s.ID), APIKey: a.ReadKey, Bearer: host.Token})
	expect(t, r, 200, "")
	for _, ev := range []string{"speaker_queue.updated", "speaker_queue.promoted", "speaker_queue.done"} {
		if !e.events.waitEvent(s.ID, ev, time2s) {
			t.Fatalf("event %s not emitted", ev)
		}
	}
}

func TestVoiceRoom(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	host, u, v := newUser(t, e, a, "Host"), newUser(t, e, a, "Listener"), newUser(t, e, a, "V")
	r := do(t, e, req{Method: "POST", Path: sdk("/voice-rooms"), APIKey: a.WriteKey, Bearer: host.Token, Body: map[string]any{"title": "Stage", "room_type": "stage"}})
	expect(t, r, 201, "")
	var vr sessionDTO
	r.into(t, &vr)
	expect(t, do(t, e, req{Method: "POST", Path: sdk("/voice-rooms/%s/start", vr.ID), APIKey: a.WriteKey, Bearer: host.Token}), 200, "")
	jh := mustJoin(t, e, a, vr.ID, host, nil)
	if jh.Participant.VoiceRole == nil || *jh.Participant.VoiceRole != "host" {
		t.Fatalf("creator is not voice host: %+v", jh.Participant)
	}
	r = do(t, e, req{Method: "POST", Path: sdk("/voice-rooms/%s/join", vr.ID), APIKey: a.WriteKey, Bearer: u.Token})
	expect(t, r, 200, "")
	var ju joinDTO
	r.into(t, &ju)
	if ju.Participant.VoiceRole == nil || *ju.Participant.VoiceRole != "listener" {
		t.Fatal("stage room joiner must be a listener")
	}
	jv := mustJoin(t, e, a, vr.ID, v, nil)
	// Listener cannot publish until promoted; video sessions are not voice rooms.
	if st := wsStatus(t, e, "/v1/media/signal?session_id="+vr.ID.String()+"&role=publisher&api_key="+a.ReadKey+"&participant_token="+ju.Token); st != 403 {
		t.Fatalf("listener got a publisher connection: %d", st)
	}
	vp := func(actor *endUser, pid uuid.UUID, action string) *resp {
		return do(t, e, req{Method: "POST", Path: sdk("/voice-rooms/%s/participants/%s/%s", vr.ID, pid, action), APIKey: a.WriteKey, Bearer: actor.Token})
	}
	expect(t, vp(u, ju.Participant.ID, "raise-hand"), 200, "")
	expect(t, vp(v, ju.Participant.ID, "raise-hand"), 403, "MEDIA_PARTICIPANT_MISMATCH")
	expect(t, vp(u, ju.Participant.ID, "accept-hand"), 403, "MEDIA_NOT_HOST")
	expect(t, vp(host, ju.Participant.ID, "accept-hand"), 200, "")
	if st := wsStatus(t, e, "/v1/media/signal?session_id="+vr.ID.String()+"&role=publisher&api_key="+a.ReadKey+"&participant_token="+ju.Token); st != 101 {
		t.Fatalf("promoted speaker cannot publish: %d", st)
	}
	expect(t, vp(host, ju.Participant.ID, "mute"), 200, "")
	expect(t, vp(host, jv.Participant.ID, "add-moderator"), 200, "")
	expect(t, vp(v, jh.Participant.ID, "demote"), 403, "MEDIA_INSUFFICIENT_RANK")
	expect(t, vp(v, ju.Participant.ID, "demote"), 200, "")
	expect(t, vp(v, ju.Participant.ID, "add-moderator"), 403, "MEDIA_INSUFFICIENT_RANK")
	// Transfer host (owner only).
	r = do(t, e, req{Method: "POST", Path: sdk("/voice-rooms/%s/transfer-host", vr.ID), APIKey: a.WriteKey, Bearer: v.Token, Body: map[string]any{"participant_id": jv.Participant.ID}})
	expect(t, r, 403, "MEDIA_INSUFFICIENT_RANK")
	r = do(t, e, req{Method: "POST", Path: sdk("/voice-rooms/%s/transfer-host", vr.ID), APIKey: a.WriteKey, Bearer: host.Token, Body: map[string]any{"participant_id": jv.Participant.ID}})
	expect(t, r, 200, "")
	r = do(t, e, req{Method: "GET", Path: sdk("/voice-rooms/%s", vr.ID), APIKey: a.ReadKey})
	if !strings.Contains(r.Raw, jv.Participant.ID.String()) {
		t.Fatalf("host not transferred: %s", r.Raw)
	}
	// A video session id is not a voice room.
	s := createLiveSession(t, e, a, host, nil)
	expect(t, do(t, e, req{Method: "GET", Path: sdk("/voice-rooms/%s", s.ID), APIKey: a.ReadKey}), 404, "MEDIA_SESSION_NOT_FOUND")
	for _, ev := range []string{"voice_room.started", "voice.hand_raised", "voice.speaker_promoted", "voice.muted", "voice.moderator_added", "voice.speaker_removed", "voice.host_changed"} {
		if !e.events.waitEvent(vr.ID, ev, time2s) {
			t.Fatalf("event %s not emitted", ev)
		}
	}
}

// TestEventCatalogue: every event name recorded by the suite is canonical.
func TestEventCatalogue(t *testing.T) {
	e := getEnv(t)
	known := map[string]bool{}
	for _, ev := range mediaService.AllEvents {
		known[ev] = true
	}
	e.events.mu.Lock()
	defer e.events.mu.Unlock()
	for _, ev := range e.events.evs {
		if !known[ev.Event] {
			t.Fatalf("non-canonical event emitted: %s", ev.Event)
		}
	}
}

// TestSweeper: expiry, max duration and host-leave timeout end sessions.
func TestSweeper(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	host, u := newUser(t, e, a, "Host"), newUser(t, e, a, "U")
	ctx := context.Background()
	status := func(id uuid.UUID) (string, string) {
		var st string
		var reason *string
		if err := e.db.QueryRowContext(ctx, `SELECT status, ended_reason FROM live_sessions WHERE id=$1`, id).Scan(&st, &reason); err != nil {
			t.Fatal(err)
		}
		if reason == nil {
			return st, ""
		}
		return st, *reason
	}

	// expires_at passed: live → ended(expired); scheduled → cancelled.
	live := createLiveSession(t, e, a, nil, nil)
	r := do(t, e, req{Method: "POST", Path: sdk("/sessions"), APIKey: a.WriteKey, Body: map[string]any{"title": "later"}})
	var sched sessionDTO
	r.into(t, &sched)
	mustExec(t, e, `UPDATE live_sessions SET expires_at = NOW() - INTERVAL '1 minute' WHERE id IN ($1, $2)`, live.ID, sched.ID)
	e.svcs.Sweep(ctx)
	if st, why := status(live.ID); st != "ended" || why != "expired" {
		t.Fatalf("expired live session: %s/%s", st, why)
	}
	if st, _ := status(sched.ID); st != "cancelled" {
		t.Fatalf("expired scheduled session: %s", st)
	}

	// max_session_duration_sec.
	r = do(t, e, req{Method: "PUT", Path: adm(a, "/settings"), Bearer: a.AdminJWT, Body: map[string]any{"max_session_duration_sec": 60}})
	expect(t, r, 200, "")
	long := createLiveSession(t, e, a, nil, nil)
	mustExec(t, e, `UPDATE live_sessions SET started_at = NOW() - INTERVAL '2 minutes' WHERE id = $1`, long.ID)
	e.svcs.Sweep(ctx)
	if st, why := status(long.ID); st != "ended" || why != "max_duration" {
		t.Fatalf("max duration: %s/%s", st, why)
	}
	r = do(t, e, req{Method: "PUT", Path: adm(a, "/settings"), Bearer: a.AdminJWT, Body: map[string]any{"max_session_duration_sec": 0}})
	expect(t, r, 200, "")

	// Host leaves while a participant stays connected → host_left, then
	// host_leave_timeout after host_leave_timeout_sec.
	s := createLiveSession(t, e, a, host, map[string]any{"host_leave_timeout_sec": 1})
	jh, ju := mustJoin(t, e, a, s.ID, host, nil), mustJoin(t, e, a, s.ID, u, nil)
	hc := dialSignal(t, e, a, s.ID, "subscriber", jh.Token)
	uc := dialSignal(t, e, a, s.ID, "subscriber", ju.Token)
	defer uc.close()
	hc.close()
	if !e.events.waitEvent(s.ID, "host_left", 3*time.Second) {
		t.Fatal("host_left not emitted")
	}
	time.Sleep(1200 * time.Millisecond)
	e.svcs.Sweep(ctx)
	if st, why := status(s.ID); st != "ended" || why != "host_leave_timeout" {
		t.Fatalf("host leave timeout: %s/%s", st, why)
	}
	select {
	case <-uc.closed:
	case <-time.After(3 * time.Second):
		t.Fatal("remaining participant not disconnected when the session ended")
	}
	if code := uc.disconnectCode(); code != "MEDIA_SESSION_ENDED" {
		t.Fatalf("disconnect code %q", code)
	}
}
