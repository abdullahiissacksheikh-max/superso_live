package api

import "testing"

func TestOwnerListenerPathScope(t *testing.T) {
	const id = "b6062641-2566-41a1-b09c-0f2258aa383c"
	for _, path := range []string{"/v1/media/signal", "/api/v1/projects/" + id + "/media/voice-rooms/" + id + "/participants", "/v1/media/sessions/" + id + "/e2ee/keys", "/internal/sip/webhook", "/internal/rtmp/webhook", "/internal/sip/africastalking/webhook"} {
		if !ownerPath.MatchString(path) {
			t.Error(path)
		}
	}
	for _, path := range []string{"/ready", "/internal/sip/webhook/other", "/api/v1/admin/me", "/v1/media/worker/claim", "/v1/media/sessions", "/v1/media/sessions/" + id + "/../worker", "/v1/media/sessions/" + id + "/%2f", "/v1/media/sessions/by-join-token"} {
		if ownerPath.MatchString(path) {
			t.Error(path)
		}
	}
}
