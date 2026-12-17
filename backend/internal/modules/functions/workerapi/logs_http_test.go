package workerapi

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/workerengine"
	"superso.io/core/internal/modules/functions/workerlogs"
)

// Transport contract tests use a cached identity representing the separately
// tested central mTLS/SQL registry guard. This fixture is not native custody.
type logFixture struct {
	calls int
	err   error
}

func (f *logFixture) Append(_ context.Context, p workerengine.Peer, id uuid.UUID, a workerlogs.Append) (workerlogs.Ack, error) {
	f.calls++
	return workerlogs.Ack{Accepted: true}, f.err
}
func TestLogTransportExactSchemaAndErrors(t *testing.T) {
	f := &logFixture{}
	mux := http.NewServeMux()
	registerLogs(mux, nil, f)
	worker := Worker{ID: uuid.New(), Pool: "build", CertificateFingerprint: strings.Repeat("f", 64)}
	body := map[string]any{"lease_token": strings.Repeat("x", 32), "lease_id": uuid.NewString(), "generation": 1, "sequence": 0, "sha256": strings.Repeat("a", 64), "content": "fixture"}
	send := func(raw string, encoding string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", "/internal/v1/functions/jobs/"+uuid.NewString()+"/logs", strings.NewReader(raw))
		r.Header.Set("Content-Type", "application/json")
		if encoding != "" {
			r.Header.Set("Content-Encoding", encoding)
		}
		r = r.WithContext(context.WithValue(r.Context(), workerContextKey{}, worker))
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w
	}
	raw, _ := json.Marshal(body)
	for _, mode := range []string{"ok", "alias", "unknown", "null", "duplicate", "byte-limit", "encoding", "rate", "stale", "unavailable"} {
		t.Run(mode, func(t *testing.T) {
			f.err = nil
			input := string(raw)
			want := 400
			switch mode {
			case "ok":
				want = 200
			case "alias":
				input = strings.Replace(input, "generation", "Generation", 1)
			case "unknown":
				input = strings.TrimSuffix(input, "}") + `,"unexpected":true}`
			case "null":
				input = strings.Replace(input, `"sequence":0`, `"sequence":null`, 1)
			case "duplicate":
				input = strings.TrimSuffix(input, "}") + `,"sequence":0}`
			case "byte-limit":
				b := map[string]any{}
				for k, v := range body {
					b[k] = v
				}
				b["content"] = strings.Repeat("é", 32769)
				v, _ := json.Marshal(b)
				input = string(v)
				want = 413
			case "encoding":
				want = 415
			case "rate":
				want = 429
				f.err = &workerlogs.RateError{After: 1200 * time.Millisecond}
			case "stale":
				want = 409
				f.err = workerengine.ErrStale
			case "unavailable":
				want = 503
				f.err = workerlogs.ErrUnavailable
			}
			encoding := ""
			if mode == "encoding" {
				encoding = "gzip"
			}
			before := f.calls
			w := send(input, encoding)
			if w.Code != want {
				t.Fatalf("status%d want%d", w.Code, want)
			}
			if want == 400 || want == 413 || want == 415 {
				if f.calls != before {
					t.Fatal("invalid request reached append")
				}
			}
			if mode == "rate" && w.Header().Get("Retry-After") != "2" {
				t.Fatal("retry bound", w.Header())
			}
		})
	}
}
func TestLogTransportRequiresVerifiedIdentity(t *testing.T) {
	mux := http.NewServeMux()
	registerLogs(mux, nil, &logFixture{})
	r := httptest.NewRequest("POST", "/internal/v1/functions/jobs/"+uuid.NewString()+"/logs", strings.NewReader(`{}`))
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)
	if w.Code != 401 {
		t.Fatal(w.Code)
	}
}

func TestLogTransportActualTLSAndCentralQueryGuard(t *testing.T) {
	ca, serverCert, clientCert := certificates(t)
	sum := sha256.Sum256(clientCert.Certificate[0])
	identity := Worker{ID: uuid.New(), Pool: "build", CertificateFingerprint: hex.EncodeToString(sum[:])}
	s, e := New(Options{TLS: &tls.Config{Certificates: []tls.Certificate{serverCert}, ClientCAs: ca, ClientAuth: tls.RequireAndVerifyClientCert, MinVersion: tls.VersionTLS13}, Registry: registryFixture{identity}, Backend: &backendFixture{}, Limiter: testOnlyLimiter{}, Logs: &logFixture{}})
	if e != nil {
		t.Fatal(e)
	}
	listener, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	done := make(chan error, 1)
	go func() { done <- s.Serve(listener) }()
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		s.Shutdown(ctx)
		<-done
	}()
	tr := &http.Transport{TLSClientConfig: &tls.Config{RootCAs: ca, Certificates: []tls.Certificate{clientCert}, MinVersion: tls.VersionTLS13}}
	defer tr.CloseIdleConnections()
	client := &http.Client{Transport: tr, Timeout: 3 * time.Second}
	raw, _ := json.Marshal(map[string]any{"lease_token": strings.Repeat("x", 32), "lease_id": uuid.NewString(), "generation": 1, "sequence": 0, "sha256": strings.Repeat("a", 64), "content": "fixture"})
	for _, query := range []string{"", "?unexpected=1"} {
		req, _ := http.NewRequest("POST", "https://"+listener.Addr().String()+"/internal/v1/functions/jobs/"+uuid.NewString()+"/logs"+query, strings.NewReader(string(raw)))
		req.Header.Set("Content-Type", "application/json")
		resp, e := client.Do(req)
		if e != nil {
			t.Fatal(e)
		}
		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		want := 200
		if query != "" {
			want = 400
		}
		if resp.StatusCode != want || resp.Header.Get("Cache-Control") != "no-store" {
			t.Fatal(resp.StatusCode, resp.Header)
		}
	}
}
