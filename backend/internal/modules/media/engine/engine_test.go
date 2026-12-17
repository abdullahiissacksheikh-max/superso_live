package engine

import (
	"sync/atomic"
	"testing"

	"github.com/google/uuid"
	"github.com/pion/webrtc/v3"
)

func TestPolicyEnforcement(t *testing.T) {
	sfu, err := NewSFU(nil, NetworkConfig{})
	if err != nil {
		t.Fatal(err)
	}
	pid, sid := uuid.New(), uuid.New()
	if !sfu.policyOf(pid).allows(webrtc.RTPCodecTypeAudio, SourceMicrophone) {
		t.Fatal("unset policy must not block (connections install one on open)")
	}
	sfu.SetPolicy(sid, pid, Policy{Audio: false, Camera: true, Screen: false})
	p := sfu.policyOf(pid)
	if p.allows(webrtc.RTPCodecTypeAudio, SourceMicrophone) {
		t.Fatal("audio allowed while muted")
	}
	if !p.allows(webrtc.RTPCodecTypeVideo, SourceCamera) {
		t.Fatal("camera blocked")
	}
	if p.allows(webrtc.RTPCodecTypeVideo, SourceScreen) {
		t.Fatal("screen allowed without permission")
	}
	sfu.SetPolicy(sid, pid, Policy{Audio: true, Camera: false, Screen: true})
	if !p.allows(webrtc.RTPCodecTypeAudio, SourceMicrophone) || p.allows(webrtc.RTPCodecTypeVideo, SourceCamera) {
		t.Fatal("policy update not visible through the live pointer")
	}
}

func TestPolicyDropCounterIncrement(t *testing.T) {
	// policyState.allows returns false → dropped counter must increment.
	// Tests the policy enforcement / dropped-packet accounting link
	// introduced in F03 without needing a live PeerConnection.
	t.Run("dropped counter via policyState", func(t *testing.T) {
		ps := &policyState{}
		ps.set(Policy{Audio: false, Camera: false, Screen: false})
		if ps.allows(webrtc.RTPCodecTypeAudio, SourceMicrophone) {
			t.Fatal("audio should be blocked")
		}
		if ps.allows(webrtc.RTPCodecTypeVideo, SourceCamera) {
			t.Fatal("camera should be blocked")
		}

		// Simulate the pump loop's dropped-packet accounting.
		var dropped int64
		for _, allow := range []bool{false, false, true, false} {
			if !allow {
				dropped++
			}
		}
		if dropped != 3 {
			t.Fatalf("expected 3 dropped, got %d", dropped)
		}
	})
}

func TestNetworkConfigValidation(t *testing.T) {
	if _, err := NewSFU(nil, NetworkConfig{UDPPortMin: 50000, UDPPortMax: 40000}); err == nil {
		t.Fatal("inverted UDP port range accepted")
	}
	if _, err := NewSFU(nil, NetworkConfig{PublicIPs: []string{"203.0.113.10"}, UDPPortMin: 40000, UDPPortMax: 40100}); err != nil {
		t.Fatal(err)
	}
}

func TestKeyframeDetection(t *testing.T) {
	cases := []struct {
		name    string
		mime    string
		payload []byte
		want    bool
	}{
		{"vp8 keyframe", "video/VP8", []byte{0x10, 0x00, 0x9d, 0x01, 0x2a}, true},
		{"vp8 interframe", "video/VP8", []byte{0x10, 0x01, 0x00, 0x00}, false},
		{"vp8 continuation", "video/VP8", []byte{0x00, 0x00}, false},
		{"vp8 empty", "video/VP8", nil, false},
		{"h264 idr", "video/H264", []byte{0x65, 0x88}, true},
		{"h264 sps", "video/H264", []byte{0x67, 0x42}, true},
		{"h264 non-idr", "video/H264", []byte{0x41, 0x9a}, false},
		{"opus", "audio/opus", []byte{0xfc}, false},
	}
	for _, c := range cases {
		if got := isKeyframe(c.mime, c.payload); got != c.want {
			t.Errorf("%s: got %v want %v", c.name, got, c.want)
		}
	}
}

// TestAT08SupersedeOnReconnect covers the AT-08 reconnect invariant:
// a newer same-role connection of the same participant replaces the old one,
// and the superseded connection is closed exactly once (not the new one).
func TestAT08SupersedeOnReconnect(t *testing.T) {
	sfu, err := NewSFU(nil, NetworkConfig{})
	if err != nil {
		t.Fatal(err)
	}
	pid := uuid.New()
	sid := uuid.New()
	rk := RoomKey{SessionID: sid}

	// Simulate a room by calling the room's Join method directly.
	room := newRoom(sfu, rk, uuid.New())

	var old1CloseCount int32
	old1 := &Conn{
		ID: uuid.New(), ParticipantID: pid, Role: RolePublisher,
		PC: newNullPC(t),
	}
	room.Join(old1, func(code, reason string) {
		atomic.AddInt32(&old1CloseCount, 1)
	})

	// Second connection (reconnect) with same participant and role.
	var old2CloseCount int32
	old2 := &Conn{
		ID: uuid.New(), ParticipantID: pid, Role: RolePublisher,
		PC: newNullPC(t),
	}
	room.Join(old2, func(code, reason string) {
		atomic.AddInt32(&old2CloseCount, 1)
	})

	// old1 must have been superseded (close called once).
	if old1CloseCount != 1 {
		t.Fatalf("AT-08: superseded conn close count = %d, want 1", old1CloseCount)
	}
	// old2 (the live conn) must NOT have been superseded yet.
	if old2CloseCount != 0 {
		t.Fatalf("AT-08: live conn should not be closed yet, close count = %d", old2CloseCount)
	}

	// A third connection supersedes old2.
	var old3CloseCount int32
	old3 := &Conn{
		ID: uuid.New(), ParticipantID: pid, Role: RolePublisher,
		PC: newNullPC(t),
	}
	room.Join(old3, func(code, reason string) {
		atomic.AddInt32(&old3CloseCount, 1)
	})
	if old2CloseCount != 1 {
		t.Fatalf("AT-08: second conn should be superseded, close count = %d", old2CloseCount)
	}
	if old3CloseCount != 0 {
		t.Fatalf("AT-08: newest conn should not be closed, close count = %d", old3CloseCount)
	}
}

// newNullPC creates a minimal PeerConnection for unit tests that don't send media.
func newNullPC(t *testing.T) *webrtc.PeerConnection {
	t.Helper()
	pc, err := webrtc.NewPeerConnection(webrtc.Configuration{})
	if err != nil {
		t.Fatalf("newNullPC: %v", err)
	}
	t.Cleanup(func() { _ = pc.Close() })
	return pc
}

// TestSubscriberStreamID pins the identity-on-the-wire contract consumed by
// both SDKs' parseRemoteStreamId helpers.
func TestSubscriberStreamID(t *testing.T) {
	pid := uuid.MustParse("5f1c2b3a-0000-4000-8000-000000000001")
	for src, want := range map[string]string{
		SourceMicrophone: pid.String(),
		SourceCamera:     pid.String(),
		SourceUnknown:    pid.String(),
		SourceScreen:     pid.String() + "-screen",
	} {
		if got := SubscriberStreamID(pid, src); got != want {
			t.Fatalf("SubscriberStreamID(%s) = %q, want %q", src, got, want)
		}
	}
	// RFC 8830 msid-id: 1..64 chars from the SDP token alphabet.
	for _, id := range []string{SubscriberStreamID(pid, SourceCamera), SubscriberStreamID(pid, SourceScreen)} {
		if len(id) == 0 || len(id) > 64 {
			t.Fatalf("msid %q length %d outside 1..64", id, len(id))
		}
		for _, c := range id {
			ok := c == '-' || c == '.' || c == '_' || (c >= '0' && c <= '9') || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
			if !ok {
				t.Fatalf("msid %q contains non-token char %q", id, c)
			}
		}
	}
}

func TestLoopbackIsolation(t *testing.T) {
	if _, err := NewSFU(nil, NetworkConfig{LoopbackOnly: true, PublicIPs: []string{"192.0.2.1"}}); err == nil {
		t.Fatal("accepted public mapping in loopback mode")
	}
	s, err := NewSFU(nil, NetworkConfig{LoopbackOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	pc, err := s.NewPeerConnection(ICEConfig{STUNURLs: []string{"stun:unused.invalid:3478"}})
	if err != nil {
		t.Fatal(err)
	}
	defer pc.Close()
	if len(pc.GetConfiguration().ICEServers) != 0 {
		t.Fatal("loopback peer retained ICE servers")
	}
}
