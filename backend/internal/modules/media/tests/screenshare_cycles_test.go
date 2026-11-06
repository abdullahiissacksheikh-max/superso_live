package tests

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/pion/rtp"
	"github.com/pion/webrtc/v3"
)

// TestWebRTCScreenShareStopStartCycles reproduces the physical-acceptance
// defect "Failed to set remote answer sdp: Incompatible send direction" and
// proves repeated in-session screen-share cycles work.
//
// A browser stops a share with pc.removeTrack(sender) + renegotiation, on the
// SAME publisher PeerConnection (camera and microphone keep flowing). The
// removed transceiver becomes recvonly in the re-offer. RFC 3264 then requires
// the SFU to answer that m-line sendonly or inactive; a recvonly answer is
// rejected by libwebrtc. The harness (readLoop) applies the browser rule to
// every publisher answer, so this test fails on such an answer.
//
// Each cycle: add screen track → renegotiate → subscriber receives it, server
// flag on, screen_share_started → removeTrack → renegotiate → subscriber stops
// receiving it, track row ended, flag off, screen_share_stopped. Camera and
// microphone must keep flowing throughout; no duplicate start/stop events.
func TestWebRTCScreenShareStopStartCycles(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	host, alice, bob := newUser(t, e, a, "Host"), newUser(t, e, a, "Alice"), newUser(t, e, a, "Bob")
	s := createLiveSession(t, e, a, host, nil)
	mustJoin(t, e, a, s.ID, host, nil)
	ja, jb := mustJoin(t, e, a, s.ID, alice, nil), mustJoin(t, e, a, s.ID, bob, nil)
	pid := ja.Participant.ID

	bobSub := dialSignal(t, e, a, s.ID, "subscriber", jb.Token)
	defer bobSub.close()
	pub := publish(t, dialSignal(t, e, a, s.ID, "publisher", ja.Token), [][3]string{
		{"c-mic", "main", "microphone"}, {"c-cam", "main", "camera"},
	})
	defer func() { pub.halt(); pub.close() }()
	waitFor(t, 15*time.Second, "bob receives camera + microphone", func() bool {
		return bobSub.count("c-mic") > 5 && bobSub.count("c-cam") > 5
	})

	participantRaw := func() string {
		r := do(t, e, req{Method: "GET", Path: sdk("/sessions/%s/participants/%s", s.ID, pid), APIKey: a.ReadKey})
		expect(t, r, 200, "")
		return r.Raw
	}
	trackEnded := func(id string) bool {
		r := do(t, e, req{Method: "GET", Path: sdk("/sessions/%s/tracks?limit=200", s.ID), APIKey: a.ReadKey})
		var tracks struct {
			Items []struct {
				TrackID string  `json:"track_id"`
				EndedAt *string `json:"ended_at"`
			} `json:"items"`
		}
		r.into(t, &tracks)
		for _, it := range tracks.Items {
			if it.TrackID == id {
				return it.EndedAt != nil
			}
		}
		return false
	}

	const cycles = 3
	for i := 1; i <= cycles; i++ {
		id := fmt.Sprintf("scr-%d", i)
		startedBefore := len(e.events.of(s.ID, "screen_share_started"))
		stoppedBefore := len(e.events.of(s.ID, "screen_share_stopped"))

		// ── start: addTrack + track_info (before the offer) + renegotiate ──
		tr, err := webrtc.NewTrackLocalStaticRTP(webrtc.RTPCodecCapability{MimeType: webrtc.MimeTypeVP8}, id, "screen-"+id)
		if err != nil {
			t.Fatal(err)
		}
		sender, err := pub.pc.AddTrack(tr)
		if err != nil {
			t.Fatal(err)
		}
		pub.send(map[string]any{"type": "track_info", "track_id": id, "source": "screen"})
		renegotiate(t, pub.rtcClient, fmt.Sprintf("cycle %d start", i))
		stopPump := pumpVideo(tr)

		waitFor(t, 15*time.Second, fmt.Sprintf("cycle %d: bob receives the screen share", i), func() bool { return bobSub.count(id) > 5 })
		if got := bobSub.streamOf(id); got != pid.String()+"-screen" {
			t.Fatalf("cycle %d: screen track stream id %q, want %q (remote tile identity)", i, got, pid.String()+"-screen")
		}
		waitFor(t, 5*time.Second, fmt.Sprintf("cycle %d: screen_share_active=true", i), func() bool {
			return strings.Contains(participantRaw(), `"screen_share_active":true`)
		})
		waitFor(t, 5*time.Second, fmt.Sprintf("cycle %d: screen_share_started", i), func() bool {
			return len(e.events.of(s.ID, "screen_share_started")) == startedBefore+1
		})

		// ── stop: removeTrack + renegotiate on the SAME PeerConnection ─────
		stopPump()
		if err := pub.pc.RemoveTrack(sender); err != nil {
			t.Fatal(err)
		}
		renegotiate(t, pub.rtcClient, fmt.Sprintf("cycle %d stop", i))

		waitFor(t, 5*time.Second, fmt.Sprintf("cycle %d: server ends the share", i), func() bool {
			return trackEnded(id) && strings.Contains(participantRaw(), `"screen_share_active":false`)
		})
		waitFor(t, 5*time.Second, fmt.Sprintf("cycle %d: screen_share_stopped", i), func() bool {
			return len(e.events.of(s.ID, "screen_share_stopped")) == stoppedBefore+1
		})
		if growing(bobSub, id, 400*time.Millisecond) {
			t.Fatalf("cycle %d: stopped screen share still forwarded (stale remote tile)", i)
		}
		if !growing(bobSub, "c-cam", 400*time.Millisecond) || !growing(bobSub, "c-mic", 400*time.Millisecond) {
			t.Fatalf("cycle %d: camera or microphone stopped with the screen share", i)
		}
		raw := participantRaw()
		if !strings.Contains(raw, `"camera_enabled":true`) || !strings.Contains(raw, `"microphone_enabled":true`) {
			t.Fatalf("cycle %d: camera/microphone state lost: %.400s", i, raw)
		}
	}
	// No duplicate events overall.
	if n := len(e.events.of(s.ID, "screen_share_started")); n != cycles {
		t.Fatalf("screen_share_started emitted %d times, want %d", n, cycles)
	}
	if n := len(e.events.of(s.ID, "screen_share_stopped")); n != cycles {
		t.Fatalf("screen_share_stopped emitted %d times, want %d", n, cycles)
	}
}

// renegotiate sends a publisher re-offer and waits for the answer. The
// readLoop validates the answer's directions like a browser and fails the
// test on a violation.
func renegotiate(t *testing.T, c *rtcClient, what string) {
	t.Helper()
	offer, err := c.pc.CreateOffer(nil)
	if err != nil {
		t.Fatalf("%s: create offer: %v", what, err)
	}
	if err := c.pc.SetLocalDescription(offer); err != nil {
		t.Fatalf("%s: set local offer: %v", what, err)
	}
	c.send(map[string]any{"type": "offer", "sdp": offer.SDP})
	select {
	case <-c.answered:
	case <-time.After(5 * time.Second):
		t.Fatalf("%s: publisher got no answer", what)
	}
	if t.Failed() {
		t.FailNow()
	}
}

// pumpVideo writes keyframe-shaped VP8 packets every 20 ms until stopped.
func pumpVideo(tr *webrtc.TrackLocalStaticRTP) (stop func()) {
	done := make(chan struct{})
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		tick := time.NewTicker(20 * time.Millisecond)
		defer tick.Stop()
		var seq uint16
		var ts uint32
		for {
			select {
			case <-done:
				return
			case <-tick.C:
			}
			seq++
			ts += 3000
			pkt := &rtp.Packet{Header: rtp.Header{Version: 2, SequenceNumber: seq, Timestamp: ts, Marker: true},
				Payload: []byte{0x10, 0x00, 0x9d, 0x01, 0x2a, 0x10, 0x00, 0x10, 0x00}}
			if err := tr.WriteRTP(pkt); err != nil {
				return
			}
		}
	}()
	return func() { close(done); <-finished }
}
