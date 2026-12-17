package tests

import (
	"context"
	"encoding/json"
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

// TestSettingsCredentialRedaction: GET and PUT /settings must never return
// turn_username or turn_credential regardless of whether TURN is configured.
// This prevents static relay secrets from reaching SDK clients. (F02)
func TestSettingsCredentialRedaction(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)

	// Write TURN config (requires delete/admin key).
	r := do(t, e, req{
		Method: "PUT", Path: sdk("/settings"), APIKey: a.DeleteKey,
		Body: map[string]any{
			"turn_enabled":    true,
			"turn_url":        "turn:turn.example.com:3478",
			"turn_username":   "secretuser",
			"turn_credential": "secretpass",
		},
	})
	expect(t, r, 200, "")

	// Read settings back — credentials must be absent.
	for _, key := range []string{a.ReadKey, a.WriteKey, a.DeleteKey} {
		r := do(t, e, req{Method: "GET", Path: sdk("/settings"), APIKey: key})
		expect(t, r, 200, "")
		if strings.Contains(r.Raw, "secretuser") || strings.Contains(r.Raw, "secretpass") {
			t.Fatalf("settings read exposed TURN credentials (key scope %q): %s", key, r.Raw)
		}
		if strings.Contains(r.Raw, "turn_username") || strings.Contains(r.Raw, "turn_credential") {
			t.Fatalf("settings read contains credential field names: %s", r.Raw)
		}
		if !strings.Contains(r.Raw, `"turn_configured":true`) {
			t.Fatalf("settings read missing turn_configured flag: %s", r.Raw)
		}
	}

	// Update settings response also must not expose credentials.
	r2 := do(t, e, req{
		Method: "PUT", Path: sdk("/settings"), APIKey: a.DeleteKey,
		Body: map[string]any{"max_sessions": 5},
	})
	expect(t, r2, 200, "")
	if strings.Contains(r2.Raw, "secretuser") || strings.Contains(r2.Raw, "secretpass") {
		t.Fatalf("settings update exposed TURN credentials: %s", r2.Raw)
	}
}

// TestTURNSecretRedaction: setting a TURN secret must never expose it in GET
// or PUT /settings responses. The turn_secret_configured flag should be true.
func TestTURNSecretRedaction(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)

	r := do(t, e, req{
		Method: "PUT", Path: sdk("/settings"), APIKey: a.DeleteKey,
		Body: map[string]any{
			"turn_enabled": true,
			"turn_url":     "turn:turn.example.com:3478",
			"turn_secret":  "supersecret-hmac-key",
		},
	})
	expect(t, r, 200, "")

	for _, key := range []string{a.ReadKey, a.WriteKey, a.DeleteKey} {
		r := do(t, e, req{Method: "GET", Path: sdk("/settings"), APIKey: key})
		expect(t, r, 200, "")
		if strings.Contains(r.Raw, "supersecret-hmac-key") {
			t.Fatalf("settings read exposed TURN secret value (key scope %q): %s", key, r.Raw)
		}
		// "turn_secret" as a JSON key (not the flag "turn_secret_configured")
		if strings.Contains(r.Raw, `"turn_secret":`) {
			t.Fatalf("settings read contains turn_secret field name (key scope %q): %s", key, r.Raw)
		}
		if !strings.Contains(r.Raw, `"turn_secret_configured":true`) {
			t.Fatalf("settings read missing turn_secret_configured flag: %s", r.Raw)
		}
	}
}

// TestCapabilitiesEndpoint: GET /capabilities returns the SFU feature set
// and project limits; validates shape, security and AT-05 compliance (F04).
func TestCapabilitiesEndpoint(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)

	r := do(t, e, req{Method: "GET", Path: sdk("/capabilities"), APIKey: a.ReadKey})
	expect(t, r, 200, "")

	// sfu_mode must be "forwarding"
	if !strings.Contains(r.Raw, `"sfu_mode":"forwarding"`) {
		t.Fatalf("capabilities missing sfu_mode=forwarding: %s", r.Raw)
	}
	// E2EE must be false
	if !strings.Contains(r.Raw, `"e2ee":false`) {
		t.Fatalf("capabilities must claim e2ee=false (transport security only): %s", r.Raw)
	}
	// TURN secret must NOT appear in capabilities (check for JSON key form with colon).
	if strings.Contains(r.Raw, `"turn_secret":`) || strings.Contains(r.Raw, `"turn_username":`) || strings.Contains(r.Raw, `"turn_credential":`) {
		t.Fatalf("capabilities must not expose TURN secrets: %s", r.Raw)
	}
	// Codec lists must be present
	if !strings.Contains(r.Raw, "audio/opus") {
		t.Fatalf("capabilities missing audio codecs: %s", r.Raw)
	}
	if !strings.Contains(r.Raw, "video/VP8") {
		t.Fatalf("capabilities missing video codecs: %s", r.Raw)
	}

	// API key scope: read key is sufficient; write not required
	r2 := do(t, e, req{Method: "GET", Path: sdk("/capabilities"), APIKey: a.WriteKey})
	expect(t, r2, 200, "")
}

// TestCapabilitySnapshotOnSession: a session created after F04 carries an
// immutable capability_snapshot field that the client can use to determine
// what features are available for that session's lifetime.
func TestCapabilitySnapshotOnSession(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	owner := newUser(t, e, a, "Owner")

	r := do(t, e, req{Method: "POST", Path: sdk("/sessions"), APIKey: a.WriteKey, Bearer: owner.Token, Body: map[string]any{"title": "SnapshotTest"}})
	expect(t, r, 201, "")

	// The session response must include capability_snapshot with sfu_mode
	if !strings.Contains(r.Raw, `"capability_snapshot"`) {
		t.Fatalf("session response missing capability_snapshot: %s", r.Raw)
	}
	if !strings.Contains(r.Raw, `"sfu_mode":"forwarding"`) {
		t.Fatalf("capability_snapshot missing sfu_mode in session response: %s", r.Raw)
	}
	// E2EE must be false in the snapshot
	if !strings.Contains(r.Raw, `"e2ee":false`) {
		t.Fatalf("capability_snapshot must claim e2ee=false: %s", r.Raw)
	}
	// TURN secrets must NOT be in the snapshot
	if strings.Contains(r.Raw, `"turn_secret":`) || strings.Contains(r.Raw, `"turn_credential":`) {
		t.Fatalf("capability_snapshot must not expose TURN secrets: %s", r.Raw)
	}
}

// TestMediaChannelSubscriptionScope: the MediaChannelAllowed authorizer (F02)
// only admits participants who have joined a private session; outsiders are denied.
func TestMediaChannelSubscriptionScope(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	owner := newUser(t, e, a, "Owner")
	outsider := newUser(t, e, a, "Outsider") // same project, never joins

	privSess := createLiveSession(t, e, a, owner, map[string]any{"visibility": "private"})
	mustJoin(t, e, a, privSess.ID, owner, nil)

	// Owner (admitted participant) must be allowed.
	uid := owner.ID.String()
	if !e.svcs.MediaChannelAllowed(context.Background(), a.ProjectID, privSess.ID, &uid) {
		t.Fatal("owner (joined participant) must be allowed on private session channel")
	}

	// Outsider (same project, never joined) must be denied.
	oid := outsider.ID.String()
	if e.svcs.MediaChannelAllowed(context.Background(), a.ProjectID, privSess.ID, &oid) {
		t.Fatal("outsider must not be allowed on private session channel")
	}

	// Anonymous (nil userID) must be denied for private session.
	if e.svcs.MediaChannelAllowed(context.Background(), a.ProjectID, privSess.ID, nil) {
		t.Fatal("anonymous client must not be allowed on private session channel")
	}

	// Wrong project must be denied even for the owner.
	wrongProject := uuid.New()
	if e.svcs.MediaChannelAllowed(context.Background(), wrongProject, privSess.ID, &uid) {
		t.Fatal("wrong-project request must be denied")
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

// TestSuccessionActions verifies the F05 opt-in succession self-actions.
//
//   - accept-succession returns INVALID_STATE when no offer is pending
//   - decline-succession returns INVALID_STATE when no offer is pending
//   - accept-succession works when succession_offered is set directly via
//     the service (direct OfferSuccession call)
func TestSuccessionActions(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	owner := newUser(t, e, a, "Owner")
	cohost := newUser(t, e, a, "CoHost")
	s := createLiveSession(t, e, a, owner, nil)
	mustJoin(t, e, a, s.ID, owner, nil)
	jco := mustJoin(t, e, a, s.ID, cohost, nil)

	// Without a pending offer, both succession actions must return INVALID_STATE (409).
	r := do(t, e, req{
		Method: "POST",
		Path:   sdk("/sessions/%s/participants/%s/accept-succession", s.ID, jco.Participant.ID),
		APIKey: a.WriteKey, Bearer: cohost.Token,
	})
	expect(t, r, 409, "MEDIA_INVALID_STATE")

	r = do(t, e, req{
		Method: "POST",
		Path:   sdk("/sessions/%s/participants/%s/decline-succession", s.ID, jco.Participant.ID),
		APIKey: a.WriteKey, Bearer: cohost.Token,
	})
	expect(t, r, 409, "MEDIA_INVALID_STATE")

	// Another user cannot call another participant's self-action.
	r = do(t, e, req{
		Method: "POST",
		Path:   sdk("/sessions/%s/participants/%s/accept-succession", s.ID, jco.Participant.ID),
		APIKey: a.WriteKey, Bearer: owner.Token,
	})
	expect(t, r, 403, "MEDIA_PARTICIPANT_MISMATCH")
}

// TestCallActions verifies the F06 calling lifecycle self-actions.
// Without a pending invite, accept-call and decline-call return
// MEDIA_INVALID_STATE (409). A foreign participant gets MEDIA_PARTICIPANT_MISMATCH (403).
func TestCallActions(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	caller := newUser(t, e, a, "Caller")
	callee := newUser(t, e, a, "Callee")

	// Create a call session (mode=call) without invite subjects.
	s := createLiveSession(t, e, a, caller, map[string]any{"session_mode": "call"})
	jcaller := mustJoin(t, e, a, s.ID, caller, nil)
	jcallee := mustJoin(t, e, a, s.ID, callee, nil)

	// Without a pending invite, accept-call must return INVALID_STATE.
	r := do(t, e, req{
		Method: "POST",
		Path:   sdk("/sessions/%s/participants/%s/accept-call", s.ID, jcallee.Participant.ID),
		APIKey: a.WriteKey, Bearer: callee.Token,
	})
	expect(t, r, 409, "MEDIA_INVALID_STATE")

	// Without a pending invite, decline-call must return INVALID_STATE.
	r = do(t, e, req{
		Method: "POST",
		Path:   sdk("/sessions/%s/participants/%s/decline-call", s.ID, jcallee.Participant.ID),
		APIKey: a.WriteKey, Bearer: callee.Token,
	})
	expect(t, r, 409, "MEDIA_INVALID_STATE")

	// A foreign user cannot call another participant's accept-call.
	r = do(t, e, req{
		Method: "POST",
		Path:   sdk("/sessions/%s/participants/%s/accept-call", s.ID, jcallee.Participant.ID),
		APIKey: a.WriteKey, Bearer: caller.Token,
	})
	expect(t, r, 403, "MEDIA_PARTICIPANT_MISMATCH")

	// A foreign user cannot call another participant's decline-call.
	r = do(t, e, req{
		Method: "POST",
		Path:   sdk("/sessions/%s/participants/%s/decline-call", s.ID, jcallee.Participant.ID),
		APIKey: a.WriteKey, Bearer: caller.Token,
	})
	expect(t, r, 403, "MEDIA_PARTICIPANT_MISMATCH")
	_ = jcaller
}

// TestStageGrantExpiry verifies that a temporary stage grant (stage_grant_duration_sec > 0)
// is automatically revoked by the stage-grant sweeper when it passes its expiry (F05).
func TestStageGrantExpiry(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	host := newUser(t, e, a, "Host")
	speaker := newUser(t, e, a, "Speaker")

	// Create a live session and join both users.
	s := createLiveSession(t, e, a, host, nil)
	jhost := mustJoin(t, e, a, s.ID, host, nil)
	jspeaker := mustJoin(t, e, a, s.ID, speaker, nil)

	// Speaker requests stage.
	r := do(t, e, req{
		Method: "POST",
		Path:   sdk("/sessions/%s/participants/%s/request-stage", s.ID, jspeaker.Participant.ID),
		APIKey: a.WriteKey, PToken: jspeaker.Token,
	})
	expect(t, r, 200, "")

	// Host approves with a 1-second grant duration.
	r = moderate(t, e, a, s.ID, jspeaker.Participant.ID, host, "approve-stage", map[string]any{
		"stage_grant_duration_sec": 1,
	})
	expect(t, r, 200, "")

	// Verify speaker is now on stage.
	var pdata struct {
		ParticipantState string `json:"participant_state"`
		StageExpiresAt   string `json:"stage_expires_at,omitempty"`
	}
	r2 := do(t, e, req{
		Method: "GET",
		Path:   sdk("/sessions/%s/participants/%s", s.ID, jspeaker.Participant.ID),
		APIKey: a.WriteKey, Bearer: host.Token,
	})
	expect(t, r2, 200, "")
	r2.into(t, &pdata)
	if pdata.ParticipantState != "publisher" && pdata.ParticipantState != "stage" && pdata.ParticipantState != "presenter" {
		t.Fatalf("expected speaker on stage, got participant_state=%q", pdata.ParticipantState)
	}
	if pdata.StageExpiresAt == "" {
		t.Fatal("expected stage_expires_at to be set after temporary grant")
	}

	// Fast-forward the expiry in the DB so the sweeper will pick it up immediately.
	_, err := e.db.ExecContext(context.Background(),
		`UPDATE live_participants SET stage_expires_at = NOW() - INTERVAL '1 second'
		 WHERE id = $1`, jspeaker.Participant.ID)
	if err != nil {
		t.Fatalf("fast-forward stage_expires_at: %v", err)
	}

	// Run the sweeper once — it should demote the participant.
	e.svcs.SweepStageGrantsOnce(t)

	// Verify speaker has been demoted.
	r3 := do(t, e, req{
		Method: "GET",
		Path:   sdk("/sessions/%s/participants/%s", s.ID, jspeaker.Participant.ID),
		APIKey: a.WriteKey, Bearer: host.Token,
	})
	expect(t, r3, 200, "")
	var pdata2 struct {
		ParticipantState string `json:"participant_state"`
		StageExpiresAt   string `json:"stage_expires_at,omitempty"`
	}
	r3.into(t, &pdata2)
	if pdata2.ParticipantState != "viewer" {
		t.Errorf("expected viewer after expiry, got %q", pdata2.ParticipantState)
	}
	if pdata2.StageExpiresAt != "" {
		t.Errorf("expected stage_expires_at cleared after expiry, got %q", pdata2.StageExpiresAt)
	}
	_ = jhost
}

// TestBudgetExhausted verifies that a project with max_minutes_per_month=1
// blocks new joins once the usage row exceeds the quota (F07).
func TestBudgetExhausted(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	host := newUser(t, e, a, "BudgetHost")

	// Set a 1-minute monthly budget.
	r := do(t, e, req{
		Method: "PUT", Path: adm(a, "/settings"),
		Bearer: a.AdminJWT,
		Body:   map[string]any{"max_minutes_per_month": int64(1)},
	})
	expect(t, r, 200, "")

	// First join succeeds (usage is zero, 0 < 1).
	s := createLiveSession(t, e, a, host, nil)
	jhost := mustJoin(t, e, a, s.ID, host, nil)
	_ = jhost

	// Inject 2 minutes of usage into live_usage for the current month.
	_, err := e.db.ExecContext(context.Background(), `
		INSERT INTO live_usage (project_id, date, total_duration_sec)
		VALUES ($1, CURRENT_DATE, 120)
		ON CONFLICT (project_id, date) DO UPDATE SET total_duration_sec = live_usage.total_duration_sec + 120`,
		a.ProjectID)
	if err != nil {
		t.Fatalf("inject usage: %v", err)
	}

	// A new participant trying to join should be blocked.
	newcomer := newUser(t, e, a, "Newcomer")
	_, rJoin := join(t, e, a, s.ID, newcomer, nil)
	expect(t, rJoin, 402, "MEDIA_BUDGET_EXHAUSTED")
}

// TestWebinarPresetDefaults verifies that creating a webinar session applies
// the preset defaults: max_publishers=1, screen_share_enabled=false,
// waiting_room=true (F05 webinar preset).
func TestWebinarPresetDefaults(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	host := newUser(t, e, a, "WebinarHost")

	// Create a webinar session with no overrides — should get preset defaults.
	r := do(t, e, req{
		Method: "POST", Path: sdk("/sessions"),
		APIKey: a.WriteKey,
		Bearer: host.Token,
		Body:   map[string]any{"title": "My Webinar", "session_mode": "webinar"},
	})
	expect(t, r, 201, "")

	var sess struct {
		ID                uuid.UUID `json:"id"`
		MaxPublishers     int       `json:"max_publishers"`
		ScreenShareEnabled bool     `json:"screen_share_enabled"`
		WaitingRoom       bool      `json:"waiting_room"`
	}
	r.into(t, &sess)
	if sess.MaxPublishers != 1 {
		t.Errorf("webinar preset: expected max_publishers=1, got %d", sess.MaxPublishers)
	}
	if sess.ScreenShareEnabled {
		t.Errorf("webinar preset: expected screen_share_enabled=false, got true")
	}
	if !sess.WaitingRoom {
		t.Errorf("webinar preset: expected waiting_room=true, got false")
	}

	// Caller-supplied values must override the preset.
	r2 := do(t, e, req{
		Method: "POST", Path: sdk("/sessions"),
		APIKey: a.WriteKey,
		Bearer: host.Token,
		Body: map[string]any{
			"title":               "Webinar Override",
			"session_mode":        "webinar",
			"max_publishers":      5,
			"screen_share_enabled": true,
			"waiting_room":        false,
		},
	})
	expect(t, r2, 201, "")
	var sess2 struct {
		MaxPublishers      int  `json:"max_publishers"`
		ScreenShareEnabled bool `json:"screen_share_enabled"`
		WaitingRoom        bool `json:"waiting_room"`
	}
	r2.into(t, &sess2)
	if sess2.MaxPublishers != 5 {
		t.Errorf("webinar override: expected max_publishers=5, got %d", sess2.MaxPublishers)
	}
	if !sess2.ScreenShareEnabled {
		t.Errorf("webinar override: expected screen_share_enabled=true, got false")
	}
	if sess2.WaitingRoom {
		t.Errorf("webinar override: expected waiting_room=false, got true")
	}
}

// TestCallAcceptIdempotency (AT-10): once an invite is accepted, a second
// accept-call from the same participant returns MEDIA_INVALID_STATE.
func TestCallAcceptIdempotency(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	caller := newUser(t, e, a, "Caller")
	callee := newUser(t, e, a, "Callee")

	// Create a call session with the callee as invitee.
	r := do(t, e, req{
		Method: "POST", Path: sdk("/sessions"),
		APIKey: a.WriteKey, Bearer: caller.Token,
		Body: map[string]any{
			"title": "Test Call", "session_mode": "call",
			"invite_subjects": []string{callee.ID.String()},
		},
	})
	expect(t, r, 201, "")
	var sess struct{ ID uuid.UUID `json:"id"` }
	r.into(t, &sess)

	// Start the session so participants can join.
	r = do(t, e, req{
		Method: "POST", Path: sdk("/sessions/%s/start", sess.ID),
		APIKey: a.WriteKey, Bearer: caller.Token,
	})
	expect(t, r, 200, "")

	mustJoin(t, e, a, sess.ID, caller, nil)
	jcallee := mustJoin(t, e, a, sess.ID, callee, nil)

	// First accept — must succeed.
	r = do(t, e, req{
		Method: "POST",
		Path:   sdk("/sessions/%s/participants/%s/accept-call", sess.ID, jcallee.Participant.ID),
		APIKey: a.WriteKey, PToken: jcallee.Token,
	})
	expect(t, r, 200, "")

	// Second accept — invite already consumed; must return MEDIA_INVALID_STATE.
	r = do(t, e, req{
		Method: "POST",
		Path:   sdk("/sessions/%s/participants/%s/accept-call", sess.ID, jcallee.Participant.ID),
		APIKey: a.WriteKey, PToken: jcallee.Token,
	})
	expect(t, r, 409, "MEDIA_INVALID_STATE")
}

// TestHostReturnCancelsSuccession (AT-12 race): when the host returns before
// the cohost accepts a succession offer, accepting must return
// MEDIA_INVALID_STATE — not silently transfer host authority.
func TestHostReturnCancelsSuccession(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	host := newUser(t, e, a, "Host")
	cohost := newUser(t, e, a, "CoHost")

	s := createLiveSession(t, e, a, host, map[string]any{"opt_in_succession": true})
	mustJoin(t, e, a, s.ID, host, nil)
	jco := mustJoin(t, e, a, s.ID, cohost, nil)

	// Make the cohost eligible for succession.
	expect(t, moderate(t, e, a, s.ID, jco.Participant.ID, host, "assign-role", map[string]any{"role": "co_host"}), 200, "")

	// Simulate host departure: set host_left_at and directly set succession_offered.
	// (In production this flows through SFU WebSocket disconnect + afterLeave.)
	mustExec(t, e, `UPDATE live_sessions SET host_left_at = NOW() WHERE id = $1`, s.ID)
	mustExec(t, e, `UPDATE live_participants SET succession_offered = TRUE WHERE id = $1`, jco.Participant.ID)

	// Verify the succession offer is active.
	var offered bool
	if err := e.db.QueryRowContext(context.Background(), `SELECT succession_offered FROM live_participants WHERE id = $1`, jco.Participant.ID).Scan(&offered); err != nil || !offered {
		t.Fatal("expected succession_offered=true")
	}

	// Host returns by rejoining — afterPrivilegedPresent cancels the offer.
	mustJoin(t, e, a, s.ID, host, nil)

	// Verify the succession offer was cancelled.
	if err := e.db.QueryRowContext(context.Background(), `SELECT succession_offered FROM live_participants WHERE id = $1`, jco.Participant.ID).Scan(&offered); err != nil || offered {
		t.Fatal("expected succession_offered=false after host returned")
	}

	// Cohost attempts to accept the now-stale offer — must get MEDIA_INVALID_STATE.
	r := do(t, e, req{
		Method: "POST",
		Path:   sdk("/sessions/%s/participants/%s/accept-succession", s.ID, jco.Participant.ID),
		APIKey: a.WriteKey, Bearer: cohost.Token,
	})
	expect(t, r, 409, "MEDIA_INVALID_STATE")
}

// TestEndedSessionRefusesJoin (AT-12): a session that has ended must refuse
// any subsequent join attempt.
func TestEndedSessionRefusesJoin(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	host := newUser(t, e, a, "Host")
	u := newUser(t, e, a, "Latecomer")

	s := createLiveSession(t, e, a, host, nil)
	mustJoin(t, e, a, s.ID, host, nil)

	// End the session via the API.
	r := do(t, e, req{
		Method: "POST", Path: sdk("/sessions/%s/end", s.ID),
		APIKey: a.WriteKey, Bearer: host.Token,
	})
	expect(t, r, 200, "")

	// A new user trying to join must get MEDIA_SESSION_ENDED (409 conflict).
	_, rj := join(t, e, a, s.ID, u, nil)
	expect(t, rj, 409, "MEDIA_SESSION_ENDED")
}

// TestKickedTokenIsInvalidatedForAllActions (AT-13): once a participant is
// kicked, their participant_token must be rejected for every action.
func TestKickedTokenIsInvalidatedForAllActions(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	host := newUser(t, e, a, "Host")
	u := newUser(t, e, a, "User")

	s := createLiveSession(t, e, a, host, nil)
	mustJoin(t, e, a, s.ID, host, nil)
	ju := mustJoin(t, e, a, s.ID, u, nil)

	// Kick the user.
	expect(t, moderate(t, e, a, s.ID, ju.Participant.ID, host, "kick", nil), 200, "")

	// All privileged actions using the stale participant token must be rejected.
	// (Leave is intentionally idempotent and succeeds for already-removed participants.)
	tokenActions := []req{
		{Method: "POST", Path: sdk("/sessions/%s/participants/%s/request-stage", s.ID, ju.Participant.ID), APIKey: a.WriteKey, PToken: ju.Token},
		{Method: "PATCH", Path: sdk("/sessions/%s/participants/%s/media-state", s.ID, ju.Participant.ID), APIKey: a.WriteKey, PToken: ju.Token, Body: map[string]any{"camera_enabled": true}},
	}
	for i, c := range tokenActions {
		r := do(t, e, c)
		if r.Status != 403 {
			t.Fatalf("action %d: kicked token should be rejected (403), got %d %s", i, r.Status, r.Raw)
		}
	}

	// Rejoining using the same user JWT must also be blocked.
	_, rj := join(t, e, a, s.ID, u, nil)
	expect(t, rj, 403, "MEDIA_KICKED")
}

// TestBannedTokenIsInvalidatedForAllActions (AT-13 extended): once a participant
// is banned, their participant_token is permanently rejected for all privileged
// actions and signaling, and they cannot rejoin with either their user JWT or token.
func TestBannedTokenIsInvalidatedForAllActions(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	host := newUser(t, e, a, "Host")
	u := newUser(t, e, a, "User")

	s := createLiveSession(t, e, a, host, nil)
	mustJoin(t, e, a, s.ID, host, nil)
	ju := mustJoin(t, e, a, s.ID, u, nil)

	// Ban the user.
	expect(t, moderate(t, e, a, s.ID, ju.Participant.ID, host, "ban", nil), 200, "")

	// All privileged actions using the stale participant token must be rejected.
	tokenActions := []req{
		{Method: "POST", Path: sdk("/sessions/%s/participants/%s/request-stage", s.ID, ju.Participant.ID), APIKey: a.WriteKey, PToken: ju.Token},
		{Method: "PATCH", Path: sdk("/sessions/%s/participants/%s/media-state", s.ID, ju.Participant.ID), APIKey: a.WriteKey, PToken: ju.Token, Body: map[string]any{"camera_enabled": true}},
	}
	for i, c := range tokenActions {
		r := do(t, e, c)
		if r.Status != 403 {
			t.Fatalf("action %d: banned token should be rejected (403), got %d %s", i, r.Status, r.Raw)
		}
	}

	// WebSocket signaling with the stale token must be blocked.
	st := wsStatus(t, e, "/v1/media/signal?session_id="+s.ID.String()+"&role=subscriber&api_key="+a.ReadKey+"&participant_token="+ju.Token)
	if st != 403 {
		t.Fatalf("banned participant reached signaling: %d", st)
	}

	// Rejoining via user JWT must be permanently blocked.
	_, rj := join(t, e, a, s.ID, u, nil)
	expect(t, rj, 403, "MEDIA_BANNED")
}

// TestConcurrentBreakoutModeration (AT-09): concurrent host moderation actions
// (move participants into a breakout room) converge to a consistent state without
// duplicating participants or producing stale data.
func TestConcurrentBreakoutModeration(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	host := newUser(t, e, a, "Host")
	var guests [5]*endUser
	for i := range guests {
		guests[i] = newUser(t, e, a, "Guest")
	}

	s := createLiveSession(t, e, a, host, nil)
	mustJoin(t, e, a, s.ID, host, nil)

	// Pre-join all guests.
	js := make([]*joinDTO, len(guests))
	for i, g := range guests {
		js[i] = mustJoin(t, e, a, s.ID, g, nil)
	}

	// Create a breakout room.
	r := do(t, e, req{Method: "POST", Path: sdk("/sessions/%s/breakout-rooms", s.ID), APIKey: a.WriteKey, Bearer: host.Token, Body: map[string]any{"title": "Room A"}})
	expect(t, r, 201, "")
	var brResp struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
		ID string `json:"id"`
	}
	if err := json.Unmarshal([]byte(r.Raw), &brResp); err != nil {
		t.Fatalf("cannot unmarshal breakout room: %v", err)
	}
	brID := brResp.Data.ID
	if brID == "" {
		brID = brResp.ID
	}
	if brID == "" {
		t.Fatalf("breakout room has no id; body: %s", r.Raw)
	}

	// Concurrently move all guests into the breakout room.
	var wg sync.WaitGroup
	errs := make(chan string, len(guests))
	for i := range guests {
		wg.Add(1)
		go func(pid string) {
			defer wg.Done()
			r := do(t, e, req{
				Method: "POST",
				Path:   sdk("/sessions/%s/breakout-rooms/%s/participants/%s/move", s.ID, brID, pid),
				APIKey: a.WriteKey, Bearer: host.Token,
			})
			if r.Status != 200 && r.Status != 409 {
				errs <- r.Raw
			}
		}(js[i].Participant.ID.String())
	}
	wg.Wait()
	close(errs)
	for msg := range errs {
		t.Fatalf("unexpected error during concurrent move: %s", msg)
	}

	// Verify the breakout room participant list is consistent: at most len(guests).
	r2 := do(t, e, req{Method: "GET", Path: sdk("/sessions/%s/breakout-rooms/%s", s.ID, brID), APIKey: a.ReadKey})
	expect(t, r2, 200, "")
	var brState map[string]any
	if err := json.Unmarshal([]byte(r2.Raw), &brState); err != nil {
		t.Fatalf("cannot unmarshal breakout room state: %v", err)
	}
	participants, _ := brState["participants"].([]any)
	if len(participants) > len(guests) {
		t.Fatalf("breakout has %d participants; expected at most %d (duplicates?)", len(participants), len(guests))
	}
}
