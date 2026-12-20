package workerapi

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/http/httptrace"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	core "superso.io/core/internal/migrations"
	admin "superso.io/core/internal/modules/admin/migrations"
	migrations "superso.io/core/internal/modules/functions/migrations"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	"superso.io/core/internal/modules/functions/orchestration"
	"superso.io/core/internal/modules/functions/persistence"
	project "superso.io/core/internal/modules/project/migrations"
)

type backendFixture struct {
	calls      atomic.Int32
	failure    error
	panicValue any
}

func (b *backendFixture) Heartbeat(_ context.Context, w Worker, _ uuid.UUID, h Heartbeat) (orchestration.LeaseStatus, error) {
	b.calls.Add(1)
	if b.panicValue != nil {
		panic(b.panicValue)
	}
	if w.ID == uuid.Nil || w.Pool != "execution" || h.Generation != 1 {
		return orchestration.LeaseStatus{}, errors.New("fixture authority mismatch")
	}
	return orchestration.LeaseStatus{ExpiresAt: time.Now().UTC().Add(10 * time.Second), PolicyEpoch: 7}, b.failure
}
func certificates(t *testing.T) (*x509.CertPool, tls.Certificate, tls.Certificate) {
	t.Helper()
	pub, key, e := ed25519.GenerateKey(rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	now := time.Now()
	ca := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "Functions fixture CA"}, NotBefore: now.Add(-time.Minute), NotAfter: now.Add(time.Hour), IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign}
	der, e := x509.CreateCertificate(rand.Reader, ca, ca, pub, key)
	if e != nil {
		t.Fatal(e)
	}
	root, e := x509.ParseCertificate(der)
	if e != nil {
		t.Fatal(e)
	}
	pool := x509.NewCertPool()
	pool.AddCert(root)
	issue := func(serial int64, client bool) tls.Certificate {
		p, k, e := ed25519.GenerateKey(rand.Reader)
		if e != nil {
			t.Fatal(e)
		}
		v := &x509.Certificate{SerialNumber: big.NewInt(serial), NotBefore: now.Add(-time.Minute), NotAfter: now.Add(time.Hour), KeyUsage: x509.KeyUsageDigitalSignature, Subject: pkix.Name{CommonName: "synthetic fixture only"}}
		if client {
			v.ExtKeyUsage = []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}
		} else {
			v.ExtKeyUsage = []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}
			v.IPAddresses = []net.IP{net.ParseIP("127.0.0.1")}
		}
		d, e := x509.CreateCertificate(rand.Reader, v, root, p, key)
		if e != nil {
			t.Fatal(e)
		}
		return tls.Certificate{Certificate: [][]byte{d, der}, PrivateKey: k}
	}
	return pool, issue(2, false), issue(3, true)
}
func TestRealPrivateMTLSAndOnlineWorkerRevocation(t *testing.T) {
	db, _ := testutil.New(t)
	all := append(append(append([]core.Migration{}, admin.All...), project.All...), migrations.All...)
	if e := core.NewRunner(db).Run(context.Background(), all); e != nil {
		t.Fatal(e)
	}
	ca, serverCert, clientCert := certificates(t)
	sum := sha256.Sum256(clientCert.Certificate[0])
	fingerprint := hex.EncodeToString(sum[:])
	workerID := uuid.New()
	if _, e := db.Exec(`INSERT INTO functions_workers(id,pool,certificate_fingerprint,capabilities) VALUES($1,'execution',$2,'[]')`, workerID, fingerprint); e != nil {
		t.Fatal(e)
	}
	backend := &backendFixture{}
	server, e := New(Options{TLS: &tls.Config{Certificates: []tls.Certificate{serverCert}, ClientCAs: ca, ClientAuth: tls.RequireAndVerifyClientCert, MinVersion: tls.VersionTLS13}, Registry: SQLRegistry{db.DB}, Backend: backend, Engine: &engineFixture{}, Limiter: SQLRequestLimiter{db.DB}})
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
		_ = server.Shutdown(ctx)
		<-done
	})
	transport := &http.Transport{TLSClientConfig: &tls.Config{RootCAs: ca, Certificates: []tls.Certificate{clientCert}, MinVersion: tls.VersionTLS13}}
	client := &http.Client{Transport: transport, Timeout: 3 * time.Second}
	t.Cleanup(transport.CloseIdleConnections)
	url := "https://" + listener.Addr().String() + "/internal/v1/functions/jobs/" + uuid.NewString() + "/heartbeat"
	var observed httptrace.GotConnInfo
	request := func(body string) (int, []byte, http.Header) {
		t.Helper()
		r, e := http.NewRequest("POST", url, strings.NewReader(body))
		if e != nil {
			t.Fatal(e)
		}
		r.Header.Set("Content-Type", "application/json")
		observed = httptrace.GotConnInfo{}
		trace := &httptrace.ClientTrace{GotConn: func(info httptrace.GotConnInfo) { observed = info }}
		response, e := client.Do(r.WithContext(httptrace.WithClientTrace(r.Context(), trace)))
		if e != nil {
			t.Fatal(e)
		}
		defer response.Body.Close()
		b, e := io.ReadAll(response.Body)
		if e != nil {
			t.Fatal(e)
		}
		return response.StatusCode, b, response.Header
	}
	payload := `{"lease_token":"` + strings.Repeat("fixture", 6) + `","lease_id":"` + uuid.NewString() + `","generation":1,"phase":"leased"}`
	status, body, headers := request(payload)
	if status != 200 || headers.Get("Cache-Control") != "no-store" || backend.calls.Load() != 1 {
		t.Fatalf("private response status=%d calls=%d", status, backend.calls.Load())
	}
	var value struct{ Success bool }
	if json.Unmarshal(body, &value) != nil || !value.Success {
		t.Fatal("noncanonical response")
	}
	for _, bad := range []string{strings.Replace(payload, `"phase":"leased"`, `"phase":"leased","project_id":"injected"`, 1), strings.Replace(payload, `"phase":"leased"`, `"phase":null`, 1), strings.Replace(payload, `"generation":1`, `"generation":1,"generation":2`, 1)} {
		if status, _, _ := request(bad); status != 400 {
			t.Fatal("invalid worker body accepted", status)
		}
	}
	if backend.calls.Load() != 1 {
		t.Fatal("invalid body reached engine")
	}
	backend.failure = persistence.ErrLeaseLost
	if status, _, _ := request(payload); status != 409 {
		t.Fatal("stale proof was not409", status)
	}
	backend.failure = nil
	backend.panicValue = "synthetic-sensitive-marker-must-not-log"
	status, body, _ = request(payload)
	if status != 503 || bytes.Contains(body, []byte("sensitive-marker")) {
		t.Fatal("panic leaked")
	}
	backend.panicValue = nil
	// Actual SQL worker accounting is enforced by the real TLS listener before
	// dispatch; the domain backend remains an explicitly simulated fixture.
	if _, e := db.Exec(`UPDATE functions_workers SET request_rate_timestamps=array_fill(clock_timestamp(),ARRAY[600]) WHERE id=$1`, workerID); e != nil {
		t.Fatal(e)
	}
	rateBefore := backend.calls.Load()
	if status, _, headers := request(payload); status != 429 || headers.Get("Retry-After") == "" || backend.calls.Load() != rateBefore {
		t.Fatal("SQL worker rate did not gate HTTP dispatch", status)
	}
	if _, e := db.Exec(`UPDATE functions_workers SET request_rate_timestamps='{}',last_claim_admitted_at=NULL WHERE id=$1`, workerID); e != nil {
		t.Fatal(e)
	}
	claimURL := "https://" + listener.Addr().String() + "/internal/v1/functions/jobs/claim"
	claimPayload := `{"pool":"execution","claim_request_id":"` + uuid.NewString() + `","runtime_ids":["node-qualified-v1"]}`
	for i, want := range []int{204, 429} {
		req, e := http.NewRequest("POST", claimURL, strings.NewReader(claimPayload))
		if e != nil {
			t.Fatal(e)
		}
		req.Header.Set("Content-Type", "application/json")
		response, e := client.Do(req)
		if e != nil {
			t.Fatal(e)
		}
		response.Body.Close()
		if response.StatusCode != want || (i == 1 && response.Header.Get("Retry-After") != "1") {
			t.Fatalf("claim interval response=%d want=%d", response.StatusCode, want)
		}
	}
	// Prove a successful heartbeat and a rejected heartbeat share the
	// same live connection, rather than repeating client authentication.
	if status, _, _ := request(payload); status != 200 || observed.Conn == nil {
		t.Fatal("expected an authorized heartbeat before revocation")
	}
	established := observed.Conn
	if _, e := db.Exec(`UPDATE functions_workers SET state='revoked',revoked_at=clock_timestamp() WHERE id=$1`, workerID); e != nil {
		t.Fatal(e)
	}
	before := backend.calls.Load()
	if status, _, _ := request(payload); status != 401 || backend.calls.Load() != before {
		t.Fatal("revoked worker reached engine")
	}
	if !observed.Reused || observed.Conn != established {
		t.Fatal("revocation did not exercise the established mTLS connection")
	}
	nocert := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: ca, MinVersion: tls.VersionTLS13}}, Timeout: time.Second}
	r, _ := http.NewRequest("POST", url, strings.NewReader(payload))
	if response, e := nocert.Do(r); e == nil {
		response.Body.Close()
		t.Fatal("certificate-free request accepted")
	}
	nocert.CloseIdleConnections()
}

type fakeListener struct{}

func (fakeListener) Accept() (net.Conn, error) { return nil, io.EOF }
func (fakeListener) Close() error              { return nil }
func (fakeListener) Addr() net.Addr            { return &net.TCPAddr{IP: net.ParseIP("203.0.113.1"), Port: 443} }
func TestMissingAuthorityAndPublicBindingFailClosed(t *testing.T) {
	if _, e := New(Options{}); !errors.Is(e, ErrUnavailable) {
		t.Fatal("missing mTLS/backend accepted")
	}
	server := &Server{server: &http.Server{TLSConfig: &tls.Config{}}}
	if e := server.Serve(fakeListener{}); !errors.Is(e, ErrUnavailable) {
		t.Fatal("public bind accepted")
	}
	if e := server.Serve(nil); !errors.Is(e, ErrUnavailable) {
		t.Fatal("nil listener accepted")
	}
}
