package workerapi

import (
	"context"
	"crypto/tls"
	"github.com/google/uuid"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"superso.io/core/internal/modules/functions/workerengine"
	"testing"
)

type recoveryObjectBody struct{ closed bool }

func (b *recoveryObjectBody) Read(p []byte) (int, error) {
	if b.closed {
		return 0, io.ErrClosedPipe
	}
	return 0, io.EOF
}

type recoveryPartialObjectBody struct{ closed bool }

func (b *recoveryPartialObjectBody) Read(p []byte) (int, error) {
	p[0] = 'p'
	return 1, io.ErrUnexpectedEOF
}
func (b *recoveryPartialObjectBody) Close() error { b.closed = true; return nil }

type recoveryPartialObjectService struct{ body *recoveryPartialObjectBody }

func (s recoveryPartialObjectService) Download(context.Context, workerengine.Peer, uuid.UUID, workerengine.Proof, string) (io.ReadCloser, int64, error) {
	return s.body, 10, nil
}

func TestObjectsRecoveryStreamingFailureReachesHTTPAbortBoundary(t *testing.T) {
	ca, cert, _ := certificates(t)
	body := &recoveryPartialObjectBody{}
	server, e := New(Options{TLS: &tls.Config{Certificates: []tls.Certificate{cert}, ClientCAs: ca, ClientAuth: tls.RequireAndVerifyClientCert, MinVersion: tls.VersionTLS13}, Registry: SQLRegistry{}, Backend: &backendFixture{}, Limiter: testOnlyLimiter{}, Objects: recoveryPartialObjectService{body}})
	if e != nil {
		t.Fatal(e)
	}
	req := httptest.NewRequest("GET", "/internal/v1/functions/jobs/"+uuid.NewString()+"/source", nil)
	req.Header.Set("X-Lease-Token", strings.Repeat("x", 32))
	req.Header.Set("X-Lease-Generation", "1")
	req.Header.Set("X-Lease-Id", uuid.NewString())
	// Synthetic central identity tests handler composition only, not TLS proof.
	req = req.WithContext(context.WithValue(req.Context(), workerContextKey{}, Worker{ID: uuid.New(), Pool: "build", CertificateFingerprint: strings.Repeat("f", 64)}))
	w := httptest.NewRecorder()
	defer func() {
		if r := recover(); r != http.ErrAbortHandler {
			t.Errorf("partial binary failure did not reach net/http abort boundary: panic=%v status=%d body=%q", r, w.Code, w.Body.String())
		}
		if !body.closed {
			t.Error("failed streaming body not closed")
		}
	}()
	server.server.Handler.ServeHTTP(w, req)
}
func (b *recoveryObjectBody) Close() error {
	if b != nil {
		b.closed = true
	}
	return nil
}

type recoveryObjectService struct {
	body io.ReadCloser
	err  error
}

func (s recoveryObjectService) Download(context.Context, workerengine.Peer, uuid.UUID, workerengine.Proof, string) (io.ReadCloser, int64, error) {
	return s.body, 1, s.err
}

func TestObjectsRecoveryInvalidServiceBodyAlwaysFailsClosed(t *testing.T) {
	for _, mode := range []string{"body-with-error", "typed-nil-body"} {
		t.Run(mode, func(t *testing.T) {
			body := &recoveryObjectBody{}
			service := recoveryObjectService{body: body, err: workerengine.ErrStale}
			want := 409
			if mode == "typed-nil-body" {
				var missing *recoveryObjectBody
				service.body = missing
				service.err = nil
				want = 503
			}
			mux := http.NewServeMux()
			registerObjects(mux, nil, service)
			req := httptest.NewRequest("GET", "/internal/v1/functions/jobs/"+uuid.NewString()+"/source", nil)
			req.Header.Set("X-Lease-Token", strings.Repeat("x", 32))
			req.Header.Set("X-Lease-Generation", "1")
			req.Header.Set("X-Lease-Id", uuid.NewString())
			req = req.WithContext(context.WithValue(req.Context(), workerContextKey{}, Worker{ID: uuid.New(), Pool: "build", CertificateFingerprint: strings.Repeat("f", 64)}))
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("invalid service body panicked instead of failing closed: %v", r)
				}
			}()
			out := httptest.NewRecorder()
			mux.ServeHTTP(out, req)
			if out.Code != want {
				t.Error("invalid returned body status", out.Code)
			}
			if mode == "body-with-error" && !body.closed {
				t.Error("error discarded returned download without Close/releasing budget")
			}
		})
	}
}
