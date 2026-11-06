package tests

import (
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"
)

// TestTenantIsolation: Project B credentials can never read or modify
// anything of Project A (contract §3, master command §23).
func TestTenantIsolation(t *testing.T) {
	e := getEnv(t)
	a, b := newTenant(t, e), newTenant(t, e)
	ownerA := newUser(t, e, a, "OwnerA")
	userB := newUser(t, e, b, "UserB")
	sess := createLiveSession(t, e, a, ownerA, nil)
	jo := mustJoin(t, e, a, sess.ID, ownerA, nil)
	room := do(t, e, req{Method: "POST", Path: sdk("/sessions/%s/breakout-rooms", sess.ID), APIKey: a.WriteKey, Bearer: ownerA.Token, Body: map[string]any{"title": "R1"}})
	expect(t, room, 201, "")
	var br struct {
		ID uuid.UUID `json:"id"`
	}
	room.into(t, &br)

	sid, pid := sess.ID, jo.Participant.ID
	reads := []string{
		"/sessions/%s", "/sessions/%s/participants", "/sessions/%s/speakers", "/sessions/%s/timeline",
		"/sessions/%s/tracks", "/sessions/%s/breakout-rooms", "/sessions/%s/speaker-queue",
		"/sessions/%s/waiting-room/queue", "/sessions/%s/attendance", "/sessions/%s/attendance/events",
		"/sessions/%s/permission-requests", "/sessions/%s/permission-audit",
	}
	for _, p := range reads {
		r := do(t, e, req{Method: "GET", Path: sdk(p, sid), APIKey: b.ReadKey, Bearer: userB.Token})
		expect(t, r, 404, "MEDIA_SESSION_NOT_FOUND")
	}
	r := do(t, e, req{Method: "GET", Path: sdk("/sessions/%s/breakout-rooms/%s", sid, br.ID), APIKey: b.ReadKey})
	expect(t, r, 404, "MEDIA_SESSION_NOT_FOUND")
	r = do(t, e, req{Method: "GET", Path: sdk("/participants/%s", pid), APIKey: b.ReadKey})
	expect(t, r, 404, "MEDIA_PARTICIPANT_NOT_FOUND")
	writes := []struct{ m, p string }{
		{"POST", "/sessions/%s/join"}, {"POST", "/sessions/%s/end"}, {"DELETE", "/sessions/%s"},
		{"PATCH", "/sessions/%s"}, {"POST", "/sessions/%s/start"}, {"POST", "/sessions/%s/breakout-rooms"},
		{"POST", "/sessions/%s/speaker-queue"}, {"POST", "/sessions/%s/waiting-room/admit-all"},
	}
	for _, w := range writes {
		r := do(t, e, req{Method: w.m, Path: sdk(w.p, sid), APIKey: b.WriteKey, Bearer: userB.Token, Body: map[string]any{"title": "x", "participant_id": pid}})
		expect(t, r, 404, "MEDIA_SESSION_NOT_FOUND")
	}
	r = do(t, e, req{Method: "POST", Path: sdk("/sessions/%s/participants/%s/kick", sid, pid), APIKey: b.WriteKey, Bearer: userB.Token})
	expect(t, r, 404, "MEDIA_SESSION_NOT_FOUND")
	r = do(t, e, req{Method: "PATCH", Path: sdk("/participants/%s/telemetry", pid), APIKey: b.WriteKey, Body: map[string]any{"rtt_ms": 10}})
	expect(t, r, 404, "MEDIA_PARTICIPANT_NOT_FOUND")
	// A's participant token is useless with B's key.
	r = do(t, e, req{Method: "GET", Path: sdk("/sessions/%s", sid), APIKey: b.ReadKey, PToken: jo.Token})
	expect(t, r, 404, "MEDIA_SESSION_NOT_FOUND")
	// A user token of project A is rejected by project B's key (JWT/project mismatch).
	r = do(t, e, req{Method: "GET", Path: sdk("/sessions"), APIKey: b.ReadKey, Bearer: ownerA.Token})
	expect(t, r, 401, "MEDIA_UNAUTHORIZED")

	// Admin: developer B cannot open project A at all…
	r = do(t, e, req{Method: "GET", Path: adm(a, "/sessions"), Bearer: b.AdminJWT})
	expect(t, r, 403, "MEDIA_PROJECT_ACCESS_DENIED")
	r = do(t, e, req{Method: "POST", Path: adm(a, "/sessions/%s/end", sid), Bearer: b.AdminJWT})
	expect(t, r, 403, "MEDIA_PROJECT_ACCESS_DENIED")
	// …and cannot reach A's session through B's own project path.
	r = do(t, e, req{Method: "GET", Path: adm(b, "/sessions/%s", sid), Bearer: b.AdminJWT})
	expect(t, r, 404, "MEDIA_SESSION_NOT_FOUND")
	r = do(t, e, req{Method: "GET", Path: adm(b, "/participants/%s", pid), Bearer: b.AdminJWT})
	expect(t, r, 404, "MEDIA_PARTICIPANT_NOT_FOUND")
	// Owner A works.
	r = do(t, e, req{Method: "GET", Path: adm(a, "/sessions/%s", sid), Bearer: a.AdminJWT})
	expect(t, r, 200, "")
	// Unauthenticated / malformed.
	r = do(t, e, req{Method: "GET", Path: adm(a, "/sessions")})
	expect(t, r, 401, "")
	r = do(t, e, req{Method: "GET", Path: sdk("/sessions/not-a-uuid"), APIKey: a.ReadKey})
	expect(t, r, 400, "MEDIA_INVALID_REQUEST")
	r = do(t, e, req{Method: "GET", Path: sdk("/sessions")})
	expect(t, r, 401, "")

	// Signaling with B's key to A's session is refused before upgrade.
	st := wsStatus(t, e, "/v1/media/signal?session_id="+sid.String()+"&role=subscriber&api_key="+b.ReadKey)
	if st != 404 {
		t.Fatalf("cross-tenant signaling: expected 404, got %d", st)
	}
}

// TestKeyScopes: settings mutation requires the server (delete) scope;
// read keys cannot mutate.
func TestKeyScopes(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	r := do(t, e, req{Method: "POST", Path: sdk("/sessions"), APIKey: a.ReadKey, Body: map[string]any{"title": "x"}})
	if r.Status != 403 {
		t.Fatalf("read key created a session: %d %s", r.Status, r.Raw)
	}
	r = do(t, e, req{Method: "PUT", Path: sdk("/settings"), APIKey: a.WriteKey, Body: map[string]any{"enabled": false}})
	if r.Status != 403 {
		t.Fatalf("write key changed settings: %d %s", r.Status, r.Raw)
	}
	r = do(t, e, req{Method: "PUT", Path: sdk("/settings"), APIKey: a.DeleteKey, Body: map[string]any{"connection_timeout_sec": 5}})
	expect(t, r, 422, "MEDIA_VALIDATION_FAILED")
	r = do(t, e, req{Method: "PUT", Path: sdk("/settings"), APIKey: a.DeleteKey, Body: map[string]any{"max_sessions": 7}})
	expect(t, r, 200, "")
	if !strings.Contains(r.Raw, `"max_sessions":7`) {
		t.Fatalf("settings not saved: %s", r.Raw)
	}
	if strings.Contains(r.Raw, "simulcast") || strings.Contains(r.Raw, "adaptive_bitrate") {
		t.Fatalf("removed settings still exposed: %s", r.Raw)
	}
}

// TestHostAuthorizationAndRanks: no self-promotion, no moderation of equal or
// higher rank, no granting roles at or above your own.
func TestHostAuthorizationAndRanks(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	owner, mod, u3 := newUser(t, e, a, "Owner"), newUser(t, e, a, "Mod"), newUser(t, e, a, "Three")
	s := createLiveSession(t, e, a, owner, nil)
	jo := mustJoin(t, e, a, s.ID, owner, nil)
	if !jo.Participant.IsHost || jo.Participant.ClassroomRole != "owner" {
		t.Fatalf("owner not host: %+v", jo.Participant)
	}
	jm := mustJoin(t, e, a, s.ID, mod, nil)
	j3 := mustJoin(t, e, a, s.ID, u3, nil)

	// A plain participant cannot moderate or self-promote.
	r := moderate(t, e, a, s.ID, j3.Participant.ID, mod, "mute", nil)
	expect(t, r, 403, "MEDIA_NOT_HOST")
	r = moderate(t, e, a, s.ID, jm.Participant.ID, mod, "assign-role", map[string]any{"role": "moderator"})
	expect(t, r, 403, "MEDIA_NOT_HOST")
	r = moderate(t, e, a, s.ID, jm.Participant.ID, mod, "promote", nil)
	expect(t, r, 403, "MEDIA_NOT_HOST")
	// Moderation needs a user token (API key alone is not a host).
	r = do(t, e, req{Method: "POST", Path: sdk("/sessions/%s/participants/%s/kick", s.ID, j3.Participant.ID), APIKey: a.WriteKey})
	expect(t, r, 401, "MEDIA_UNAUTHORIZED")

	// Owner grants moderator.
	r = moderate(t, e, a, s.ID, jm.Participant.ID, owner, "assign-role", map[string]any{"role": "moderator"})
	expect(t, r, 200, "")
	// Owner cannot grant owner.
	r = moderate(t, e, a, s.ID, j3.Participant.ID, owner, "assign-role", map[string]any{"role": "owner"})
	expect(t, r, 422, "MEDIA_VALIDATION_FAILED")
	// Moderator cannot grant moderator/teacher (>= own rank) nor touch the owner.
	r = moderate(t, e, a, s.ID, j3.Participant.ID, mod, "assign-role", map[string]any{"role": "teacher"})
	expect(t, r, 403, "MEDIA_INSUFFICIENT_RANK")
	r = moderate(t, e, a, s.ID, jo.Participant.ID, mod, "kick", nil)
	expect(t, r, 403, "MEDIA_INSUFFICIENT_RANK")
	r = moderate(t, e, a, s.ID, jo.Participant.ID, mod, "force-mute", nil)
	expect(t, r, 403, "MEDIA_INSUFFICIENT_RANK")
	// Moderator can mute a participant; cannot moderate itself.
	r = moderate(t, e, a, s.ID, j3.Participant.ID, mod, "mute", nil)
	expect(t, r, 200, "")
	r = moderate(t, e, a, s.ID, jm.Participant.ID, mod, "kick", nil)
	expect(t, r, 400, "MEDIA_INVALID_REQUEST")
	// Cross-session target: participant id of another session is not found.
	s2 := createLiveSession(t, e, a, owner, nil)
	mustJoin(t, e, a, s2.ID, owner, nil)
	r = moderate(t, e, a, s2.ID, j3.Participant.ID, owner, "mute", nil)
	expect(t, r, 404, "MEDIA_PARTICIPANT_NOT_FOUND")
}

// TestKickAndBanAreSticky: removed users cannot rejoin, reconnect, or keep
// acting through their participant token.
func TestKickAndBanAreSticky(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	owner, u2, u3 := newUser(t, e, a, "Owner"), newUser(t, e, a, "Kicked"), newUser(t, e, a, "Banned")
	s := createLiveSession(t, e, a, owner, nil)
	mustJoin(t, e, a, s.ID, owner, nil)
	j2 := mustJoin(t, e, a, s.ID, u2, nil)
	j3 := mustJoin(t, e, a, s.ID, u3, nil)

	expect(t, moderate(t, e, a, s.ID, j2.Participant.ID, owner, "kick", map[string]any{"reason": "spam"}), 200, "")
	expect(t, moderate(t, e, a, s.ID, j3.Participant.ID, owner, "ban", nil), 200, "")

	_, r := join(t, e, a, s.ID, u2, nil)
	expect(t, r, 403, "MEDIA_KICKED")
	_, r = join(t, e, a, s.ID, u3, nil)
	expect(t, r, 403, "MEDIA_BANNED")
	_, r = join(t, e, a, s.ID, nil, map[string]any{"participant_token": j3.Token})
	expect(t, r, 403, "MEDIA_BANNED")
	r = do(t, e, req{Method: "POST", Path: sdk("/sessions/%s/participants/%s/request-stage", s.ID, j2.Participant.ID), APIKey: a.WriteKey, PToken: j2.Token})
	expect(t, r, 403, "MEDIA_KICKED")
	for _, tok := range []string{j2.Token, j3.Token} {
		st := wsStatus(t, e, "/v1/media/signal?session_id="+s.ID.String()+"&role=subscriber&api_key="+a.ReadKey+"&participant_token="+tok)
		if st != 403 {
			t.Fatalf("removed participant reached signaling: %d", st)
		}
	}
	if !e.events.waitEvent(s.ID, "participant_kicked", time2s) || !e.events.waitEvent(s.ID, "participant_banned", time2s) {
		t.Fatal("kick/ban events not emitted")
	}
}

// TestParticipantSpoofing: acting as another participant is impossible.
func TestParticipantSpoofing(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	owner, u2, u3 := newUser(t, e, a, "Owner"), newUser(t, e, a, "Two"), newUser(t, e, a, "Three")
	s := createLiveSession(t, e, a, owner, nil)
	mustJoin(t, e, a, s.ID, owner, nil)
	j2 := mustJoin(t, e, a, s.ID, u2, nil)
	j3 := mustJoin(t, e, a, s.ID, u3, nil)
	g := mustJoin(t, e, a, s.ID, nil, map[string]any{"display_name": "Guest"})
	if !g.Participant.IsGuest {
		t.Fatal("guest not flagged")
	}
	target := j3.Participant.ID
	cases := []req{
		{Method: "POST", Path: sdk("/sessions/%s/participants/%s/request-stage", s.ID, target), APIKey: a.WriteKey},
		{Method: "POST", Path: sdk("/sessions/%s/participants/%s/request-stage", s.ID, target), APIKey: a.WriteKey, Bearer: u2.Token},
		{Method: "POST", Path: sdk("/sessions/%s/participants/%s/request-stage", s.ID, target), APIKey: a.WriteKey, PToken: j2.Token},
		{Method: "POST", Path: sdk("/sessions/%s/participants/%s/request-stage", s.ID, target), APIKey: a.WriteKey, PToken: g.Token},
		{Method: "PATCH", Path: sdk("/sessions/%s/participants/%s/media-state", s.ID, target), APIKey: a.WriteKey, PToken: j2.Token, Body: map[string]any{"camera_enabled": true}},
		{Method: "POST", Path: sdk("/sessions/%s/participants/%s/leave", s.ID, target), APIKey: a.WriteKey, PToken: j2.Token},
		{Method: "PATCH", Path: sdk("/participants/%s/telemetry", target), APIKey: a.WriteKey, PToken: j2.Token, Body: map[string]any{"rtt_ms": 1}},
		{Method: "POST", Path: sdk("/sessions/%s/speaker-queue", s.ID), APIKey: a.WriteKey, PToken: j2.Token, Body: map[string]any{"participant_id": target}},
	}
	for i, c := range cases {
		r := do(t, e, c)
		if r.Status != 403 || r.code() != "MEDIA_PARTICIPANT_MISMATCH" {
			t.Fatalf("case %d (%s %s): expected 403 MEDIA_PARTICIPANT_MISMATCH, got %d %s", i, c.Method, c.Path, r.Status, r.Raw)
		}
	}
	// A forged / tampered participant token is rejected.
	bad := g.Token[:len(g.Token)-2] + "xx"
	r := do(t, e, req{Method: "POST", Path: sdk("/sessions/%s/participants/%s/request-stage", s.ID, g.Participant.ID), APIKey: a.WriteKey, PToken: bad})
	expect(t, r, 401, "MEDIA_UNAUTHORIZED")
	// The real owners succeed: user by JWT, guest by token.
	r = do(t, e, req{Method: "POST", Path: sdk("/sessions/%s/participants/%s/request-stage", s.ID, target), APIKey: a.WriteKey, Bearer: u3.Token})
	expect(t, r, 200, "")
	r = do(t, e, req{Method: "POST", Path: sdk("/sessions/%s/participants/%s/request-camera", s.ID, g.Participant.ID), APIKey: a.WriteKey, PToken: g.Token})
	expect(t, r, 409, "MEDIA_INVALID_STATE") // camera already permitted by default
	r = do(t, e, req{Method: "POST", Path: sdk("/sessions/%s/participants/%s/request-stage", s.ID, g.Participant.ID), APIKey: a.WriteKey, PToken: g.Token})
	expect(t, r, 200, "")
	// Guest token resume returns the SAME participant (no duplicate row).
	g2 := mustJoin(t, e, a, s.ID, nil, map[string]any{"participant_token": g.Token})
	if g2.Participant.ID != g.Participant.ID {
		t.Fatal("guest resume created a new participant")
	}
	// A user's second join returns the same row.
	j3b := mustJoin(t, e, a, s.ID, u3, nil)
	if j3b.Participant.ID != j3.Participant.ID {
		t.Fatal("user rejoin created a duplicate participant")
	}
}

// TestPublicViewHidesPrivateFields: SDK responses and realtime payloads never
// expose another participant's email or IP; the Admin API does.
func TestPublicViewHidesPrivateFields(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	owner := newUser(t, e, a, "Owner")
	s := createLiveSession(t, e, a, owner, nil)
	mustJoin(t, e, a, s.ID, owner, nil)
	r := do(t, e, req{Method: "GET", Path: sdk("/sessions/%s/participants", s.ID), APIKey: a.ReadKey})
	expect(t, r, 200, "")
	if strings.Contains(r.Raw, "ip_address") || strings.Contains(r.Raw, "user_agent") || strings.Contains(r.Raw, `"email"`) {
		t.Fatalf("SDK leaked private fields: %s", r.Raw)
	}
	r = do(t, e, req{Method: "GET", Path: adm(a, "/sessions/%s/participants", s.ID), Bearer: a.AdminJWT})
	expect(t, r, 200, "")
	if !strings.Contains(r.Raw, "ip_address") {
		t.Fatalf("admin view missing private fields: %s", r.Raw)
	}
	// join_token is an invite secret: hidden from non-owners.
	other := newUser(t, e, a, "Other")
	r = do(t, e, req{Method: "GET", Path: sdk("/sessions/%s", s.ID), APIKey: a.ReadKey, Bearer: other.Token})
	if strings.Contains(r.Raw, "join_token") {
		t.Fatalf("join_token leaked to a non-owner: %s", r.Raw)
	}
	r = do(t, e, req{Method: "GET", Path: sdk("/sessions/%s", s.ID), APIKey: a.ReadKey, Bearer: owner.Token})
	if !strings.Contains(r.Raw, "join_token") {
		t.Fatalf("owner cannot see join_token: %s", r.Raw)
	}
	// Internal errors never leak SQL: malformed JSON → 400 with a clean message.
	hr, _ := http.NewRequest("POST", e.base+sdk("/sessions"), strings.NewReader("{bad json"))
	hr.Header.Set("x-api-key", a.WriteKey)
	hr.Header.Set("Content-Type", "application/json")
	res, err := e.client.Do(hr)
	if err != nil || res.StatusCode != 400 {
		t.Fatalf("malformed JSON: %v %v", err, res)
	}
}

// TestConcurrencyLimits: concurrent joins of one user converge on a single
// participant row, and concurrent signaling connects never overshoot
// max_participants.
func TestConcurrencyLimits(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	host, u := newUser(t, e, a, "Host"), newUser(t, e, a, "U")
	s := createLiveSession(t, e, a, host, map[string]any{"max_participants": 3})
	mustJoin(t, e, a, s.ID, host, nil)

	const n = 12
	ids := make(chan string, n)
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if j, _ := join(t, e, a, s.ID, u, nil); j != nil {
				ids <- j.Participant.ID.String()
			}
		}()
	}
	wg.Wait()
	close(ids)
	seen := map[string]bool{}
	for id := range ids {
		seen[id] = true
	}
	if len(seen) != 1 {
		t.Fatalf("concurrent joins of one user produced %d participant rows", len(seen))
	}

	// 12 distinct guests race for the 3 seats.
	tokens := make([]string, n)
	for i := range tokens {
		tokens[i] = mustJoin(t, e, a, s.ID, nil, map[string]any{"display_name": "g"}).Token
	}
	statuses := make(chan int, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(tok string) {
			defer wg.Done()
			statuses <- wsStatus(t, e, "/v1/media/signal?session_id="+s.ID.String()+"&role=subscriber&api_key="+a.ReadKey+"&participant_token="+tok)
		}(tokens[i])
	}
	wg.Wait()
	close(statuses)
	ok, full := 0, 0
	for st := range statuses {
		switch st {
		case 101:
			ok++
		case 409:
			full++
		default:
			t.Fatalf("unexpected status %d", st)
		}
	}
	if ok != 3 || full != n-3 {
		t.Fatalf("capacity 3: %d connected, %d refused", ok, full)
	}
}

// TestMalformedAndForeignIDs: malformed input is a 4xx with a Media code, never
// a 500, and ids of another session/project are 404 everywhere.
func TestMalformedAndForeignIDs(t *testing.T) {
	e := getEnv(t)
	a, b := newTenant(t, e), newTenant(t, e)
	host := newUser(t, e, a, "Host")
	s := createLiveSession(t, e, a, host, nil)
	jh := mustJoin(t, e, a, s.ID, host, nil)
	other := createLiveSession(t, e, b, nil, nil)
	ob := mustJoin(t, e, b, other.ID, nil, map[string]any{"display_name": "x"})

	cases := []struct {
		name string
		rq   req
		code string
	}{
		{"bad session uuid", req{Method: "GET", Path: sdk("/sessions/not-a-uuid"), APIKey: a.ReadKey}, "MEDIA_INVALID_REQUEST"},
		{"bad participant uuid", req{Method: "GET", Path: sdk("/sessions/%s/participants/zzz", s.ID), APIKey: a.ReadKey}, "MEDIA_INVALID_REQUEST"},
		{"bad entry uuid", req{Method: "GET", Path: sdk("/sessions/%s/waiting-room/zzz", s.ID), APIKey: a.ReadKey, Bearer: host.Token}, ""},
		{"malformed json create", req{Method: "POST", Path: sdk("/sessions"), APIKey: a.WriteKey, Body: rawJSON(`{"title": `)}, "MEDIA_INVALID_REQUEST"},
		{"wrong json type", req{Method: "POST", Path: sdk("/sessions"), APIKey: a.WriteKey, Body: rawJSON(`{"title": 42}`)}, "MEDIA_INVALID_REQUEST"},
		{"malformed json moderation", req{Method: "POST", Path: sdk("/sessions/%s/participants/%s/kick", s.ID, jh.Participant.ID), APIKey: a.WriteKey, Bearer: host.Token, Body: rawJSON(`[`)}, "MEDIA_INVALID_REQUEST"},
		{"malformed settings", req{Method: "PUT", Path: sdk("/settings"), APIKey: a.DeleteKey, Body: rawJSON(`{"max_sessions":"many"}`)}, "MEDIA_INVALID_REQUEST"},
		{"negative setting", req{Method: "PUT", Path: sdk("/settings"), APIKey: a.DeleteKey, Body: map[string]any{"max_sessions": -1}}, "MEDIA_VALIDATION_FAILED"},
		{"huge limit clamps", req{Method: "GET", Path: sdk("/sessions?limit=100000&offset=-5"), APIKey: a.ReadKey}, ""},
		{"foreign session", req{Method: "GET", Path: sdk("/sessions/%s", other.ID), APIKey: a.ReadKey}, "MEDIA_SESSION_NOT_FOUND"},
		{"foreign participant in own session", req{Method: "GET", Path: sdk("/sessions/%s/participants/%s", s.ID, ob.Participant.ID), APIKey: a.ReadKey}, "MEDIA_PARTICIPANT_NOT_FOUND"},
		{"foreign participant project route", req{Method: "GET", Path: sdk("/participants/%s", ob.Participant.ID), APIKey: a.ReadKey}, "MEDIA_PARTICIPANT_NOT_FOUND"},
		{"foreign participant token", req{Method: "PATCH", Path: sdk("/participants/%s/telemetry", ob.Participant.ID), APIKey: a.WriteKey, PToken: ob.Token, Body: map[string]any{"rtt_ms": 1}}, "MEDIA_PARTICIPANT_NOT_FOUND"},
		{"foreign admin project", req{Method: "GET", Path: adm(b, "/sessions/%s", other.ID), Bearer: a.AdminJWT}, "MEDIA_PROJECT_ACCESS_DENIED"},
		{"cross-tenant session via own admin", req{Method: "GET", Path: adm(a, "/sessions/%s", other.ID), Bearer: a.AdminJWT}, "MEDIA_SESSION_NOT_FOUND"},
		{"forged participant token", req{Method: "PATCH", Path: sdk("/sessions/%s/participants/%s/media-state", s.ID, jh.Participant.ID), APIKey: a.WriteKey, PToken: "mpt1.eyJwaWQiOiJ4In0.AAAA", Body: map[string]any{"camera_enabled": true}}, "MEDIA_UNAUTHORIZED"},
	}
	for _, c := range cases {
		r := do(t, e, c.rq)
		if r.Status >= 500 {
			t.Fatalf("%s: server error %d %s", c.name, r.Status, r.Raw)
		}
		if c.code != "" && r.code() != c.code {
			t.Fatalf("%s: got %d %s, want %s", c.name, r.Status, r.Raw, c.code)
		}
		if c.code == "" && c.name == "huge limit clamps" && !strings.Contains(r.Raw, `"limit":200`) {
			t.Fatalf("limit not clamped: %s", r.Raw)
		}
	}
	// Internal error messages never leak SQL/driver details.
	for _, c := range cases {
		r := do(t, e, c.rq)
		for _, leak := range []string{"SQLSTATE", "pq:", "pgx", "sql:", "runtime error"} {
			if strings.Contains(r.Raw, leak) {
				t.Fatalf("%s: response leaks %q: %s", c.name, leak, r.Raw)
			}
		}
	}
}
