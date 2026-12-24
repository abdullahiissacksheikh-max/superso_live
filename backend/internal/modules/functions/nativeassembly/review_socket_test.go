package nativeassembly

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"

	sp "superso.io/core/internal/modules/functions/supervisorproof"
)

func TestProfileReviewSocket(t *testing.T) {
	uid := uint32(os.Geteuid() + 1)
	transport := &sp.ReviewTransport{UID: uid}
	base := Profile{Stage: "production", ArtifactReviews: true, ReviewTransport: transport}
	for _, c := range []struct {
		name   string
		stage  string
		socket string
		noTx   bool
		want   bool
	}{
		{"absent keeps default", "staging", "", false, true},
		{"absent without transport", "staging", "", true, true},
		{"staging default explicit", "staging", "/run/superso-artifact-review/request.sock", false, true},
		{"production scoped", "production", "/run/superso-artifact-review-production/request.sock", false, true},
		{"unscoped root for production", "production", "/run/superso-artifact-review/request.sock", false, false},
		{"absent for production fails closed", "production", "", false, false},
		{"absent for development fails closed", "development", "", false, false},
		{"absent without transport, production", "production", "", true, true},
		{"socket without transport", "production", "/run/superso-artifact-review-production/request.sock", true, false},
		{"foreign stage root", "production", "/run/superso-artifact-review-staging/request.sock", false, false},
		{"relative", "production", "run/superso-artifact-review-production/request.sock", false, false},
		{"traversal", "production", "/run/superso-artifact-review-production/../x/request.sock", false, false},
		{"wrong prefix", "production", "/tmp/superso-artifact-review-production/request.sock", false, false},
		{"unknown suffix", "production", "/run/superso-artifact-review-prod/request.sock", false, false},
		{"wrong file", "production", "/run/superso-artifact-review-production/other.sock", false, false},
		{"trailing slash", "production", "/run/superso-artifact-review-production/request.sock/", false, false},
	} {
		p := base
		p.Stage, p.ReviewSocket = c.stage, c.socket
		if c.noTx {
			p.ReviewTransport, p.ArtifactReviews = nil, false
		}
		if got := p.reviewValid(); got != c.want {
			t.Fatalf("%s: got %v want %v", c.name, got, c.want)
		}
	}
	// Existing profiles without the field are unchanged: no key is emitted and
	// strict decoding of an old document still works.
	raw, e := json.Marshal(Profile{Stage: "staging"})
	if e != nil || bytes.Contains(raw, []byte("ReviewSocket")) {
		t.Fatal("ReviewSocket must be omitted when absent")
	}
	var q Profile
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if d.Decode(&q) != nil || q.ReviewSocket != "" {
		t.Fatal("old profile decode")
	}
}
