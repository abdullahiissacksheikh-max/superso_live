package engine

import (
	"fmt"

	"github.com/pion/sdp/v3"
	"github.com/pion/webrtc/v3"
)

// answerPublisherOffer applies a publisher's (re-)offer and returns the
// answer to send to the client.
//
// Why the answer sent to the client is post-processed (conformAnswerDirections):
// A browser stops a screen share with pc.removeTrack(sender) and renegotiates
// on the same PeerConnection. The removed transceiver becomes `recvonly` in
// the re-offer. RFC 3264 §6.1 then allows the answerer only `sendonly` or
// `inactive` for that m-line. Pion v3 (v3.2.40) keeps the SFU-side transceiver
// it created for the incoming track at `recvonly` and writes that into the
// answer (`t.Direction()` in addTransceiverSDP); v3 has no public way to change
// a transceiver's direction. libwebrtc (Chrome, Safari, flutter_webrtc) rejects
// that answer — "Failed to set remote answer sdp: Incompatible send
// direction" — which leaves the browser's publisher connection in
// have-local-offer, so every later renegotiation (including the next screen
// share) fails as well.
//
// Pion refuses a modified local answer ("new sdp does not match previous
// answer"), so Pion's own answer is applied locally and the client receives
// the RFC-conformant variant. They differ ONLY in the direction attribute of
// m-lines where neither side sends media: the offerer declared it will not
// send, and the SFU never sends on a publisher connection. Media behaviour is
// therefore identical on both sides. Pion's receiver handling is unaffected:
// it already stopped the old receiver when the offer dropped the track's SSRC
// (TrackEnded → screen_share_stopped), and a later sendrecv offer on the same
// m-line is answered `recvonly` again (compliant, sent unchanged), so the
// transceiver can still be reused, e.g. via replaceTrack.
//
// On failure it returns the client-facing message (unchanged from before)
// and the underlying error for the server log.
func answerPublisherOffer(pc *webrtc.PeerConnection, offerSDP string) (answerSDP, public string, err error) {
	if err := pc.SetRemoteDescription(webrtc.SessionDescription{Type: webrtc.SDPTypeOffer, SDP: offerSDP}); err != nil {
		return "", "invalid offer", err
	}
	answer, err := pc.CreateAnswer(nil)
	if err != nil {
		return "", "failed to create answer", err
	}
	if err := pc.SetLocalDescription(answer); err != nil {
		return "", "failed to set local description", err
	}
	conformed, err := conformAnswerDirections(offerSDP, answer.SDP)
	if err != nil {
		return "", "failed to create answer", err
	}
	return conformed, "", nil
}

// conformAnswerDirections makes every m-line direction of answerSDP compatible
// with the offer (RFC 3264 §6.1): the answerer may send only if the offerer
// receives, and receive only if the offerer sends. Incompatible directions
// are narrowed (e.g. recvonly answering a recvonly offer → inactive).
// Returns answerSDP unchanged when it is already compliant.
func conformAnswerDirections(offerSDP, answerSDP string) (string, error) {
	offer, answer := &sdp.SessionDescription{}, &sdp.SessionDescription{}
	if err := offer.UnmarshalString(offerSDP); err != nil {
		return "", fmt.Errorf("parse offer: %w", err)
	}
	if err := answer.UnmarshalString(answerSDP); err != nil {
		return "", fmt.Errorf("parse answer: %w", err)
	}
	offered := make(map[string]string, len(offer.MediaDescriptions))
	for _, m := range offer.MediaDescriptions {
		if mid, ok := m.Attribute(sdp.AttrKeyMID); ok {
			offered[mid] = sdpDirection(m)
		}
	}
	changed := false
	for _, m := range answer.MediaDescriptions {
		mid, ok := m.Attribute(sdp.AttrKeyMID)
		if !ok || m.MediaName.Port.Value == 0 {
			continue // rejected m-line
		}
		od, found := offered[mid]
		if !found {
			continue
		}
		ad := sdpDirection(m)
		send, recv := dirHasSend(ad), dirHasRecv(ad)
		if send && !dirHasRecv(od) {
			send = false
		}
		if recv && !dirHasSend(od) {
			recv = false
		}
		if want := dirFrom(send, recv); want != ad {
			setSDPDirection(m, want)
			changed = true
		}
	}
	if !changed {
		return answerSDP, nil
	}
	out, err := answer.Marshal()
	if err != nil {
		return "", fmt.Errorf("marshal answer: %w", err)
	}
	return string(out), nil
}

var sdpDirections = []string{"sendrecv", "sendonly", "recvonly", "inactive"}

func sdpDirection(m *sdp.MediaDescription) string {
	for _, d := range sdpDirections {
		if _, ok := m.Attribute(d); ok {
			return d
		}
	}
	return "sendrecv" // RFC 4566 default
}

func setSDPDirection(m *sdp.MediaDescription, d string) {
	for i, a := range m.Attributes {
		for _, known := range sdpDirections {
			if a.Key == known {
				m.Attributes[i] = sdp.NewPropertyAttribute(d)
				return
			}
		}
	}
	m.Attributes = append(m.Attributes, sdp.NewPropertyAttribute(d))
}

func dirHasSend(d string) bool { return d == "sendrecv" || d == "sendonly" }
func dirHasRecv(d string) bool { return d == "sendrecv" || d == "recvonly" }

func dirFrom(send, recv bool) string {
	switch {
	case send && recv:
		return "sendrecv"
	case send:
		return "sendonly"
	case recv:
		return "recvonly"
	}
	return "inactive"
}
