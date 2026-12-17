package custody_test

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"math/big"
	"net"
	"net/http"
	"superso.io/core/internal/modules/functions/artifact"
	"superso.io/core/internal/modules/functions/broker"
	"superso.io/core/internal/modules/functions/custody"
	g "superso.io/core/internal/modules/functions/guestbridge"
	"superso.io/core/internal/modules/functions/hostworker"
	"superso.io/core/internal/modules/functions/launch"
	"superso.io/core/internal/modules/functions/workerapi"
	w "superso.io/core/internal/modules/functions/workerengine"
	"testing"
	"time"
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
func TestWorkerTLSProjectAIChat(t *testing.T) {
	roots, server, worker := certificates(t)
	custody.CheckProjectGateway(t, artifact.Digest(worker.Certificate[0]), func(engine *w.Store, runtime *broker.Runtime, l w.Lease, epoch int64) func(broker.Call) (broker.Result, error) {
		pub, sign, _ := ed25519.GenerateKey(nil)
		s, e := workerapi.New(workerapi.Options{Launch: &launch.Issuer{Engine: engine, KeyID: "current", Key: sign}, TLS: &tls.Config{Certificates: []tls.Certificate{server}, ClientCAs: roots, ClientAuth: tls.RequireAndVerifyClientCert, MinVersion: tls.VersionTLS13}, Engine: engine, Registry: workerapi.SQLRegistry{DB: engine.DB}, Limiter: workerapi.SQLRequestLimiter{DB: engine.DB}, Broker: runtime})
		if e != nil {
			t.Fatal(e)
		}
		listener, e := net.Listen("tcp", "127.0.0.1:0")
		if e != nil {
			t.Fatal(e)
		}
		done := make(chan error, 1)
		go func() { done <- s.Serve(listener) }()
		t.Cleanup(func() {
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			if e := s.Shutdown(ctx); e != nil {
				t.Error(e)
			}
			select {
			case <-done:
			case <-ctx.Done():
				t.Error("private control did not drain")
			}
		})
		b := g.Binding{Kind: "execution", ExecutionID: &l.ResourceID, ExecutionAttemptID: l.ExecutionAttemptID, Generation: l.Generation, LeaseID: l.LeaseID, JobID: l.JobID, Deadline: l.DeadlineAt}
		a, close, e := hostworker.ConnectExecution(listener.Addr().String(), &tls.Config{MinVersion: tls.VersionTLS13, Certificates: []tls.Certificate{worker}, RootCAs: roots}, b, w.Proof{Generation: l.Generation, LeaseID: l.LeaseID, LeaseToken: l.LeaseToken}, epoch)
		if e != nil {
			t.Fatal(e)
		}
		t.Cleanup(close)
		tr := &http.Transport{TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS13, Certificates: []tls.Certificate{worker}, RootCAs: roots}}
		defer tr.CloseIdleConnections()
		private := &http.Client{Transport: tr, Timeout: 3 * time.Second}
		for attempt, want := range []int{200, 200, 409} {
			req := launch.Challenge{Proof: w.Proof{Generation: l.Generation, LeaseID: l.LeaseID, LeaseToken: l.LeaseToken}, Random: make([]byte, 32), Seal: make([]byte, 64), Final: attempt > 0}
			rand.Read(req.Random)
			if attempt == 2 {
				req.Seal[0] = 1
			}
			data, _ := json.Marshal(req)
			resp, e := private.Post("https://"+listener.Addr().String()+"/internal/v1/functions/jobs/"+l.JobID.String()+"/confirm", "application/json", bytes.NewReader(data))
			if e != nil {
				t.Fatal(e)
			}
			var envelope struct{ Data launch.Confirmation }
			err := json.NewDecoder(resp.Body).Decode(&envelope)
			resp.Body.Close()
			if err != nil || resp.StatusCode != want {
				t.Fatal("confirmation", attempt, resp.StatusCode, err)
			}
			if want == 200 && !envelope.Data.Valid(map[string]ed25519.PublicKey{"current": pub}, l.JobID, l.LeaseID, l.Generation, epoch, artifact.Digest(worker.Certificate[0]), req.Digest()) {
				t.Fatal("invalid lease confirmation")
			}
		}

		return func(c broker.Call) (broker.Result, error) {
			if *b.ExecutionID != c.ExecutionID || *b.ExecutionAttemptID != c.AttemptID {
				t.Fatal("scope mismatch")
			}
			changed := b
			different := *b.ExecutionID
			different[0] ^= 1
			changed.ExecutionID = &different
			if out, e := a.Invoke(context.Background(), changed, g.Operation{ID: c.OperationID, Action: c.Action, Input: c.Input, Resource: c.Resource}); e == nil || len(out) > 0 {
				t.Fatal("alternate execution accepted")
			}
			out, err := a.Invoke(context.Background(), b, g.Operation{ID: c.OperationID, Action: c.Action, Input: c.Input, Resource: c.Resource})
			return broker.Result{OperationID: c.OperationID, Output: out}, err
		}
	})
}
