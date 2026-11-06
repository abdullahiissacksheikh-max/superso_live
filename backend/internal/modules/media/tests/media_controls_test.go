package tests

import (
	"fmt"
	"strings"
	"sync"
	"testing"
)

// TestMediaStateControls — physical-acceptance regression for camera /
// microphone controls (PATCH …/participants/:id/media-state with the
// participant token, exactly as the browser SDK sends it).
//
//   - every request in a long alternating ON/OFF sequence is answered with
//     the requested value (no stale or reordered state);
//   - a concurrent burst cannot corrupt state: once the burst settles, one
//     final write is authoritative and the participant row is not duplicated;
//   - camera and microphone are independent;
//   - a server-enforced force-mute cannot be overridden by the participant.
func TestMediaStateControls(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	host, alice := newUser(t, e, a, "Host"), newUser(t, e, a, "Alice")
	s := createLiveSession(t, e, a, host, nil)
	mustJoin(t, e, a, s.ID, host, nil)
	ja := mustJoin(t, e, a, s.ID, alice, nil)
	path := sdk("/sessions/%s/participants/%s/media-state", s.ID, ja.Participant.ID)
	patch := func(body map[string]any) map[string]any {
		r := do(t, e, req{Method: "PATCH", Path: path, APIKey: a.WriteKey, PToken: ja.Token, Body: body})
		expect(t, r, 200, "")
		return pfield(t, r)
	}
	get := func() map[string]any {
		r := do(t, e, req{Method: "GET", Path: sdk("/sessions/%s/participants/%s", s.ID, ja.Participant.ID), APIKey: a.ReadKey})
		expect(t, r, 200, "")
		return pfield(t, r)
	}

	// Microphone UNMUTED→MUTED→…×6 and camera ON→OFF→…×6, sequential.
	for i := 0; i < 12; i++ {
		v := i%2 == 1
		wantField(t, fmt.Sprintf("mic step %d", i), patch(map[string]any{"microphone_enabled": v}), "microphone_enabled", v)
		wantField(t, fmt.Sprintf("cam step %d", i), patch(map[string]any{"camera_enabled": v}), "camera_enabled", v)
	}

	// Independence: muting the microphone leaves the camera alone and vice versa.
	patch(map[string]any{"camera_enabled": true, "microphone_enabled": true})
	p := patch(map[string]any{"microphone_enabled": false})
	wantField(t, "mic off keeps camera", p, "camera_enabled", true)
	p = patch(map[string]any{"camera_enabled": false})
	wantField(t, "camera off keeps mic state", p, "microphone_enabled", false)

	// Concurrent burst (what unserialised rapid clicks produce), then one final write.
	var wg sync.WaitGroup
	errs := make(chan string, 40)
	for i := 0; i < 40; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			r := do(t, e, req{Method: "PATCH", Path: path, APIKey: a.WriteKey, PToken: ja.Token,
				Body: map[string]any{"microphone_enabled": i%2 == 0, "camera_enabled": i%3 == 0}})
			if r.Status != 200 {
				errs <- fmt.Sprintf("burst %d: HTTP %d %s", i, r.Status, r.Raw)
			}
		}(i)
	}
	wg.Wait()
	close(errs)
	for msg := range errs {
		t.Error(msg)
	}
	patch(map[string]any{"microphone_enabled": true, "camera_enabled": false})
	cur := get()
	wantField(t, "after burst: final write wins (mic)", cur, "microphone_enabled", true)
	wantField(t, "after burst: final write wins (cam)", cur, "camera_enabled", false)

	r := do(t, e, req{Method: "GET", Path: sdk("/sessions/%s/participants?limit=100", s.ID), APIKey: a.ReadKey})
	expect(t, r, 200, "")
	if n := strings.Count(r.Raw, `"user_id":"`+alice.ID.String()+`"`); n != 1 {
		t.Fatalf("participant rows for alice = %d after the burst, want 1", n)
	}

	// Server-authoritative force-mute: the participant cannot unmute itself.
	expect(t, moderate(t, e, a, s.ID, ja.Participant.ID, host, "force-mute", nil), 200, "")
	r = do(t, e, req{Method: "PATCH", Path: path, APIKey: a.WriteKey, PToken: ja.Token, Body: map[string]any{"microphone_enabled": true}})
	expect(t, r, 403, "MEDIA_FORBIDDEN")
	wantField(t, "force-muted participant stays muted", get(), "force_muted", true)
	// Camera is still under the participant's control while force-muted.
	wantField(t, "camera still controllable", patch(map[string]any{"camera_enabled": true}), "camera_enabled", true)

	// Without the participant proof the request is refused (no token → not this participant).
	r = do(t, e, req{Method: "PATCH", Path: path, APIKey: a.WriteKey, Body: map[string]any{"camera_enabled": false}})
	if r.Status == 200 {
		t.Fatalf("media-state accepted without participant proof: %s", r.Raw)
	}
}
