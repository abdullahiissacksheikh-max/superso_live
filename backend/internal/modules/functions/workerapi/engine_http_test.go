package workerapi

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/orchestration"
	"superso.io/core/internal/modules/functions/workerengine"
)

// These fixtures simulate orchestration only. Actual TLS is used; no function
// source, guest, build, qualified host, or tenant provider is executed.
type registryFixture struct{ worker Worker }

func (r registryFixture) Authenticate(_ context.Context, fp string) (Worker, error) {
	if fp != r.worker.CertificateFingerprint {
		return Worker{}, ErrUnauthorized
	}
	return r.worker, nil
}

type engineFixture struct {
	mu      sync.Mutex
	calls   int
	failure error
}

func (e *engineFixture) invoked() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.calls++
	return e.failure
}
func (e *engineFixture) setup(err error) int {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.failure = err
	return e.calls
}
func (e *engineFixture) count() int { e.mu.Lock(); defer e.mu.Unlock(); return e.calls }

func (e *engineFixture) Claim(context.Context, workerengine.Peer, workerengine.ClaimRequest) (*workerengine.Lease, error) {
	return nil, e.invoked()
}
func (e *engineFixture) Heartbeat(context.Context, workerengine.Peer, uuid.UUID, workerengine.HeartbeatRequest) (orchestration.LeaseStatus, error) {
	return orchestration.LeaseStatus{ExpiresAt: time.Now().Add(time.Second)}, e.invoked()
}
func (e *engineFixture) Assignment(_ context.Context, _ workerengine.Peer, id uuid.UUID, p workerengine.Proof) (workerengine.Assignment, error) {
	return workerengine.Assignment{JobID: id, Kind: "execution"}, e.invoked()
}
func (e *engineFixture) Complete(context.Context, workerengine.Peer, uuid.UUID, workerengine.Finish) (workerengine.Ack, error) {
	return workerengine.Ack{Accepted: true}, e.invoked()
}
func TestEngineTransportDiscriminantsAndLeaseHeaders(t *testing.T) {
	ca, serverCert, clientCert := certificates(t)
	sum := sha256.Sum256(clientCert.Certificate[0])
	fp := hex.EncodeToString(sum[:])
	engine := &engineFixture{}
	s, err := New(Options{TLS: &tls.Config{Certificates: []tls.Certificate{serverCert}, ClientCAs: ca, ClientAuth: tls.RequireAndVerifyClientCert, MinVersion: tls.VersionTLS13}, Registry: registryFixture{Worker{ID: uuid.New(), Pool: "execution", CertificateFingerprint: fp}}, Engine: engine, Limiter: testOnlyLimiter{}})
	if err != nil {
		t.Fatal(err)
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- s.Serve(listener) }()
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		_ = s.Shutdown(ctx)
		<-done
	})
	transport := &http.Transport{TLSClientConfig: &tls.Config{RootCAs: ca, Certificates: []tls.Certificate{clientCert}, MinVersion: tls.VersionTLS13}}
	defer transport.CloseIdleConnections()
	client := &http.Client{Transport: transport, Timeout: 3 * time.Second}
	base := "https://" + listener.Addr().String() + "/internal/v1/functions/jobs/"
	job := uuid.NewString()
	lease := uuid.NewString()
	token := strings.Repeat("x", 32)
	finish := fmt.Sprintf(`{"lease_token":%q,"generation":1,"lease_id":%q,"kind":"execution","duration_ms":0,"cpu_ms":0,"peak_memory_bytes":0,"cold_start_ms":0,"logs_incomplete":false,"outcome":"succeeded","output":null}`, token, lease)
	claim := fmt.Sprintf(`{"pool":"execution","claim_request_id":%q,"runtime_ids":["node-qualified-v1"]}`, uuid.NewString())
	tests := []struct {
		name, method, path, body string
		headers                  []string
		status                   int
		call                     bool
		failure                  error
	}{
		{name: "qualified no work", method: "POST", path: "claim", body: claim, status: 204, call: true},
		{name: "duplicate runtime", method: "POST", path: "claim", body: strings.Replace(claim, `["node-qualified-v1"]`, `["node-qualified-v1","node-qualified-v1"]`, 1), status: 400},
		{name: "wrong pool", method: "POST", path: "claim", body: strings.Replace(claim, `"execution"`, `"build"`, 1), status: 400},
		{name: "case alias claim", method: "POST", path: "claim", body: strings.Replace(claim, `"pool":`, `"Pool":"build","pool":`, 1), status: 400},
		{name: "case alias completion", method: "POST", path: job + "/complete", body: strings.Replace(finish, `"outcome":`, `"Outcome":"failed","outcome":`, 1), status: 400},
		{name: "duplicate JSON", method: "POST", path: "claim", body: strings.Replace(claim, `"pool":`, `"pool":"build","pool":`, 1), status: 400},
		{name: "null output valid", method: "POST", path: job + "/complete", body: finish, status: 200, call: true},
		{name: "missing output", method: "POST", path: job + "/complete", body: strings.Replace(finish, `,"output":null`, "", 1), status: 400},
		{name: "extra artifact", method: "POST", path: job + "/complete", body: strings.Replace(finish, `"output":null`, `"output":null,"artifact_id":"`+uuid.NewString()+`"`, 1), status: 400},
		{name: "missing telemetry", method: "POST", path: job + "/complete", body: strings.Replace(finish, `"logs_incomplete":false,`, "", 1), status: 400},
		{name: "stale completion", method: "POST", path: job + "/complete", body: finish, status: 409, call: true, failure: workerengine.ErrStale},
		{name: "secret error redaction", method: "POST", path: job + "/complete", body: finish, status: 503, call: true, failure: fmt.Errorf("do-not-expose-private-token")},
		{name: "assignment", method: "GET", path: job + "/assignment", headers: []string{token, lease, "1"}, status: 200, call: true},
		{name: "duplicate proof header", method: "GET", path: job + "/assignment", headers: []string{token, lease, "1", "duplicate"}, status: 400},
		{name: "missing proof", method: "GET", path: job + "/assignment", status: 400},
		{name: "query rejected", method: "GET", path: job + "/assignment?lease_token=" + token, headers: []string{token, lease, "1"}, status: 400},
		{name: "GET body rejected", method: "GET", path: job + "/assignment", body: "{}", headers: []string{token, lease, "1"}, status: 400},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before := engine.setup(tt.failure)
			r, err := http.NewRequest(tt.method, base+tt.path, strings.NewReader(tt.body))
			if err != nil {
				t.Fatal(err)
			}
			r.Header.Set("Content-Type", "application/json")
			if len(tt.headers) >= 3 {
				r.Header.Set("X-Lease-Token", tt.headers[0])
				r.Header.Set("X-Lease-Id", tt.headers[1])
				r.Header.Set("X-Lease-Generation", tt.headers[2])
			}
			if len(tt.headers) > 3 {
				r.Header.Add("X-Lease-Token", tt.headers[3])
			}
			resp, err := client.Do(r)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			body, _ := io.ReadAll(resp.Body)
			if resp.StatusCode != tt.status || resp.Header.Get("Cache-Control") != "no-store" {
				t.Fatalf("status=%d expected=%d", resp.StatusCode, tt.status)
			}
			if strings.Contains(string(body), "do-not-expose") {
				t.Fatal("internal error exposed")
			}
			if (engine.count() > before) != tt.call {
				t.Fatal("unexpected backend dispatch")
			}
			if tt.status == 204 && len(body) != 0 {
				t.Fatal("204 must have empty body")
			}
		})
	}
}

// Explicit transport-only fixture; SQL rate accounting has separate real DB tests.
type testOnlyLimiter struct{}

func (testOnlyLimiter) Consume(context.Context, Worker, bool) error { return nil }
