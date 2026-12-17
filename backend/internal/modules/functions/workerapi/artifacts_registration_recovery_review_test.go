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
	"superso.io/core/internal/modules/functions/artifactclosure"
	migrations "superso.io/core/internal/modules/functions/migrations"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	"superso.io/core/internal/modules/functions/workerengine"
	project "superso.io/core/internal/modules/project/migrations"
	"sync/atomic"
	"testing"
	"time"
)

type recoveryRegisteredArtifacts struct{ calls atomic.Int32 }

func (s *recoveryRegisteredArtifacts) Upload(_ context.Context, p workerengine.Peer, _ uuid.UUID, _ workerengine.Proof, r io.Reader) (artifactclosure.Ack, error) {
	s.calls.Add(1)
	if p.Pool != "build" {
		return artifactclosure.Ack{}, workerengine.ErrDenied
	}
	_, e := io.Copy(io.Discard, r)
	return artifactclosure.Ack{Accepted: e == nil}, e
}
func (s *recoveryRegisteredArtifacts) Register(_ context.Context, p workerengine.Peer, _ uuid.UUID, r artifactclosure.Register) (artifactclosure.Artifact, error) {
	s.calls.Add(1)
	if p.Pool != "build" {
		return artifactclosure.Artifact{}, workerengine.ErrDenied
	}
	return artifactclosure.Artifact{ID: uuid.New(), SHA256: r.SHA256, SizeBytes: r.SizeBytes, State: "quarantined"}, nil
}

// Actual loopback mTLS/SQL guard with byte-only fake W05/W08 service, not native
// worker qualification or real source/artifact execution.
func TestArtifactRecoveryCanonicalRegistrationUsesMTLSAndSQLGuard(t *testing.T) {
	db, _ := testutil.New(t)
	all := append(append(append([]core.Migration{}, admin.All...), project.All...), migrations.All...)
	if e := core.NewRunner(db).Run(context.Background(), all); e != nil {
		t.Fatal(e)
	}
	ca, serverCert, clientCert := certificates(t)
	sum := sha256.Sum256(clientCert.Certificate[0])
	worker := uuid.New()
	if _, e := db.Exec(`INSERT INTO functions_workers(id,pool,certificate_fingerprint,capabilities) VALUES($1,'build',$2,'[]')`, worker, hex.EncodeToString(sum[:])); e != nil {
		t.Fatal(e)
	}
	start := func(service artifactclosure.Service) string {
		t.Helper()
		server, e := New(Options{TLS: &tls.Config{Certificates: []tls.Certificate{serverCert}, ClientCAs: ca, ClientAuth: tls.RequireAndVerifyClientCert, MinVersion: tls.VersionTLS13}, Registry: SQLRegistry{db.DB}, Backend: &backendFixture{}, Limiter: SQLRequestLimiter{db.DB}, Artifacts: service})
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
	service := &recoveryRegisteredArtifacts{}
	base := start(service)
	missing := start(nil)
	transport := &http.Transport{TLSClientConfig: &tls.Config{RootCAs: ca, Certificates: []tls.Certificate{clientCert}, MinVersion: tls.VersionTLS13}}
	t.Cleanup(transport.CloseIdleConnections)
	client := &http.Client{Transport: transport, Timeout: 3 * time.Second}
	job, lease := uuid.NewString(), uuid.NewString()
	path := "/internal/v1/functions/jobs/" + job
	request := func(base, method, suffix, body string) (int, http.Header) {
		t.Helper()
		req, e := http.NewRequest(method, base+path+suffix, strings.NewReader(body))
		if e != nil {
			t.Fatal(e)
		}
		req.Header.Set("Content-Type", "application/octet-stream")
		if method == "POST" {
			req.Header.Set("Content-Type", "application/json")
		}
		req.Header.Set("X-Lease-Token", strings.Repeat("x", 32))
		req.Header.Set("X-Lease-Generation", "1")
		req.Header.Set("X-Lease-Id", lease)
		response, e := client.Do(req)
		if e != nil {
			t.Fatal(e)
		}
		defer response.Body.Close()
		io.Copy(io.Discard, response.Body)
		return response.StatusCode, response.Header
	}
	if status, _ := request(base, "PUT", "/artifact", "inert"); status != 200 || service.calls.Load() != 1 {
		t.Fatal("W08 canonical registration failed", status)
	}
	raw, _ := json.Marshal(artifactclosure.Register{Proof: workerengine.Proof{LeaseID: uuid.MustParse(lease), Generation: 1, LeaseToken: strings.Repeat("x", 32)}, SHA256: strings.Repeat("a", 64), SizeBytes: 5, ManifestSHA256: strings.Repeat("b", 64), SBOMSHA256: strings.Repeat("c", 64)})
	if status, _ := request(base, "POST", "/artifacts", string(raw)); status != 201 || service.calls.Load() != 2 {
		t.Fatal("W05 canonical registration failed", status)
	}
	if status, _ := request(missing, "PUT", "/artifact", "inert"); status != 503 {
		t.Fatal("nil W08 service did not fail closed", status)
	}
	if status, _ := request(base, "PUT", "/artifact?force=true", "inert"); status != 400 || service.calls.Load() != 2 {
		t.Fatal("artifact bypassed central query guard", status)
	}
	if _, e := db.Exec(`UPDATE functions_workers SET request_rate_timestamps=array_fill(clock_timestamp(),ARRAY[600]) WHERE id=$1`, worker); e != nil {
		t.Fatal(e)
	}
	if status, h := request(base, "PUT", "/artifact", "inert"); status != 429 || h.Get("Retry-After") == "" || service.calls.Load() != 2 {
		t.Fatal("artifact bypassed SQL limiter", status)
	}
	if _, e := db.Exec(`UPDATE functions_workers SET request_rate_timestamps='{}',state='revoked',revoked_at=clock_timestamp() WHERE id=$1`, worker); e != nil {
		t.Fatal(e)
	}
	if status, _ := request(base, "PUT", "/artifact", "inert"); status != 401 || service.calls.Load() != 2 {
		t.Fatal("artifact reused revoked worker authority", status)
	}
}
