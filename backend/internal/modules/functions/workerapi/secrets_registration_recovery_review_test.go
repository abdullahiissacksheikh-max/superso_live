package workerapi

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"github.com/google/uuid"
	"io"
	"net"
	"net/http"
	"strings"
	core "superso.io/core/internal/migrations"
	admin "superso.io/core/internal/modules/admin/migrations"
	migrations "superso.io/core/internal/modules/functions/migrations"
	"superso.io/core/internal/modules/functions/migrations/testutil"
	"superso.io/core/internal/modules/functions/workerengine"
	"superso.io/core/internal/modules/functions/workersecrets"
	project "superso.io/core/internal/modules/project/migrations"
	"sync/atomic"
	"testing"
	"time"
)

type recoveryRegisteredSecrets struct{ calls atomic.Int32 }

func (s *recoveryRegisteredSecrets) Resolve(context.Context, workerengine.Peer, uuid.UUID, workerengine.Proof) (workersecrets.Material, error) {
	s.calls.Add(1)
	return workersecrets.Material{Bindings: []workersecrets.Binding{}}, nil
}

// Actual loopback TLS and disposable SQL registry/rate accounting; the W11
// provider returns synthetic empty material and proves no runtime qualification.
func TestSecretsRecoveryCanonicalRegistrationUsesRealMTLSAndSQLGuard(t *testing.T) {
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
	service := &recoveryRegisteredSecrets{}
	server, e := New(Options{TLS: &tls.Config{Certificates: []tls.Certificate{serverCert}, ClientCAs: ca, ClientAuth: tls.RequireAndVerifyClientCert, MinVersion: tls.VersionTLS13}, Registry: SQLRegistry{db.DB}, Backend: &backendFixture{}, Limiter: SQLRequestLimiter{db.DB}, Secrets: service})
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
	transport := &http.Transport{TLSClientConfig: &tls.Config{RootCAs: ca, Certificates: []tls.Certificate{clientCert}, MinVersion: tls.VersionTLS13}}
	t.Cleanup(transport.CloseIdleConnections)
	client := &http.Client{Transport: transport, Timeout: 3 * time.Second}
	path := "https://" + listener.Addr().String() + "/internal/v1/functions/jobs/" + uuid.NewString() + "/secrets/resolve"
	request := func() (int, http.Header) {
		t.Helper()
		req, e := http.NewRequest("POST", path, strings.NewReader(secretProofJSON()))
		if e != nil {
			t.Fatal(e)
		}
		req.Header.Set("Content-Type", "application/json")
		response, e := client.Do(req)
		if e != nil {
			t.Fatal(e)
		}
		defer response.Body.Close()
		io.Copy(io.Discard, response.Body)
		return response.StatusCode, response.Header
	}
	if status, _ := request(); status != 200 || service.calls.Load() != 1 {
		t.Fatal("canonical W11 route did not dispatch", status)
	}
	if _, e = db.Exec(`UPDATE functions_workers SET request_rate_timestamps=array_fill(clock_timestamp(),ARRAY[600]) WHERE id=$1`, worker); e != nil {
		t.Fatal(e)
	}
	if status, h := request(); status != 429 || h.Get("Retry-After") == "" || service.calls.Load() != 1 {
		t.Fatal("W11 bypassed shared SQL limiter", status)
	}
	if _, e = db.Exec(`UPDATE functions_workers SET request_rate_timestamps='{}',state='revoked',revoked_at=clock_timestamp() WHERE id=$1`, worker); e != nil {
		t.Fatal(e)
	}
	if status, _ := request(); status != 401 || service.calls.Load() != 1 {
		t.Fatal("W11 cached revoked worker authority", status)
	}
}
