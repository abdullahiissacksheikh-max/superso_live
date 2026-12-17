package workerapi

import (
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// Reviewer parser regression only: TLS state is supplied directly. Actual TLS
// handshake/revocation acceptance belongs to the separate real transport tests.
func TestReviewHeartbeatRejectsCaseAliasesBeforeDispatch(t *testing.T) {
	leaf := &x509.Certificate{Raw: []byte("synthetic-review-leaf")}
	sum := sha256.Sum256(leaf.Raw)
	registry := registryFixture{Worker{ID: uuid.New(), Pool: "execution", CertificateFingerprint: hex.EncodeToString(sum[:])}}
	backend := &backendFixture{}
	base := `{"lease_token":"` + strings.Repeat("x", 32) + `","lease_id":"` + uuid.NewString() + `","generation":1,"phase":"leased"}`
	for _, alias := range []string{`"Generation":2`, `"Phase":"running"`, `"Lease_Token":"` + strings.Repeat("y", 32) + `"`, `"OBSERVED_MEMORY_BYTES":10`} {
		t.Run(strings.Split(alias, ":")[0], func(t *testing.T) {
			req := httptest.NewRequest("POST", "/internal/v1/functions/jobs/"+uuid.NewString()+"/heartbeat", strings.NewReader(strings.TrimSuffix(base, "}")+","+alias+"}"))
			req.SetPathValue("jobId", uuid.NewString())
			req.Header.Set("Content-Type", "application/json")
			req.TLS = &tls.ConnectionState{PeerCertificates: []*x509.Certificate{leaf}, VerifiedChains: [][]*x509.Certificate{{leaf}}}
			rec := httptest.NewRecorder()
			heartbeat(rec, req, registry, backend)
			if rec.Code != 400 || backend.calls.Load() != 0 {
				t.Fatalf("alias accepted: status=%d calls=%d", rec.Code, backend.calls.Load())
			}
		})
	}
}
