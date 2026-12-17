package workerapi

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/artifact"
	"superso.io/core/internal/modules/functions/artifactclosure"
	"superso.io/core/internal/modules/functions/workerengine"
)

// In-memory facade fixtures only. Common actual mTLS/registry/rate middleware
// is tested separately; this test does not qualify a worker or artifact.
type artifactServiceFixture struct {
	calls int
	body  []byte
	err   error
}

func (s *artifactServiceFixture) Upload(_ context.Context, p workerengine.Peer, id uuid.UUID, proof workerengine.Proof, r io.Reader) (artifactclosure.Ack, error) {
	s.calls++
	b, e := io.ReadAll(r)
	s.body = b
	if e != nil {
		return artifactclosure.Ack{}, e
	}
	return artifactclosure.Ack{Accepted: true}, s.err
}
func (s *artifactServiceFixture) Register(_ context.Context, p workerengine.Peer, id uuid.UUID, r artifactclosure.Register) (artifactclosure.Artifact, error) {
	s.calls++
	return artifactclosure.Artifact{ID: uuid.New(), SHA256: r.SHA256, SizeBytes: r.SizeBytes, State: "quarantined"}, s.err
}
func artifactRequest(t *testing.T, method, path string, body []byte) *http.Request {
	t.Helper()
	r := httptest.NewRequest(method, path, bytes.NewReader(body))
	r = r.WithContext(context.WithValue(r.Context(), workerContextKey{}, Worker{ID: uuid.New(), Pool: "build", CertificateFingerprint: strings.Repeat("f", 64)}))
	return r
}
func TestArtifactHTTPExactW05AndW08Contracts(t *testing.T) {
	s := &artifactServiceFixture{}
	mux := http.NewServeMux()
	registerArtifacts(mux, nil, s)
	id := uuid.NewString()
	lease := uuid.NewString()
	body := []byte("trusted opaque quarantine bytes")
	r := artifactRequest(t, "PUT", "/internal/v1/functions/jobs/"+id+"/artifact", body)
	r.Header.Set("Content-Type", "application/octet-stream")
	r.Header.Set("X-Lease-Token", strings.Repeat("x", 32))
	r.Header.Set("X-Lease-Generation", "1")
	r.Header.Set("X-Lease-Id", lease)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)
	if w.Code != 200 || !bytes.Equal(s.body, body) || !bytes.Contains(w.Body.Bytes(), []byte(`"accepted":true`)) {
		t.Fatal(w.Code, w.Body.String())
	}
	request := map[string]any{"lease_token": strings.Repeat("x", 32), "generation": 1, "lease_id": lease, "sha256": strings.Repeat("a", 64), "size_bytes": len(body), "manifest_sha256": strings.Repeat("b", 64), "sbom_sha256": strings.Repeat("c", 64)}
	raw, _ := json.Marshal(request)
	r = artifactRequest(t, "POST", "/internal/v1/functions/jobs/"+id+"/artifacts", raw)
	r.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	mux.ServeHTTP(w, r)
	if w.Code != 201 || !bytes.Contains(w.Body.Bytes(), []byte(`"state":"quarantined"`)) || s.calls != 2 {
		t.Fatal(w.Code, w.Body.String(), s.calls)
	}
}
func TestArtifactHTTPRejectsBeforeUploadOrRegistration(t *testing.T) {
	for _, mode := range []string{"missing-proof", "duplicate-proof", "alias-generation", "non-build", "gzip", "wrong-media", "too-large", "unknown-json", "missing-json", "null-json", "case-json"} {
		t.Run(mode, func(t *testing.T) {
			s := &artifactServiceFixture{}
			mux := http.NewServeMux()
			registerArtifacts(mux, nil, s)
			r := artifactRequest(t, "PUT", "/internal/v1/functions/jobs/"+uuid.NewString()+"/artifact", []byte("inert"))
			r.Header.Set("Content-Type", "application/octet-stream")
			r.Header.Set("X-Lease-Token", strings.Repeat("x", 32))
			r.Header.Set("X-Lease-Generation", "1")
			r.Header.Set("X-Lease-Id", uuid.NewString())
			expected := 400
			switch mode {
			case "missing-proof":
				r.Header.Del("X-Lease-Id")
			case "duplicate-proof":
				r.Header.Add("X-Lease-Id", uuid.NewString())
			case "alias-generation":
				r.Header.Set("X-Lease-Generation", "01")
			case "non-build":
				r = r.WithContext(context.WithValue(r.Context(), workerContextKey{}, Worker{ID: uuid.New(), Pool: "execution"}))
				expected = 403
			case "gzip":
				r.Header.Set("Content-Encoding", "gzip")
				expected = 415
			case "wrong-media":
				r.Header.Set("Content-Type", "application/json")
				expected = 415
			case "too-large":
				r.ContentLength = artifact.MaxArtifactBytes + 1
				expected = 413
			default:
				payload := map[string]any{"lease_token": strings.Repeat("x", 32), "generation": 1, "lease_id": uuid.NewString(), "sha256": strings.Repeat("a", 64), "size_bytes": 1, "manifest_sha256": strings.Repeat("b", 64), "sbom_sha256": strings.Repeat("c", 64)}
				switch mode {
				case "unknown-json":
					payload["provenance_sha256"] = strings.Repeat("d", 64)
				case "missing-json":
					delete(payload, "sbom_sha256")
				case "null-json":
					payload["size_bytes"] = nil
				case "case-json":
					payload["SHA256"] = payload["sha256"]
					delete(payload, "sha256")
				}
				raw, _ := json.Marshal(payload)
				r = artifactRequest(t, "POST", "/internal/v1/functions/jobs/"+uuid.NewString()+"/artifacts", raw)
				r.Header.Set("Content-Type", "application/json")
			}
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, r)
			if w.Code != expected || s.calls != 0 {
				t.Fatal(w.Code, expected, s.calls)
			}
		})
	}
}
func TestArtifactHTTPDomainFailuresStaySanitized(t *testing.T) {
	for _, c := range []struct {
		err    error
		status int
	}{{artifactclosure.ErrValidation, 422}, {artifactclosure.ErrTooLarge, 413}, {workerengine.ErrStale, 409}, {workerengine.ErrUnavailable, 503}} {
		s := &artifactServiceFixture{err: c.err}
		mux := http.NewServeMux()
		registerArtifacts(mux, nil, s)
		raw := []byte(`{"lease_token":"xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx","generation":1,"lease_id":"` + uuid.NewString() + `","sha256":"` + strings.Repeat("a", 64) + `","size_bytes":1,"manifest_sha256":"` + strings.Repeat("b", 64) + `","sbom_sha256":"` + strings.Repeat("c", 64) + `"}`)
		r := artifactRequest(t, "POST", "/internal/v1/functions/jobs/"+uuid.NewString()+"/artifacts", raw)
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Code != c.status || bytes.Contains(w.Body.Bytes(), []byte("xxxxxxxx")) {
			t.Fatal(w.Code, w.Body.String())
		}
	}
}
