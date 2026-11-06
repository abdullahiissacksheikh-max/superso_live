package tests

import (
	"fmt"

	"github.com/pion/sdp/v3"
)

// RFC 3264 §6.1 offer/answer direction rules, as enforced by current browsers
// (libwebrtc rejects a violating answer in setRemoteDescription, e.g.
// "Failed to set remote answer sdp: Incompatible send direction"). Pion's own
// client does not enforce them, so the e2e harness checks every answer the
// SFU sends a publisher BEFORE applying it, like a browser would.
//
//   - the answerer may send on an m-line only if the offerer can receive;
//   - the answerer may receive on an m-line only if the offerer can send.
func checkAnswerDirections(offerSDP, answerSDP string) error {
	offer, answer := &sdp.SessionDescription{}, &sdp.SessionDescription{}
	if err := offer.UnmarshalString(offerSDP); err != nil {
		return fmt.Errorf("parse offer: %w", err)
	}
	if err := answer.UnmarshalString(answerSDP); err != nil {
		return fmt.Errorf("parse answer: %w", err)
	}
	offered := map[string]string{}
	for _, m := range offer.MediaDescriptions {
		if mid, ok := m.Attribute("mid"); ok {
			offered[mid] = mediaDirection(m)
		}
	}
	for _, m := range answer.MediaDescriptions {
		mid, ok := m.Attribute("mid")
		if !ok || m.MediaName.Port.Value == 0 { // rejected m-line: no direction semantics
			continue
		}
		od, found := offered[mid]
		if !found {
			return fmt.Errorf("answer has mid %q that was not offered", mid)
		}
		ad := mediaDirection(m)
		if dirSends(ad) && !dirReceives(od) {
			return fmt.Errorf("mid %s: offer %s, answer %s — the answerer would send but the offerer does not receive", mid, od, ad)
		}
		if dirReceives(ad) && !dirSends(od) {
			return fmt.Errorf("mid %s: offer %s, answer %s — the answer expects the offerer to send, but the offer does not send", mid, od, ad)
		}
	}
	return nil
}

func mediaDirection(m *sdp.MediaDescription) string {
	for _, d := range []string{"sendrecv", "sendonly", "recvonly", "inactive"} {
		if _, ok := m.Attribute(d); ok {
			return d
		}
	}
	return "sendrecv" // RFC 4566 default
}

func dirSends(d string) bool    { return d == "sendrecv" || d == "sendonly" }
func dirReceives(d string) bool { return d == "sendrecv" || d == "recvonly" }
