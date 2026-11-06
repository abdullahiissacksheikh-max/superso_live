package engine

import (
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
