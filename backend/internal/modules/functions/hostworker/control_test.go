package hostworker

import (
	"io"
	"superso.io/core/internal/modules/functions/artifact"
	"superso.io/core/internal/modules/functions/artifactclosure"
	g "superso.io/core/internal/modules/functions/guestbridge"
	"superso.io/core/internal/modules/functions/workerapi"
	w "superso.io/core/internal/modules/functions/workerengine"

	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"

	"math/big"
	"net"
	"net/http"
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

	project "superso.io/core/internal/modules/project/migrations"
)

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
func TestHostWorkerAgainstPrivateControl(t *testing.T) {
	db, _ := testutil.New(t)
	all := append(append(append([]core.Migration{}, admin.All...), project.All...), migrations.All...)
	if e := core.NewRunner(db).Run(context.Background(), all); e != nil {
		t.Fatal(e)
	}
	ca, serverCert, clientCert := certificates(t)
	sum := sha256.Sum256(clientCert.Certificate[0])
	fingerprint := hex.EncodeToString(sum[:])
	workerID := uuid.New()
	if _, e := db.Exec(`INSERT INTO functions_workers(id,pool,certificate_fingerprint,capabilities) VALUES($1,'build',$2,'[]')`, workerID, fingerprint); e != nil {
		t.Fatal(e)
	}
	h := &heartbeatFixture{id: workerID, job: uuid.New(), lease: uuid.New()}
	server, e := workerapi.New(workerapi.Options{TLS: &tls.Config{Certificates: []tls.Certificate{serverCert}, ClientCAs: ca, ClientAuth: tls.RequireAndVerifyClientCert, MinVersion: tls.VersionTLS13}, Registry: workerapi.SQLRegistry{DB: db.DB}, Backend: h, Artifacts: h, Limiter: workerapi.SQLRequestLimiter{DB: db.DB}})
	if e != nil {
		t.Fatal(e)
	}
	l, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	done := make(chan error, 1)
	go func() { done <- server.Serve(l) }()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	defer func() {
		if err := server.Shutdown(ctx); err != nil {
			t.Error(err)
		}
		select {
		case <-done:
		case <-ctx.Done():
			t.Error("control did not drain")
		}
	}()
	tr := &http.Transport{TLSClientConfig: &tls.Config{Certificates: []tls.Certificate{clientCert}, RootCAs: ca, MinVersion: tls.VersionTLS13}}
	defer tr.CloseIdleConnections()
	a := &attempt{client: &client{base: "https://" + l.Addr().String() + "/internal/v1/functions/", http: &http.Client{Transport: tr}}, job: h.job, epoch: 7, proof: w.Proof{LeaseID: h.lease, Generation: 2, LeaseToken: strings.Repeat("a", 32)}}
	if e := a.heartbeat(ctx); e != nil {
		t.Fatal("lease", e)
	}
	a.binding = g.Binding{JobID: h.job, Kind: "build", LeaseID: h.lease, Generation: 2, Deadline: time.Now().Add(time.Minute)}
	digest := artifact.Digest([]byte("archive"))
	if err := a.Upload(ctx, a.binding, g.QuarantineReport{Size: 7, SHA: digest, Manifest: digest, SBOM: digest}, strings.NewReader("archive")); err != nil || a.artifactID != h.job {
		t.Fatal("artifact registration", err)
	}
	h.stop.Store(true)
	if a.heartbeat(ctx) == nil {
		t.Fatal("cancellation ignored")
	}
	h.stop.Store(false)
	if _, e = db.Exec("UPDATE functions_workers SET revoked_at=clock_timestamp() WHERE id=$1", workerID); e != nil {
		t.Fatal(e)
	}
	if a.heartbeat(ctx) == nil || h.calls.Load() != 4 {
		t.Fatal("revoked worker reached backend", h.calls.Load())
	}
}

type heartbeatFixture struct {
	id, job, lease uuid.UUID
	stop           atomic.Bool
	calls          atomic.Int32
}

func (h *heartbeatFixture) Heartbeat(_ context.Context, peer workerapi.Worker, job uuid.UUID, v workerapi.Heartbeat) (orchestration.LeaseStatus, error) {
	h.calls.Add(1)
	if peer.ID != h.id || job != h.job || v.LeaseID != h.lease || v.Generation != 2 || v.Phase != "running" {
		return orchestration.LeaseStatus{}, denied
	}
	return orchestration.LeaseStatus{ExpiresAt: time.Now().Add(10 * time.Second), PolicyEpoch: 7, CancelRequested: h.stop.Load()}, nil
}

func (h *heartbeatFixture) Upload(_ context.Context, p w.Peer, id uuid.UUID, v w.Proof, r io.Reader) (artifactclosure.Ack, error) {
	data, e := io.ReadAll(r)
	return artifactclosure.Ack{Accepted: string(data) == "archive" && id == h.job && p.ID == h.id && v.LeaseID == h.lease}, e
}
func (h *heartbeatFixture) Register(_ context.Context, p w.Peer, id uuid.UUID, v artifactclosure.Register) (artifactclosure.Artifact, error) {
	if p.ID != h.id || id != h.job || v.LeaseID != h.lease {
		return artifactclosure.Artifact{}, denied
	}
	return artifactclosure.Artifact{ID: id, SHA256: v.SHA256, SizeBytes: v.SizeBytes, State: "quarantined"}, nil
}
