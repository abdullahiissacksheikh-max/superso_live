package workerapi

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/workerengine"
)

// This is a transport-only simulated download. Actual current cipher/SQL is
// tested separately; this context is not evidence of a TLS handshake.
type objectTransportFixture struct {
	calls int
	kind  string
	err   error
}

func (f *objectTransportFixture) Download(_ context.Context, p workerengine.Peer, id uuid.UUID, proof workerengine.Proof, kind string) (io.ReadCloser, int64, error) {
	f.calls++
	f.kind = kind
	if f.err != nil {
		return nil, 0, f.err
	}
	b := "trusted private fixture"
	return io.NopCloser(strings.NewReader(b)), int64(len(b)), nil
}
func TestPrivateAssignedObjectTransport(t *testing.T) {
	for _, mode := range []string{"source", "artifact", "query", "body", "encoding", "missing-proof", "duplicate-token", "zero-generation", "fraction-generation", "alias-generation", "overflow-generation", "unknown-lease", "missing-service", "typed-nil", "stale"} {
		t.Run(mode, func(t *testing.T) {
			f := &objectTransportFixture{}
			mux := http.NewServeMux()
			kind := "source"
			if mode == "artifact" {
				kind = "artifact"
			}
			want := 200
			if mode == "missing-service" {
				registerObjects(mux, nil, nil)
				want = 503
			} else if mode == "typed-nil" {
				var missing *objectTransportFixture
				registerObjects(mux, nil, missing)
				want = 503
			} else {
				registerObjects(mux, nil, f)
			}
			path := "/internal/v1/functions/jobs/" + uuid.NewString() + "/" + kind
			body := ""
			if mode == "query" {
				path += "?key=x"
				want = 400
			}
			if mode == "body" {
				body = "x"
				want = 400
			}
			r := httptest.NewRequest("GET", path, strings.NewReader(body))
			r.Header.Set("X-Lease-Token", strings.Repeat("x", 32))
			r.Header.Set("X-Lease-Generation", "1")
			r.Header.Set("X-Lease-Id", uuid.NewString())
			switch mode {
			case "encoding":
				r.Header.Set("Content-Encoding", "gzip")
				want = 415
			case "missing-proof":
				r.Header.Del("X-Lease-Token")
				want = 400
			case "duplicate-token":
				r.Header.Add("X-Lease-Token", strings.Repeat("y", 32))
				want = 400
			case "zero-generation":
				r.Header.Set("X-Lease-Generation", "0")
				want = 400
			case "fraction-generation":
				r.Header.Set("X-Lease-Generation", "1.0")
				want = 400
			case "alias-generation":
				r.Header.Set("X-Lease-Generation", "+1")
				want = 400
			case "overflow-generation":
				r.Header.Set("X-Lease-Generation", "9223372036854775808")
				want = 400
			case "unknown-lease":
				r.Header.Set("X-Lease-Id", "bad")
				want = 400
			case "stale":
				f.err = workerengine.ErrStale
				want = 409
			}
			r = r.WithContext(context.WithValue(r.Context(), workerContextKey{}, Worker{ID: uuid.New(), Pool: "build", CertificateFingerprint: strings.Repeat("f", 64)}))
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, r)
			if w.Code != want {
				t.Fatalf("status%d want%d", w.Code, want)
			}
			if want == 200 {
				if w.Body.String() != "trusted private fixture" || w.Header().Get("Content-Type") != "application/octet-stream" || w.Header().Get("Cache-Control") != "no-store" || f.kind != kind {
					t.Fatal("binary projection invalid")
				}
			} else if mode != "stale" && f.calls != 0 {
				t.Fatal("invalid request reached downloader")
			}
		})
	}
}
