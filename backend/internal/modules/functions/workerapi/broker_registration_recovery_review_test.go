package workerapi

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"github.com/google/uuid"
	"io"
	"net"
	"net/http"
	"strings"
	core "superso.io/core/internal/migrations"
	admin "superso.io/core/internal/modules/admin/migrations"
	"superso.io/core/internal/modules/functions/broker"
	migrations "superso.io/core/internal/modules/functions/migrations"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	"superso.io/core/internal/modules/functions/workerengine"
	project "superso.io/core/internal/modules/project/migrations"
	"sync/atomic"
	"testing"
	"time"
)

type recoveryRegisteredBroker struct {
	calls, issues atomic.Int32
	abort         atomic.Bool
}

func (s *recoveryRegisteredBroker) Issue(_ context.Context, p workerengine.Peer, _ uuid.UUID, _ workerengine.Proof) (broker.Capability, error) {
	s.issues.Add(1)
	if p.Pool != "execution" {
		return broker.Capability{}, workerengine.ErrDenied
	}
	if s.abort.Load() {
		panic(http.ErrAbortHandler)
	}
	return broker.Capability{Token: "sfc1.fixture.signature", ExpiresAt: time.Now().UTC().Add(time.Second * 30), PolicyEpoch: 0}, nil
}
func (s *recoveryRegisteredBroker) Call(_ context.Context, p workerengine.Peer, _ string, r broker.Call) (broker.Result, error) {
	s.calls.Add(1)
	if p.Pool != "execution" {
		return broker.Result{}, workerengine.ErrDenied
	}
	return broker.Result{OperationID: r.OperationID, Output: json.RawMessage(`{"review":true}`)}, nil
}

// Actual loopback mTLS and owned SQL registry/rate limiter. Service responses
// are transport fakes; native broker authority/cipher was reviewed separately.
func TestRecoveryBrokerRegistrationRealTLSAndCentralGuards(t *testing.T) {
	db, _ := testutil.New(t)
	all := append(append(append([]core.Migration{}, admin.All...), project.All...), migrations.All...)
	if e := core.NewRunner(db).Run(context.Background(), all); e != nil {
		t.Fatal(e)
	}
	ca, serverCert, clientCert := certificates(t)
	sum := sha256.Sum256(clientCert.Certificate[0])
	worker := uuid.New()
	if _, e := db.Exec(`INSERT INTO functions_workers(id,pool,certificate_fingerprint,capabilities) VALUES($1,'execution',$2,'[]')`, worker, hex.EncodeToString(sum[:])); e != nil {
		t.Fatal(e)
	}
	start := func(service broker.Service) string {
		server, e := New(Options{TLS: &tls.Config{Certificates: []tls.Certificate{serverCert}, ClientCAs: ca, ClientAuth: tls.RequireAndVerifyClientCert, MinVersion: tls.VersionTLS13}, Registry: SQLRegistry{db.DB}, Backend: &backendFixture{}, Limiter: SQLRequestLimiter{db.DB}, Broker: service})
		if e != nil {
			t.Fatal(e)
		}
		listener, e := net.Listen("tcp", "127.0.0.1:0")
		if e != nil {
			t.Fatal(e)
		}
		done := make(chan error, 1)
		go func() { done <- server.Serve(listener) }()
		t.Cleanup(func() {
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			server.Shutdown(ctx)
			<-done
		})
		return "https://" + listener.Addr().String()
	}
	service := &recoveryRegisteredBroker{}
	base, missing := start(service), start(nil)
	transport := &http.Transport{TLSClientConfig: &tls.Config{RootCAs: ca, Certificates: []tls.Certificate{clientCert}, MinVersion: tls.VersionTLS13}}
	defer transport.CloseIdleConnections()
	client := &http.Client{Transport: transport, Timeout: 3 * time.Second}
	proof, _ := json.Marshal(workerengine.Proof{LeaseID: uuid.New(), Generation: 1, LeaseToken: strings.Repeat("x", 32)})
	call, _ := json.Marshal(brokerWireRequest())
	capPath := "/internal/v1/functions/jobs/" + uuid.NewString() + "/capability"
	callPath := "/internal/v1/functions/broker/call"
	send := func(base, path string, body []byte) (int, http.Header, error) {
		req, e := http.NewRequest("POST", base+path, strings.NewReader(string(body)))
		if e != nil {
			return 0, nil, e
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer sfc1.fixture.signature")
		r, e := client.Do(req)
		if e != nil {
			return 0, nil, e
		}
		defer r.Body.Close()
		io.Copy(io.Discard, r.Body)
		return r.StatusCode, r.Header, nil
	}
	for _, r := range []struct {
		path string
		body []byte
	}{{capPath, proof}, {callPath, call}} {
		if status, h, e := send(base, r.path, r.body); e != nil || status != 200 || h.Get("Cache-Control") != "no-store" {
			t.Fatal("canonical registration", status, e)
		}
		if status, _, e := send(missing, r.path, r.body); e != nil || status != 503 {
			t.Fatal("nil service must deny", status, e)
		}
	}
	if service.issues.Load() != 1 || service.calls.Load() != 1 {
		t.Fatal("wrong registration dispatch")
	}
	if status, _, e := send(base, callPath+"?force=true", call); e != nil || status != 400 || service.calls.Load() != 1 {
		t.Fatal("central query guard", status, e)
	}
	if _, e := db.Exec(`UPDATE functions_workers SET request_rate_timestamps=array_fill(clock_timestamp(),ARRAY[600]) WHERE id=$1`, worker); e != nil {
		t.Fatal(e)
	}
	if status, h, e := send(base, callPath, call); e != nil || status != 429 || h.Get("Retry-After") == "" || service.calls.Load() != 1 {
		t.Fatal("SQL rate guard", status, e)
	}
	if _, e := db.Exec(`UPDATE functions_workers SET request_rate_timestamps='{}',state='revoked',revoked_at=clock_timestamp() WHERE id=$1`, worker); e != nil {
		t.Fatal(e)
	}
	if status, _, e := send(base, callPath, call); e != nil || status != 401 || service.calls.Load() != 1 {
		t.Fatal("current registry revocation", status, e)
	}
	if _, e := db.Exec(`UPDATE functions_workers SET state='active',revoked_at=NULL WHERE id=$1`, worker); e != nil {
		t.Fatal(e)
	}
	service.abort.Store(true)
	if status, _, e := send(base, capPath, proof); e == nil {
		t.Fatal("central guard swallowed ErrAbortHandler", status)
	}
	service.abort.Store(false)
	if status, _, e := send(base, capPath, proof); e != nil || status != 200 {
		t.Fatal("server did not survive aborted request", status, e)
	}
	noCertTransport := &http.Transport{TLSClientConfig: &tls.Config{RootCAs: ca, MinVersion: tls.VersionTLS13}}
	defer noCertTransport.CloseIdleConnections()
	noCert := &http.Client{Transport: noCertTransport, Timeout: time.Second}
	req, _ := http.NewRequest("POST", base+callPath, strings.NewReader(string(call)))
	if r, e := noCert.Do(req); e == nil {
		r.Body.Close()
		t.Fatal("broker accepted connection without client certificate")
	}
}
