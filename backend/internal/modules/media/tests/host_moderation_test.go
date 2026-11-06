package tests

import (
	"fmt"
	"strings"
	"sync"
	"testing"
)

// TestHostMuteUnmuteContract pins down the server behaviour that the
// participant clients' unified control lifecycle relies on
// (acceptance/media/web-participant/media-controls.ts and
// flutter_participant/lib/media_control.dart):
//
//   - POST …/mute is server-enforced: is_muted=true and microphone_enabled=false.
//     The SFU stops forwarding audio; the RTP-level proof is in
//     TestWebRTCMuteAndScreenShareLifecycle and TestWebSDKInterop.
//   - POST …/unmute lifts the restriction (is_muted=false) but never turns a
//     participant's microphone on remotely: microphone_enabled stays false. A
//     participant whose own preference was "on" must re-assert it with its own
//     PATCH …/media-state, which the server then accepts. This is the step the
//     acceptance participants were missing (Run 2: host unmute had no audible
//     effect).
//   - A participant who muted itself stays muted when moderation is lifted.
//   - allow_self_unmute=false and force-mute are enforced server-side; client UI
//     state cannot bypass them.
//   - Repeated and concurrent host mute/unmute requests leave a consistent row;
//     the last sequential write wins and no participant row is duplicated.
//   - Only privileged participants may moderate; a removed participant cannot
//     be moderated.
func TestHostMuteUnmuteContract(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	host, alice, bob := newUser(t, e, a, "Host"), newUser(t, e, a, "Alice"), newUser(t, e, a, "Bob")
	s := createLiveSession(t, e, a, host, nil)
	mustJoin(t, e, a, s.ID, host, nil)
	ja := mustJoin(t, e, a, s.ID, alice, nil)
	mustJoin(t, e, a, s.ID, bob, nil) // a regular (non-privileged) participant
	pid := ja.Participant.ID
	statePath := sdk("/sessions/%s/participants/%s/media-state", s.ID, pid)
	selfPatch := func(body map[string]any) *resp {
		return do(t, e, req{Method: "PATCH", Path: statePath, APIKey: a.WriteKey, PToken: ja.Token, Body: body})
	}
	mod := func(action string) map[string]any {
		r := moderate(t, e, a, s.ID, pid, host, action, nil)
		expect(t, r, 200, "")
		return pfield(t, r)
	}
	get := func() map[string]any {
		r := do(t, e, req{Method: "GET", Path: sdk("/sessions/%s/participants/%s", s.ID, pid), APIKey: a.ReadKey})
		expect(t, r, 200, "")
		return pfield(t, r)
	}

	// Participant mic ON.
	r := selfPatch(map[string]any{"microphone_enabled": true})
	expect(t, r, 200, "")

	// 1. Host mute → server-enforced restriction, mic reported off.
	p := mod("mute")
	wantField(t, "mute: is_muted", p, "is_muted", true)
	wantField(t, "mute: microphone_enabled", p, "microphone_enabled", false)
	wantField(t, "mute: can_unmute", p, "can_unmute", true)

	// 2. Host unmute → restriction lifted, but the server does not switch the mic on.
	p = mod("unmute")
	wantField(t, "unmute: is_muted", p, "is_muted", false)
	wantField(t, "unmute: microphone_enabled unchanged (never enabled remotely)", p, "microphone_enabled", false)

	// 3. The participant re-asserts its own preference → accepted.
	r = selfPatch(map[string]any{"microphone_enabled": true})
	expect(t, r, 200, "")
	p = pfield(t, r)
	wantField(t, "restore after unmute: microphone_enabled", p, "microphone_enabled", true)
	wantField(t, "restore after unmute: is_muted", p, "is_muted", false)

	// 4. Self-muted participant: host mute + unmute leaves it muted.
	expect(t, selfPatch(map[string]any{"microphone_enabled": false}), 200, "")
	mod("mute")
	p = mod("unmute")
	wantField(t, "self-muted stays muted after moderation lifted", p, "microphone_enabled", false)
	wantField(t, "self-muted: restriction gone", p, "is_muted", false)

	// 5. Self-unmute while host-muted with allow_self_unmute (default true): allowed and clears is_muted.
	mod("mute")
	r = selfPatch(map[string]any{"microphone_enabled": true})
	expect(t, r, 200, "")
	wantField(t, "self-unmute clears is_muted", pfield(t, r), "is_muted", false)

	// 6. Force mute: self-unmute refused (403), host unmute refused (409), clear → allowed again.
	mod("force-mute")
	expect(t, selfPatch(map[string]any{"microphone_enabled": true}), 403, "MEDIA_FORBIDDEN")
	expect(t, moderate(t, e, a, s.ID, pid, host, "unmute", nil), 409, "MEDIA_INVALID_STATE")
	cur := get()
	wantField(t, "force-muted: still muted", cur, "force_muted", true)
	wantField(t, "force-muted: mic off", cur, "microphone_enabled", false)
	p = mod("clear-force-mute")
	wantField(t, "clear-force-mute: can_unmute", p, "can_unmute", true)
	wantField(t, "clear-force-mute: mic not switched on remotely", p, "microphone_enabled", false)
	expect(t, selfPatch(map[string]any{"microphone_enabled": true}), 200, "")

	// 7. Rapid sequential host mute/unmute: every response reflects the request, final wins.
	for i := 0; i < 10; i++ {
		action, want := "mute", true
		if i%2 == 1 {
			action, want = "unmute", false
		}
		wantField(t, fmt.Sprintf("rapid step %d (%s)", i, action), mod(action), "is_muted", want)
	}
	wantField(t, "rapid: final state", get(), "is_muted", false)

	// 8. Concurrent burst of host mute/unmute: no error and no corruption; a final write wins.
	var wg sync.WaitGroup
	errs := make(chan string, 20)
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			action := "mute"
			if i%2 == 1 {
				action = "unmute"
			}
			if r := moderate(t, e, a, s.ID, pid, host, action, nil); r.Status != 200 {
				errs <- fmt.Sprintf("burst %d %s: HTTP %d %s", i, action, r.Status, r.Raw)
			}
		}(i)
	}
	wg.Wait()
	close(errs)
	for msg := range errs {
		t.Error(msg)
	}
	mod("mute")
	cur = get()
	wantField(t, "after burst: final mute wins", cur, "is_muted", true)
	wantField(t, "after burst: mic off", cur, "microphone_enabled", false)
	r = do(t, e, req{Method: "GET", Path: sdk("/sessions/%s/participants?limit=100", s.ID), APIKey: a.ReadKey})
	expect(t, r, 200, "")
	if n := strings.Count(r.Raw, `"user_id":"`+alice.ID.String()+`"`); n != 1 {
		t.Fatalf("participant rows for alice = %d after the moderation burst, want 1", n)
	}

	// 9. A non-host cannot moderate.
	r = moderate(t, e, a, s.ID, pid, bob, "unmute", nil)
	if r.Status == 200 {
		t.Fatalf("non-host unmute accepted: %s", r.Raw)
	}
	if !strings.Contains(r.Raw, "MEDIA_NOT_HOST") && !strings.Contains(r.Raw, "MEDIA_INSUFFICIENT_RANK") {
		t.Fatalf("non-host unmute: want MEDIA_NOT_HOST or MEDIA_INSUFFICIENT_RANK, got %d %s", r.Status, r.Raw)
	}
	wantField(t, "non-host unmute had no effect", get(), "is_muted", true)

	// 10. allow_self_unmute=false: a host-muted participant cannot unmute itself.
	s2 := createLiveSession(t, e, a, host, map[string]any{"allow_self_unmute": false})
	mustJoin(t, e, a, s2.ID, host, nil)
	j2 := mustJoin(t, e, a, s2.ID, alice, nil)
	expect(t, moderate(t, e, a, s2.ID, j2.Participant.ID, host, "mute", nil), 200, "")
	r = do(t, e, req{Method: "PATCH", Path: sdk("/sessions/%s/participants/%s/media-state", s2.ID, j2.Participant.ID), APIKey: a.WriteKey, PToken: j2.Token,
		Body: map[string]any{"microphone_enabled": true}})
	expect(t, r, 403, "MEDIA_FORBIDDEN")
	// …until the host lifts it; then the participant's own request is accepted.
	expect(t, moderate(t, e, a, s2.ID, j2.Participant.ID, host, "unmute", nil), 200, "")
	r = do(t, e, req{Method: "PATCH", Path: sdk("/sessions/%s/participants/%s/media-state", s2.ID, j2.Participant.ID), APIKey: a.WriteKey, PToken: j2.Token,
		Body: map[string]any{"microphone_enabled": true}})
	expect(t, r, 200, "")

	// 11. A removed participant cannot be moderated (the roster disables its controls).
	expect(t, moderate(t, e, a, s.ID, pid, host, "kick", nil), 200, "")
	expect(t, moderate(t, e, a, s.ID, pid, host, "unmute", nil), 409, "MEDIA_INVALID_STATE")
	expect(t, moderate(t, e, a, s.ID, pid, host, "mute", nil), 409, "MEDIA_INVALID_STATE")
}
