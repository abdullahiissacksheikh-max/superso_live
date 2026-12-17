package tests

// End-to-end WebRTC tests: real Pion clients publish and subscribe through
// the signaling WebSocket and the SFU over loopback ICE. They verify actual
// RTP delivery, not just API state.

import (
	"encoding/json"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/fasthttp/websocket"
	"github.com/google/uuid"
	"github.com/pion/rtp"
	"github.com/pion/webrtc/v3"
	mediaService "superso.io/core/internal/modules/media/service"
)

const audioLevelURI = "urn:ietf:params:rtp-hdrext:ssrc-audio-level"

// rtcClient is one signaling connection (publisher or subscriber).
type rtcClient struct {
	t    *testing.T
	ws   *websocket.Conn
	pc   *webrtc.PeerConnection
	role string

	writeMu sync.Mutex
	ready   chan map[string]any
	discMu  sync.Mutex
	disc    map[string]any // disconnect frame
	closed  chan struct{}

	tracksMu sync.Mutex
	recv     map[string]*atomic.Int64 // track id → packets received
	trackSrc map[string]string        // track id → stream id

	answered chan struct{}
	closing  atomic.Bool
}

// fail reports a client-side signaling error unless the test is already
// tearing this client down (late renegotiation after close is expected).
func (c *rtcClient) fail(format string, args ...any) {
	if c.closing.Load() {
		return
	}
	c.t.Errorf(format, args...)
}

func newClientAPI(t *testing.T) *webrtc.API {
	m := &webrtc.MediaEngine{}
	if err := m.RegisterDefaultCodecs(); err != nil {
		t.Fatal(err)
	}
	if err := m.RegisterHeaderExtension(webrtc.RTPHeaderExtensionCapability{URI: audioLevelURI}, webrtc.RTPCodecTypeAudio); err != nil {
		t.Fatal(err)
	}
	se := webrtc.SettingEngine{}
	se.SetIncludeLoopbackCandidate(true)
	return webrtc.NewAPI(webrtc.WithMediaEngine(m), webrtc.WithSettingEngine(se))
}

func dialSignal(t *testing.T, e *env, tn *tenant, sessionID uuid.UUID, role, ptoken string, extra ...string) *rtcClient {
	t.Helper()
	return dialWithICE(t, e, tn, sessionID, role, ptoken, webrtc.Configuration{}, extra...)
}

func dialWithICE(t *testing.T, e *env, tn *tenant, sessionID uuid.UUID, role, ptoken string, config webrtc.Configuration, extra ...string) *rtcClient {
	t.Helper()
	q := url.Values{"session_id": {sessionID.String()}, "role": {role}, "api_key": {tn.ReadKey}, "participant_token": {ptoken}}
	for i := 0; i+1 < len(extra); i += 2 {
		q.Set(extra[i], extra[i+1])
	}
	u := strings.Replace(e.base, "http://", "ws://", 1) + "/v1/media/signal?" + q.Encode()
	ws, res, err := websocket.DefaultDialer.Dial(u, nil)
	if err != nil {
		st := 0
		if res != nil {
			st = res.StatusCode
		}
		t.Fatalf("signal dial (%s): %v (status %d)", role, err, st)
	}
	pc, err := newClientAPI(t).NewPeerConnection(config)
	if err != nil {
		t.Fatal(err)
	}
	c := &rtcClient{t: t, ws: ws, pc: pc, role: role, ready: make(chan map[string]any, 1), closed: make(chan struct{}),
		recv: map[string]*atomic.Int64{}, trackSrc: map[string]string{}, answered: make(chan struct{}, 8)}
	pc.OnICECandidate(func(cand *webrtc.ICECandidate) {
		if cand == nil {
			return
		}
		ci := cand.ToJSON()
		c.send(map[string]any{"type": "ice_candidate", "candidate": map[string]any{
			"candidate": ci.Candidate, "sdpMid": deref(ci.SDPMid), "sdpMLineIndex": derefU(ci.SDPMLineIndex)}})
	})
	pc.OnTrack(func(tr *webrtc.TrackRemote, _ *webrtc.RTPReceiver) {
		cnt := &atomic.Int64{}
		c.tracksMu.Lock()
		c.recv[tr.ID()] = cnt
		c.trackSrc[tr.ID()] = tr.StreamID()
		c.tracksMu.Unlock()
		buf := make([]byte, 1500)
		for {
			if _, _, err := tr.Read(buf); err != nil {
				return
			}
			cnt.Add(1)
		}
	})
	go c.readLoop()
	select {
	case r := <-c.ready:
		if r["participant_id"] == nil || r["role"] != role {
			t.Fatalf("bad ready frame: %v", r)
		}
	case <-time.After(5 * time.Second):
		t.Fatalf("no ready frame (%s)", role)
	}
	return c
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func derefU(v *uint16) uint16 {
	if v == nil {
		return 0
	}
	return *v
}

func (c *rtcClient) send(m map[string]any) {
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	_ = c.ws.WriteJSON(m)
}

func (c *rtcClient) readLoop() {
	defer close(c.closed)
	var pending []webrtc.ICECandidateInit
	for {
		_, raw, err := c.ws.ReadMessage()
		if err != nil {
			return
		}
		var m map[string]any
		if json.Unmarshal(raw, &m) != nil {
			continue
		}
		switch m["type"] {
		case "ready":
			c.ready <- m
		case "offer": // subscriber renegotiation
			if err := c.pc.SetRemoteDescription(webrtc.SessionDescription{Type: webrtc.SDPTypeOffer, SDP: m["sdp"].(string)}); err != nil {
				c.fail("subscriber set offer: %v", err)
				continue
			}
			for _, p := range pending {
				_ = c.pc.AddICECandidate(p)
			}
			pending = nil
			ans, err := c.pc.CreateAnswer(nil)
			if err != nil {
				c.fail("subscriber answer: %v", err)
				continue
			}
			_ = c.pc.SetLocalDescription(ans)
			c.send(map[string]any{"type": "answer", "sdp": ans.SDP})
			// Non-blocking: a long-lived subscriber renegotiates many times and
			// nobody drains `answered` for it; a blocking send would stall this
			// read loop after 8 offers and starve every later frame.
			select {
			case c.answered <- struct{}{}:
			default:
			}
		case "answer":
			// Validate like a browser (libwebrtc) before applying: an answer
			// whose directions violate RFC 3264 is rejected there.
			if offer := c.pc.PendingLocalDescription(); offer != nil {
				if err := checkAnswerDirections(offer.SDP, m["sdp"].(string)); err != nil {
					c.fail("publisher answer rejected (browser rule): %v", err)
				}
			}
			if err := c.pc.SetRemoteDescription(webrtc.SessionDescription{Type: webrtc.SDPTypeAnswer, SDP: m["sdp"].(string)}); err != nil {
				c.fail("publisher set answer: %v", err)
			}
			for _, p := range pending {
				_ = c.pc.AddICECandidate(p)
			}
			pending = nil
			c.answered <- struct{}{}
		case "ice_candidate":
			cd, _ := m["candidate"].(map[string]any)
			if cd == nil {
				continue
			}
			mid, _ := cd["sdpMid"].(string)
			idx := uint16(0)
			if f, ok := cd["sdpMLineIndex"].(float64); ok {
				idx = uint16(f)
			}
			ci := webrtc.ICECandidateInit{Candidate: cd["candidate"].(string), SDPMid: &mid, SDPMLineIndex: &idx}
			if c.pc.RemoteDescription() == nil {
				pending = append(pending, ci)
			} else {
				_ = c.pc.AddICECandidate(ci)
			}
		case "disconnect":
			c.discMu.Lock()
			c.disc = m
			c.discMu.Unlock()
		}
	}
}

func (c *rtcClient) close() {
	c.closing.Store(true)
	_ = c.ws.Close()
	_ = c.pc.Close()
}

func (c *rtcClient) disconnectCode() string {
	c.discMu.Lock()
	defer c.discMu.Unlock()
	if c.disc == nil {
		return ""
	}
	s, _ := c.disc["code"].(string)
	return s
}

func (c *rtcClient) count(trackID string) int64 {
	c.tracksMu.Lock()
	defer c.tracksMu.Unlock()
	if n := c.recv[trackID]; n != nil {
		return n.Load()
	}
	return -1
}

// streamOf returns the MediaStream id (SDP msid) the subscriber saw on a track.
func (c *rtcClient) streamOf(trackID string) string {
	c.tracksMu.Lock()
	defer c.tracksMu.Unlock()
	return c.trackSrc[trackID]
}

func (c *rtcClient) trackIDs() []string {
	c.tracksMu.Lock()
	defer c.tracksMu.Unlock()
	var out []string
	for id := range c.recv {
		out = append(out, id)
	}
	return out
}

// publisher adds tracks, labels them, negotiates, and pumps RTP until stop.
type publisher struct {
	*rtcClient
	tracks []*webrtc.TrackLocalStaticRTP
	stop   chan struct{}
	done   sync.WaitGroup
}

func publish(t *testing.T, c *rtcClient, specs [][3]string) *publisher {
	t.Helper()
	p := &publisher{rtcClient: c, stop: make(chan struct{})}
	for _, sp := range specs { // {trackID, streamID, source}
		mime := webrtc.MimeTypeVP8
		if sp[2] == "microphone" {
			mime = webrtc.MimeTypeOpus
		}
		tr, err := webrtc.NewTrackLocalStaticRTP(webrtc.RTPCodecCapability{MimeType: mime}, sp[0], sp[1])
		if err != nil {
			t.Fatal(err)
		}
		if _, err := c.pc.AddTrack(tr); err != nil {
			t.Fatal(err)
		}
		p.tracks = append(p.tracks, tr)
		c.send(map[string]any{"type": "track_info", "track_id": sp[0], "source": sp[2]})
	}
	offer, err := c.pc.CreateOffer(nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.pc.SetLocalDescription(offer); err != nil {
		t.Fatal(err)
	}
	c.send(map[string]any{"type": "offer", "sdp": offer.SDP})
	select {
	case <-c.answered:
	case <-time.After(5 * time.Second):
		t.Fatal("publisher got no answer")
	}
	levelID := 0
	for _, s := range c.pc.GetSenders() {
		for _, h := range s.GetParameters().HeaderExtensions {
			if h.URI == audioLevelURI {
				levelID = h.ID
			}
		}
	}
	for _, tr := range p.tracks {
		p.done.Add(1)
		go func(tr *webrtc.TrackLocalStaticRTP) {
			defer p.done.Done()
			audio := tr.Kind() == webrtc.RTPCodecTypeAudio
			var seq uint16
			var ts uint32
			tick := time.NewTicker(20 * time.Millisecond)
			defer tick.Stop()
			for {
				select {
				case <-p.stop:
					return
				case <-tick.C:
				}
				seq++
				ts += 960
				pkt := &rtp.Packet{Header: rtp.Header{Version: 2, SequenceNumber: seq, Timestamp: ts, Marker: true}}
				if audio {
					pkt.Payload = []byte{0xfc, 0xff, 0xfe}
					if levelID != 0 {
						_ = pkt.Header.SetExtension(uint8(levelID), []byte{0x80 | 10}) // voiced, -10 dBov (loud)
					}
				} else {
					// VP8 keyframe-shaped payload: descriptor S=1, PID=0; frame tag P=0.
					pkt.Payload = []byte{0x10, 0x00, 0x9d, 0x01, 0x2a, 0x10, 0x00, 0x10, 0x00}
				}
				if err := tr.WriteRTP(pkt); err != nil {
					return
				}
			}
		}(tr)
	}
	return p
}

func (p *publisher) halt() {
	select {
	case <-p.stop:
	default:
		close(p.stop)
	}
	p.done.Wait()
}

func waitFor(t *testing.T, d time.Duration, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(d)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", what)
}

// growing reports whether a counter increases over d.
func growing(c *rtcClient, trackID string, d time.Duration) bool {
	a := c.count(trackID)
	time.Sleep(d)
	return c.count(trackID) > a
}

func TestWebRTCEndToEnd(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	host, alice, bob := newUser(t, e, a, "Host"), newUser(t, e, a, "Alice"), newUser(t, e, a, "Bob")
	s := createLiveSession(t, e, a, host, nil)
	mustJoin(t, e, a, s.ID, host, nil)
	ja, jb := mustJoin(t, e, a, s.ID, alice, nil), mustJoin(t, e, a, s.ID, bob, nil)

	// Bob subscribes first; Alice publishes microphone, camera and screen.
	bobSub := dialSignal(t, e, a, s.ID, "subscriber", jb.Token)
	defer bobSub.close()
	aliceSub := dialSignal(t, e, a, s.ID, "subscriber", ja.Token)
	defer aliceSub.close()
	pub := publish(t, dialSignal(t, e, a, s.ID, "publisher", ja.Token), [][3]string{
		{"alice-mic", "alice-main", "microphone"},
		{"alice-cam", "alice-main", "camera"},
		{"alice-screen", "alice-screen", "screen"},
	})
	defer func() { pub.halt(); pub.close() }()

	// 1. Bob receives all three of Alice's tracks with RTP flowing.
	waitFor(t, 15*time.Second, "bob to receive alice's 3 tracks", func() bool {
		return bobSub.count("alice-mic") > 5 && bobSub.count("alice-cam") > 5 && bobSub.count("alice-screen") > 5
	})
	// 1b. Bob publishes too; Alice receives Bob's media (two-way meeting).
	bobPub := publish(t, dialSignal(t, e, a, s.ID, "publisher", jb.Token), [][3]string{
		{"bob-mic", "bob-main", "microphone"}, {"bob-cam", "bob-main", "camera"},
	})
	waitFor(t, 15*time.Second, "alice to receive bob's tracks", func() bool {
		return aliceSub.count("bob-mic") > 5 && aliceSub.count("bob-cam") > 5
	})
	bobPub.halt()
	bobPub.close()

	// 2. Self-exclusion: Alice never receives her own tracks.
	for _, id := range aliceSub.trackIDs() {
		if strings.HasPrefix(id, "alice-") {
			t.Fatalf("publisher received its own track %s", id)
		}
	}
	// 3. Tracks are persisted with the client-declared sources.
	r := do(t, e, req{Method: "GET", Path: sdk("/sessions/%s/tracks", s.ID), APIKey: a.ReadKey})
	expect(t, r, 200, "")
	var tracks struct {
		Items []struct {
			TrackID       string    `json:"track_id"`
			ParticipantID uuid.UUID `json:"participant_id"`
			Source        string    `json:"source"`
		} `json:"items"`
	}
	r.into(t, &tracks)
	for _, tr := range tracks.Items {
		want := ja.Participant.ID
		if strings.HasPrefix(tr.TrackID, "bob-") {
			want = jb.Participant.ID
		}
		if tr.ParticipantID != want {
			t.Fatalf("track %s attributed to %s, want %s", tr.TrackID, tr.ParticipantID, want)
		}
	}
	for _, want := range []string{`"track_id":"alice-mic"`, `"source":"microphone"`, `"source":"camera"`, `"source":"screen"`} {
		if !strings.Contains(r.Raw, want) {
			t.Fatalf("tracks missing %s: %s", want, r.Raw)
		}
	}
	// 4. Participant state reflects the live connection; speaking detected from audio level.
	waitFor(t, 5*time.Second, "alice publisher+connected state", func() bool {
		r := do(t, e, req{Method: "GET", Path: sdk("/sessions/%s/participants/%s", s.ID, ja.Participant.ID), APIKey: a.ReadKey})
		return strings.Contains(r.Raw, `"is_publisher":true`) && strings.Contains(r.Raw, `"connection_state":"connected"`)
	})
	if !e.events.waitEvent(s.ID, "participant_speaking_changed", 5*time.Second) {
		t.Fatal("speaking detection did not fire")
	}
	for _, ev := range []string{"screen_share_started", "participant_media_state_changed"} {
		if !e.events.waitEvent(s.ID, ev, time2s) {
			t.Fatalf("event %s not emitted", ev)
		}
	}

	// 5. Server-enforced force mute: Alice's audio stops reaching Bob, video continues.
	expect(t, moderate(t, e, a, s.ID, ja.Participant.ID, host, "force-mute", nil), 200, "")
	time.Sleep(400 * time.Millisecond) // policy refresh window (250ms)
	if growing(bobSub, "alice-mic", 600*time.Millisecond) {
		t.Fatal("force-muted audio still forwarded by the SFU")
	}
	if !growing(bobSub, "alice-cam", 600*time.Millisecond) {
		t.Fatal("camera stopped while only audio was muted")
	}
	// Revoke screen: screen packets dropped too.
	expect(t, moderate(t, e, a, s.ID, ja.Participant.ID, host, "revoke-screen", nil), 200, "")
	time.Sleep(400 * time.Millisecond)
	if growing(bobSub, "alice-screen", 600*time.Millisecond) {
		t.Fatal("screen still forwarded after revoke")
	}
	if !growing(bobSub, "alice-cam", 600*time.Millisecond) {
		t.Fatal("stopping the screen share stopped the camera")
	}
	// Clear force mute + self unmute: audio resumes.
	expect(t, moderate(t, e, a, s.ID, ja.Participant.ID, host, "clear-force-mute", nil), 200, "")
	r = do(t, e, req{Method: "PATCH", Path: sdk("/sessions/%s/participants/%s/media-state", s.ID, ja.Participant.ID), APIKey: a.WriteKey, PToken: ja.Token, Body: map[string]any{"microphone_enabled": true}})
	expect(t, r, 200, "")
	time.Sleep(400 * time.Millisecond)
	if !growing(bobSub, "alice-mic", 600*time.Millisecond) {
		t.Fatal("audio did not resume after unmute")
	}

	// 6. Reconnect within the grace window keeps the participant joined.
	bobSub.close()
	bob2 := dialSignal(t, e, a, s.ID, "subscriber", jb.Token)
	defer bob2.close()
	waitFor(t, 15*time.Second, "bob to receive tracks after reconnect", func() bool { return bob2.count("alice-cam") > 5 })
	time.Sleep(2 * mediaService.LeaveGrace)
	for _, ev := range e.events.of(s.ID, "participant_left") {
		if ev.Data["participant_id"] == jb.Participant.ID.String() {
			t.Fatal("fast reconnect recorded a leave")
		}
	}

	// 7. Kick: Alice's connections receive a disconnect frame and close;
	// her tracks end and are detached from Bob.
	expect(t, moderate(t, e, a, s.ID, ja.Participant.ID, host, "kick", map[string]any{"reason": "test"}), 200, "")
	select {
	case <-pub.closed:
	case <-time.After(5 * time.Second):
		t.Fatal("kicked publisher connection not closed")
	}
	if code := pub.disconnectCode(); code != "MEDIA_KICKED" {
		t.Fatalf("publisher disconnect code = %q", code)
	}
	ended := false
	for i := 0; i < 100 && !ended; i++ {
		r = do(t, e, req{Method: "GET", Path: sdk("/sessions/%s/tracks", s.ID), APIKey: a.ReadKey})
		ended = strings.Count(r.Raw, `"ended_at"`) == 5 && !strings.Contains(r.Raw, `"enabled":true`)
		time.Sleep(50 * time.Millisecond)
	}
	if !ended {
		t.Fatalf("published tracks not ended after kick: %.300s", r.Raw)
	}
	if strings.Contains(r.Raw, `"packets_sent":0,`) {
		t.Fatalf("ended track without packet statistics: %s", r.Raw)
	}
	if growing(bob2, "alice-cam", 600*time.Millisecond) {
		t.Fatal("kicked participant's media still forwarded")
	}
	// The kicked participant cannot reconnect.
	if st := wsStatus(t, e, "/v1/media/signal?session_id="+s.ID.String()+"&role=publisher&api_key="+a.ReadKey+"&participant_token="+ja.Token); st != 403 {
		t.Fatalf("kicked participant reconnected: %d", st)
	}
}

func TestWebRTCBreakoutIsolation(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	host, alice, bob := newUser(t, e, a, "Host"), newUser(t, e, a, "Alice"), newUser(t, e, a, "Bob")
	s := createLiveSession(t, e, a, host, nil)
	mustJoin(t, e, a, s.ID, host, nil)
	ja, jb := mustJoin(t, e, a, s.ID, alice, nil), mustJoin(t, e, a, s.ID, bob, nil)
	r := do(t, e, req{Method: "POST", Path: sdk("/sessions/%s/breakout-rooms", s.ID), APIKey: a.WriteKey, Bearer: host.Token, Body: map[string]any{"title": "A"}})
	expect(t, r, 201, "")
	var room struct {
		ID uuid.UUID `json:"id"`
	}
	r.into(t, &room)

	bobSub := dialSignal(t, e, a, s.ID, "subscriber", jb.Token)
	defer bobSub.close()
	pub := publish(t, dialSignal(t, e, a, s.ID, "publisher", ja.Token), [][3]string{{"a-cam", "a", "camera"}})
	defer func() { pub.halt(); pub.close() }()
	waitFor(t, 15*time.Second, "main-room delivery", func() bool { return bobSub.count("a-cam") > 5 })

	// Moving Alice to a breakout room disconnects her main-room connection.
	r = do(t, e, req{Method: "POST", Path: sdk("/sessions/%s/breakout-rooms/%s/participants/%s/move", s.ID, room.ID, ja.Participant.ID), APIKey: a.WriteKey, Bearer: host.Token})
	expect(t, r, 200, "")
	select {
	case <-pub.closed:
	case <-time.After(5 * time.Second):
		t.Fatal("moved participant's main-room connection not closed")
	}
	if code := pub.disconnectCode(); code != "MEDIA_BREAKOUT_MOVED" {
		t.Fatalf("disconnect code = %q", code)
	}
	// Alice publishes inside the breakout room; Bob (main room) must not receive it.
	pub2 := publish(t, dialSignal(t, e, a, s.ID, "publisher", ja.Token, "breakout_room_id", room.ID.String()), [][3]string{{"a-cam-2", "a", "camera"}})
	defer func() { pub2.halt(); pub2.close() }()
	time.Sleep(1500 * time.Millisecond)
	if bobSub.count("a-cam-2") != -1 {
		t.Fatal("breakout media leaked into the main room")
	}
	// Host moves Alice back: her breakout socket is closed and she can
	// publish in the main room again, reaching Bob.
	r = do(t, e, req{Method: "POST", Path: sdk("/sessions/%s/breakout-rooms/participants/%s/return", s.ID, ja.Participant.ID), APIKey: a.WriteKey, Bearer: host.Token})
	expect(t, r, 200, "")
	select {
	case <-pub2.closed:
	case <-time.After(5 * time.Second):
		t.Fatal("breakout connection not closed on return")
	}
	pub3 := publish(t, dialSignal(t, e, a, s.ID, "publisher", ja.Token), [][3]string{{"a-cam-3", "a", "camera"}})
	defer func() { pub3.halt(); pub3.close() }()
	waitFor(t, 15*time.Second, "main-room delivery after return", func() bool { return bobSub.count("a-cam-3") > 5 })
}

// TestWebRTCVoiceRoomIsAudioOnly: the host's audio reaches a listener; video
// is never forwarded in a voice room; a listener cannot publish.
func TestWebRTCVoiceRoomIsAudioOnly(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	host, u := newUser(t, e, a, "Host"), newUser(t, e, a, "Listener")
	r := do(t, e, req{Method: "POST", Path: sdk("/voice-rooms"), APIKey: a.WriteKey, Bearer: host.Token, Body: map[string]any{"title": "Talk", "room_type": "stage"}})
	expect(t, r, 201, "")
	var vr sessionDTO
	r.into(t, &vr)
	expect(t, do(t, e, req{Method: "POST", Path: sdk("/voice-rooms/%s/start", vr.ID), APIKey: a.WriteKey, Bearer: host.Token}), 200, "")
	jh, ju := mustJoin(t, e, a, vr.ID, host, nil), mustJoin(t, e, a, vr.ID, u, nil)
	listener := dialSignal(t, e, a, vr.ID, "subscriber", ju.Token)
	defer listener.close()
	pub := publish(t, dialSignal(t, e, a, vr.ID, "publisher", jh.Token), [][3]string{
		{"host-mic", "h", "microphone"}, {"host-cam", "h", "camera"},
	})
	defer func() { pub.halt(); pub.close() }()
	waitFor(t, 15*time.Second, "listener receives host audio", func() bool { return listener.count("host-mic") > 5 })
	time.Sleep(500 * time.Millisecond)
	if n := listener.count("host-cam"); n > 0 {
		t.Fatalf("voice room forwarded %d video packets", n)
	}
	if st := wsStatus(t, e, "/v1/media/signal?session_id="+vr.ID.String()+"&role=publisher&api_key="+a.ReadKey+"&participant_token="+ju.Token); st != 403 {
		t.Fatalf("listener got a publisher connection: %d", st)
	}
}

// eventParticipant extracts the public participant view carried by a
// participant event (the recorder captures the in-process Go value, so it is
// round-tripped through JSON exactly as a realtime subscriber would see it).
func eventParticipant(t *testing.T, ev recordedEvent) map[string]any {
	t.Helper()
	raw, err := json.Marshal(ev.Data["participant"])
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

// TestWebRTCIdentityTravelsWithMedia — spec §21/§22 ("a WebRTC connection is
// not a person"; a known identity must never surface as an unlabelled tile).
//
//  1. A subscriber learns WHO owns every remote track from the media itself:
//     the forwarded MediaStream id is the publisher's participant id (camera
//     + microphone) or "<participant id>-screen", never the random stream id
//     the publishing browser chose.
//  2. Realtime participant events carry the Auth-resolved display name.
//  3. leave → rejoin restores the SAME participant row (no duplicate), the
//     same display name, and the new tracks are attributed to the same id
//     even though the client minted brand-new track/stream ids.
func TestWebRTCIdentityTravelsWithMedia(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	host, alice, bob := newUser(t, e, a, "Host"), newUser(t, e, a, "Alice Example"), newUser(t, e, a, "Bob")
	s := createLiveSession(t, e, a, host, nil)
	mustJoin(t, e, a, s.ID, host, nil)
	ja, jb := mustJoin(t, e, a, s.ID, alice, nil), mustJoin(t, e, a, s.ID, bob, nil)
	pid := ja.Participant.ID.String()

	bobSub := dialSignal(t, e, a, s.ID, "subscriber", jb.Token)
	defer bobSub.close()
	// Browser-like random stream ids: the subscriber must never see these.
	pub := publish(t, dialSignal(t, e, a, s.ID, "publisher", ja.Token), [][3]string{
		{"t-mic-1", "{b7e3c2d4-browser-stream-1}", "microphone"},
		{"t-cam-1", "{b7e3c2d4-browser-stream-1}", "camera"},
		{"t-scr-1", "{9a1f0c77-browser-stream-2}", "screen"},
	})
	waitFor(t, 15*time.Second, "bob receives alice's 3 tracks", func() bool {
		return bobSub.count("t-mic-1") > 5 && bobSub.count("t-cam-1") > 5 && bobSub.count("t-scr-1") > 5
	})

	// 1. msid == participant identity.
	for _, tc := range []struct{ track, want string }{
		{"t-mic-1", pid}, {"t-cam-1", pid}, {"t-scr-1", pid + "-screen"},
	} {
		if got := bobSub.streamOf(tc.track); got != tc.want {
			t.Fatalf("remote track %s arrived in stream %q, want participant-derived %q", tc.track, got, tc.want)
		}
	}

	// 2. The joined event names the person.
	var joinedEv *recordedEvent
	waitFor(t, 5*time.Second, "alice participant_joined event", func() bool {
		for _, ev := range e.events.of(s.ID, "participant_joined") {
			if ev.Data["participant_id"] == ja.Participant.ID {
				ev := ev
				joinedEv = &ev
				return true
			}
		}
		return false
	})
	if name := eventParticipant(t, *joinedEv)["display_name"]; name != "Alice Example" {
		t.Fatalf("participant_joined carried display_name=%v, want the Auth full name", name)
	}

	// 3. Leave for real (past the grace window), then come back.
	pub.halt()
	pub.close()
	waitFor(t, 3*mediaService.LeaveGrace, "alice's leave recorded", func() bool {
		for _, ev := range e.events.of(s.ID, "participant_left") {
			if ev.Data["participant_id"] == ja.Participant.ID {
				return true
			}
		}
		return false
	})
	ja2 := mustJoin(t, e, a, s.ID, alice, nil)
	if ja2.Participant.ID != ja.Participant.ID {
		t.Fatalf("rejoin created a second participant row %s (original %s)", ja2.Participant.ID, ja.Participant.ID)
	}
	r := do(t, e, req{Method: "GET", Path: sdk("/sessions/%s/participants?limit=100", s.ID), APIKey: a.ReadKey})
	expect(t, r, 200, "")
	var list struct {
		Items []struct {
			ID          uuid.UUID  `json:"id"`
			UserID      *uuid.UUID `json:"user_id"`
			DisplayName *string    `json:"display_name"`
		} `json:"items"`
		Total int `json:"total"`
	}
	r.into(t, &list)
	rows := 0
	for _, p := range list.Items {
		if p.UserID != nil && *p.UserID == alice.ID {
			rows++
			if p.DisplayName == nil || *p.DisplayName != "Alice Example" {
				t.Fatalf("rejoined participant lost its display name: %v", p.DisplayName)
			}
		}
	}
	if rows != 1 {
		t.Fatalf("user has %d participant rows after rejoin, want exactly 1", rows)
	}
	if list.Total != 3 {
		t.Fatalf("session has %d participants after rejoin, want 3 (host, alice, bob)", list.Total)
	}

	// New connection, new random ids — same identity on the wire.
	pub2 := publish(t, dialSignal(t, e, a, s.ID, "publisher", ja2.Token), [][3]string{
		{"t-cam-2", "{0f0f0f0f-browser-stream-3}", "camera"},
	})
	defer func() { pub2.halt(); pub2.close() }()
	waitFor(t, 15*time.Second, "bob receives alice's rejoined camera", func() bool { return bobSub.count("t-cam-2") > 5 })
	if got := bobSub.streamOf("t-cam-2"); got != pid {
		t.Fatalf("after rejoin remote track arrived in stream %q, want %q", got, pid)
	}
	if !e.events.waitEvent(s.ID, "participant_reconnected", 5*time.Second) {
		t.Fatal("rejoin did not emit participant_reconnected")
	}
	var reconnected *recordedEvent
	waitFor(t, 5*time.Second, "alice participant_reconnected event", func() bool {
		for _, ev := range e.events.of(s.ID, "participant_reconnected") {
			if ev.Data["participant_id"] == ja.Participant.ID {
				ev := ev
				reconnected = &ev
				return true
			}
		}
		return false
	})
	if name := eventParticipant(t, *reconnected)["display_name"]; name != "Alice Example" {
		t.Fatalf("participant_reconnected carried display_name=%v", name)
	}
}

// TestWebRTCReconnectSupersedesStaleConnection — spec §11/§17 ("no orphan
// publishers, no ghost tracks, no duplicate users"). A publisher that
// reconnects while its previous socket is still open (a network drop the
// server has not noticed yet) must REPLACE the old connection: the old one
// receives MEDIA_SUPERSEDED, the participant stays joined (no leave, no
// duplicate row), and the subscriber sees media only from the new connection.
func TestWebRTCReconnectSupersedesStaleConnection(t *testing.T) {
	e := getEnv(t)
	a := newTenant(t, e)
	host, alice, bob := newUser(t, e, a, "Host"), newUser(t, e, a, "Alice"), newUser(t, e, a, "Bob")
	s := createLiveSession(t, e, a, host, nil)
	mustJoin(t, e, a, s.ID, host, nil)
	ja, jb := mustJoin(t, e, a, s.ID, alice, nil), mustJoin(t, e, a, s.ID, bob, nil)

	bobSub := dialSignal(t, e, a, s.ID, "subscriber", jb.Token)
	defer bobSub.close()
	old := publish(t, dialSignal(t, e, a, s.ID, "publisher", ja.Token), [][3]string{{"cam-old", "x", "camera"}})
	defer func() { old.halt(); old.close() }()
	waitFor(t, 15*time.Second, "bob receives the first connection's camera", func() bool { return bobSub.count("cam-old") > 5 })

	// Reconnect WITHOUT closing the old socket.
	fresh := publish(t, dialSignal(t, e, a, s.ID, "publisher", ja.Token), [][3]string{{"cam-new", "y", "camera"}})
	defer func() { fresh.halt(); fresh.close() }()

	select {
	case <-old.closed:
	case <-time.After(5 * time.Second):
		t.Fatal("stale publisher connection was not closed by the reconnect")
	}
	if code := old.disconnectCode(); code != "MEDIA_SUPERSEDED" {
		t.Fatalf("stale connection disconnect code = %q, want MEDIA_SUPERSEDED", code)
	}
	waitFor(t, 15*time.Second, "bob receives the new connection's camera", func() bool { return bobSub.count("cam-new") > 5 })
	if growing(bobSub, "cam-old", 600*time.Millisecond) {
		t.Fatal("ghost track: the superseded connection's media is still forwarded")
	}
	// Still one participant, still joined, no leave recorded.
	time.Sleep(2 * mediaService.LeaveGrace)
	for _, ev := range e.events.of(s.ID, "participant_left") {
		if ev.Data["participant_id"] == ja.Participant.ID {
			t.Fatal("superseding a connection recorded a leave")
		}
	}
	r := do(t, e, req{Method: "GET", Path: sdk("/sessions/%s/participants/%s", s.ID, ja.Participant.ID), APIKey: a.ReadKey})
	expect(t, r, 200, "")
	if !strings.Contains(r.Raw, `"connection_state":"connected"`) {
		t.Fatalf("participant not connected after reconnect: %.300s", r.Raw)
	}
	// Invariant: whatever the order of the old connection's "track ended" and
	// the new connection's "track started", camera_enabled ends up true while
	// the new camera is live. (Loopback timing ends the old track first; the
	// reverse order is guarded in sfu_hooks.sourceChanged via CountLiveTracks.)
	waitFor(t, 5*time.Second, "old camera track ended", func() bool {
		tr := do(t, e, req{Method: "GET", Path: sdk("/sessions/%s/tracks", s.ID), APIKey: a.ReadKey})
		return strings.Contains(tr.Raw, `"track_id":"cam-old"`) && strings.Count(tr.Raw, `"ended_at"`) >= 1
	})
	time.Sleep(300 * time.Millisecond)
	r = do(t, e, req{Method: "GET", Path: sdk("/sessions/%s/participants/%s", s.ID, ja.Participant.ID), APIKey: a.ReadKey})
	if !strings.Contains(r.Raw, `"camera_enabled":true`) {
		t.Fatalf("late track-ended from the superseded connection cleared camera_enabled: %.400s", r.Raw)
	}
}

// TestWebRTCMuteAndScreenShareLifecycle — spec §23/§24.
//
//	UNMUTED→MUTED→UNMUTED→MUTED→UNMUTED   (server-authoritative, RTP-level)
//	UNMUTED→MUTED→DISCONNECT→RECONNECT→UNMUTED
//	SCREEN: START→PUBLISH→SUBSCRIBE→STOP→CLEANUP→START AGAIN (on a new publisher
//	connection here; restart on the SAME PeerConnection, with camera and mic
//	uninterrupted, is covered by TestWebSDKInterop on libwebrtc)
func TestWebRTCMuteAndScreenShareLifecycle(t *testing.T) {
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
		{"m-mic", "a", "microphone"}, {"m-cam", "a", "camera"}, {"m-scr", "a-scr", "screen"},
	})
	waitFor(t, 15*time.Second, "bob receives mic, cam, screen", func() bool {
		return bobSub.count("m-mic") > 5 && bobSub.count("m-cam") > 5 && bobSub.count("m-scr") > 5
	})
	settle := func() { time.Sleep(400 * time.Millisecond) } // policy refresh window (250ms)

	// 1. Repeated mute/unmute: audio stops and resumes every cycle, video never stops.
	for i := 0; i < 3; i++ {
		expect(t, moderate(t, e, a, s.ID, pid, host, "mute", nil), 200, "")
		settle()
		if growing(bobSub, "m-mic", 500*time.Millisecond) {
			t.Fatalf("cycle %d: muted audio still forwarded", i)
		}
		if !growing(bobSub, "m-cam", 500*time.Millisecond) {
			t.Fatalf("cycle %d: camera stopped while muting audio", i)
		}
		expect(t, moderate(t, e, a, s.ID, pid, host, "unmute", nil), 200, "")
		settle()
		if !growing(bobSub, "m-mic", 500*time.Millisecond) {
			t.Fatalf("cycle %d: audio did not resume after unmute", i)
		}
	}

	// 2. MUTED → DISCONNECT → RECONNECT → still muted (server is authoritative),
	// then UNMUTED → audio flows on the NEW connection.
	expect(t, moderate(t, e, a, s.ID, pid, host, "mute", nil), 200, "")
	settle()
	pub.halt()
	pub.close()
	pub2 := publish(t, dialSignal(t, e, a, s.ID, "publisher", ja.Token), [][3]string{
		{"r-mic", "b", "microphone"}, {"r-cam", "b", "camera"},
	})
	defer func() { pub2.halt(); pub2.close() }()
	waitFor(t, 15*time.Second, "bob receives the reconnected camera", func() bool { return bobSub.count("r-cam") > 5 })
	r := do(t, e, req{Method: "GET", Path: sdk("/sessions/%s/participants/%s", s.ID, pid), APIKey: a.ReadKey})
	expect(t, r, 200, "")
	if !strings.Contains(r.Raw, `"is_muted":true`) {
		t.Fatalf("mute lost across reconnect: %.300s", r.Raw)
	}
	if growing(bobSub, "r-mic", 500*time.Millisecond) {
		t.Fatal("reconnect bypassed the server-side mute")
	}
	expect(t, moderate(t, e, a, s.ID, pid, host, "unmute", nil), 200, "")
	settle()
	if !growing(bobSub, "r-mic", 500*time.Millisecond) {
		t.Fatal("audio did not recover after reconnect + unmute (permanently muted)")
	}

	// 3. Screen share: stop → server cleanup → start again.
	pub3 := publish(t, dialSignal(t, e, a, s.ID, "publisher", ja.Token), [][3]string{{"s1-scr", "scr1", "screen"}})
	waitFor(t, 15*time.Second, "bob receives screen share #1", func() bool { return bobSub.count("s1-scr") > 5 })
	waitFor(t, 5*time.Second, "screen_share_active=true", func() bool {
		r := do(t, e, req{Method: "GET", Path: sdk("/sessions/%s/participants/%s", s.ID, pid), APIKey: a.ReadKey})
		return strings.Contains(r.Raw, `"screen_share_active":true`)
	})
	pub3.halt()
	pub3.close() // share ends externally (browser "Stop sharing" / tab closed)
	// Cleanup is server-authoritative: flag off, track row ended, event emitted.
	stoppedBefore := len(e.events.of(s.ID, "screen_share_stopped"))
	waitFor(t, 5*time.Second, "screen share #1 cleaned up server-side", func() bool {
		p := do(t, e, req{Method: "GET", Path: sdk("/sessions/%s/participants/%s", s.ID, pid), APIKey: a.ReadKey})
		tr := do(t, e, req{Method: "GET", Path: sdk("/sessions/%s/tracks", s.ID), APIKey: a.ReadKey})
		var tracks struct {
			Items []struct {
				TrackID string  `json:"track_id"`
				EndedAt *string `json:"ended_at"`
			} `json:"items"`
		}
		tr.into(t, &tracks)
		ended := false
		for _, it := range tracks.Items {
			if it.TrackID == "s1-scr" && it.EndedAt != nil {
				ended = true
			}
		}
		return ended && strings.Contains(p.Raw, `"screen_share_active":false`)
	})
	if len(e.events.of(s.ID, "screen_share_stopped")) <= stoppedBefore {
		t.Fatal("screen_share_stopped not emitted when the share ended")
	}
	// pub3 superseded pub2 (one publisher connection per participant), so the
	// person reconnects once with mic + camera + a new share.
	pub4 := publish(t, dialSignal(t, e, a, s.ID, "publisher", ja.Token), [][3]string{
		{"s2-mic", "c", "microphone"}, {"s2-cam", "c", "camera"}, {"s2-scr", "scr2", "screen"},
	})
	defer func() { pub4.halt(); pub4.close() }()
	waitFor(t, 15*time.Second, "bob receives screen share #2 (restart)", func() bool {
		return bobSub.count("s2-scr") > 5 && bobSub.count("s2-cam") > 5 && bobSub.count("s2-mic") > 5
	})
	waitFor(t, 5*time.Second, "screen_share_active=true after restart", func() bool {
		r := do(t, e, req{Method: "GET", Path: sdk("/sessions/%s/participants/%s", s.ID, pid), APIKey: a.ReadKey})
		return strings.Contains(r.Raw, `"screen_share_active":true`)
	})
	if growing(bobSub, "s1-scr", 500*time.Millisecond) {
		t.Fatal("ghost screen-share track: share #1 still forwarded after it ended")
	}
	if n := len(e.events.of(s.ID, "screen_share_started")); n < 2 {
		t.Fatalf("screen_share_started emitted %d times, want ≥2 (start + restart)", n)
	}
}
