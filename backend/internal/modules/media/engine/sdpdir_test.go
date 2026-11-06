package engine

import (
	"fmt"
	"strings"
	"testing"

	"github.com/pion/sdp/v3"
	"github.com/pion/webrtc/v3"
)

// TestPublisherAnswerDirectionsAcrossScreenShareCycles is the database-free
// regression test for "Failed to set remote answer sdp: Incompatible send
// direction" (physical acceptance, screen-share stop). A client publisher adds
// camera + microphone, then starts and stops a screen share three times on the
// same PeerConnection (addTrack / removeTrack + re-offer, exactly what a
// browser does). Every SFU answer must satisfy RFC 3264 §6.1 against its
// offer — the rule libwebrtc enforces — and the client must accept it.
func TestPublisherAnswerDirectionsAcrossScreenShareCycles(t *testing.T) {
	sfu, err := NewSFU(nil, NetworkConfig{})
	if err != nil {
		t.Fatal(err)
	}
	server, err := sfu.NewPeerConnection(ICEConfig{})
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	client, err := webrtc.NewPeerConnection(webrtc.Configuration{})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	addTrack := func(id, kind string) *webrtc.RTPSender {
		mime := webrtc.MimeTypeVP8
		if kind == "audio" {
			mime = webrtc.MimeTypeOpus
		}
		tr, err := webrtc.NewTrackLocalStaticRTP(webrtc.RTPCodecCapability{MimeType: mime}, id, "s-"+id)
		if err != nil {
			t.Fatal(err)
		}
		s, err := client.AddTrack(tr)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	negotiate := func(step string) string {
		offer, err := client.CreateOffer(nil)
		if err != nil {
			t.Fatalf("%s: create offer: %v", step, err)
		}
		if err := client.SetLocalDescription(offer); err != nil {
			t.Fatalf("%s: set local offer: %v", step, err)
		}
		answer, public, err := answerPublisherOffer(server, offer.SDP)
		if err != nil {
			t.Fatalf("%s: SFU answer failed (%s): %v", step, public, err)
		}
		if err := rfc3264Violation(offer.SDP, answer); err != nil {
			t.Fatalf("%s: answer rejected by browser rule: %v", step, err)
		}
		if err := client.SetRemoteDescription(webrtc.SessionDescription{Type: webrtc.SDPTypeAnswer, SDP: answer}); err != nil {
			t.Fatalf("%s: client set answer: %v", step, err)
		}
		return answer
	}

	addTrack("mic", "audio")
	addTrack("cam", "video")
	negotiate("publish camera + microphone")
	for i := 1; i <= 3; i++ {
		screen := addTrack(fmt.Sprintf("scr-%d", i), "video")
		negotiate(fmt.Sprintf("cycle %d start", i))
		if err := client.RemoveTrack(screen); err != nil {
			t.Fatal(err)
		}
		answer := negotiate(fmt.Sprintf("cycle %d stop", i))
		// Camera and microphone stay received by the SFU.
		if n := strings.Count(answer, "a=recvonly"); n != 2 {
			t.Fatalf("cycle %d stop: %d recvonly m-lines in the answer, want 2 (camera + microphone)\n%s", i, n, answer)
		}
	}
}

func TestConformAnswerDirectionsLeavesCompliantAnswersUntouched(t *testing.T) {
	offer := "v=0\r\no=- 1 1 IN IP4 0.0.0.0\r\ns=-\r\nt=0 0\r\n" +
		"m=video 9 UDP/TLS/RTP/SAVPF 96\r\nc=IN IP4 0.0.0.0\r\na=mid:0\r\na=sendrecv\r\na=rtpmap:96 VP8/90000\r\n"
	answer := strings.Replace(offer, "a=sendrecv", "a=recvonly", 1)
	got, err := conformAnswerDirections(offer, answer)
	if err != nil {
		t.Fatal(err)
	}
	if got != answer {
		t.Fatalf("compliant answer was rewritten:\n%s", got)
	}
	// recvonly offer + recvonly answer → inactive.
	bad := strings.Replace(offer, "a=sendrecv", "a=recvonly", 1)
	got, err = conformAnswerDirections(bad, bad)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "a=inactive") || strings.Contains(got, "a=recvonly") {
		t.Fatalf("violating answer not narrowed to inactive:\n%s", got)
	}
}

// rfc3264Violation reports an answer direction that libwebrtc would reject.
func rfc3264Violation(offerSDP, answerSDP string) error {
	o, a := &sdp.SessionDescription{}, &sdp.SessionDescription{}
	if err := o.UnmarshalString(offerSDP); err != nil {
		return err
	}
	if err := a.UnmarshalString(answerSDP); err != nil {
		return err
	}
	od := map[string]string{}
	for _, m := range o.MediaDescriptions {
		mid, _ := m.Attribute(sdp.AttrKeyMID)
		od[mid] = sdpDirection(m)
	}
	for _, m := range a.MediaDescriptions {
		if m.MediaName.Port.Value == 0 {
			continue
		}
		mid, _ := m.Attribute(sdp.AttrKeyMID)
		ad, off := sdpDirection(m), od[mid]
		if (dirHasSend(ad) && !dirHasRecv(off)) || (dirHasRecv(ad) && !dirHasSend(off)) {
			return fmt.Errorf("mid %s: offer %s, answer %s", mid, off, ad)
		}
	}
	return nil
}
