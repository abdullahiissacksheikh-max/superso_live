package guestbridge

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"errors"
	"io"
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	runtime "superso.io/core/internal/modules/functions/runtime"
)

type fixture struct {
	a       Assignment
	s       SignedAssignment
	key     ed25519.PrivateKey
	pub     ed25519.PublicKey
	profile BootProfile
}

func setup(t *testing.T) fixture {
	t.Helper()
	pub, key, e := ed25519.GenerateKey(rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	ex, at, dep := uuid.New(), uuid.New(), uuid.New()
	b := Binding{JobID: uuid.New(), SourceID: uuid.New(), BuildID: uuid.New(), LeaseID: uuid.New(), Generation: 1, Nonce: strings.Repeat("1", 64), Kind: "execution", ProjectID: uuid.New(), Environment: "development", FunctionID: uuid.New(), DeploymentID: &dep, ExecutionID: &ex, ExecutionAttemptID: &at, RuntimeKey: "js-fixture", ImageSHA256: strings.Repeat("a", 64), AdapterSHA256: strings.Repeat("b", 64), ApplicationSHA256: strings.Repeat("c", 64), Deadline: time.Now().UTC().Add(3 * time.Second)}
	r := AdapterRequest{Protocol: runtime.Protocol, ExecutionID: ex, ExecutionAttemptID: at, LeaseID: b.LeaseID, Attempt: 1, Deadline: b.Deadline, Input: json.RawMessage(`{"fixture":true}`), Context: RequestContext{ProjectID: b.ProjectID, Environment: b.Environment, FunctionID: b.FunctionID, DeploymentID: dep}}
	raw, _ := json.Marshal(r)
	b.RequestSHA256 = sha(raw)
	a := Assignment{b, raw}
	f := fixture{a: a, key: key, pub: pub, profile: BootProfile{Kind: "execution", RuntimeKey: b.RuntimeKey, AdapterSHA256: b.AdapterSHA256, AssignmentKeys: map[string][]byte{"fixture": pub}, ExpiresAt: time.Now().Add(time.Hour)}}
	f.sign()
	return f
}
func (f *fixture) sign() {
	raw, _ := json.Marshal(f.a)
	f.s = SignedAssignment{KeyID: "fixture", Payload: raw, Signature: ed25519.Sign(f.key, append([]byte(assignmentDomain), raw...))}
}
func pair(t *testing.T) (ControlConn, ControlConn) {
	t.Helper()
	l, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	defer l.Close()
	a, e := net.Dial("tcp", l.Addr().String())
	if e != nil {
		t.Fatal(e)
	}
	b, e := l.Accept()
	if e != nil {
		a.Close()
		t.Fatal(e)
	}
	t.Cleanup(func() { a.Close(); b.Close() })
	return a.(*net.TCPConn), b.(*net.TCPConn)
}

type guard struct {
	mu        sync.Mutex
	n, denyAt int
}

func (g *guard) CheckCurrent(context.Context, Binding) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.n++
	if g.denyAt > 0 && g.n >= g.denyAt {
		return ErrUnavailable
	}
	return nil
}

type connector struct{ c ControlConn }

func (c connector) Connect(context.Context, Binding) (ControlConn, error) { return c.c, nil }

type logs struct {
	mu sync.Mutex
	n  int
}

func (l *logs) Append(context.Context, Binding, string, []byte) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.n++
	return nil
}

type stopper struct {
	mu   sync.Mutex
	n    int
	fail bool
}

func (s *stopper) Stop(ctx context.Context, b Binding) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.n++
	if _, ok := ctx.Deadline(); !ok || ctx.Err() != nil || s.fail {
		return ErrStopped
	}
	return nil
}

type fakeRunner func(context.Context, Assignment, io.Writer, io.Writer) ([]byte, error)

func (f fakeRunner) run(ctx context.Context, a Assignment, o, e io.Writer) ([]byte, error) {
	return f(ctx, a, o, e)
}
func hostFixture(f fixture, c ControlConn) (*Host, *stopper) {
	s := &stopper{}
	return &Host{Binding: f.a.Binding, Keys: map[string]ed25519.PublicKey{"fixture": f.pub}, Guard: &guard{}, Connector: connector{c}, Logs: &logs{}, Stopper: s}, s
}
func TestTrustedFakeTransportRoundTripDoesNotExecuteAdapter(t *testing.T) {
	f := setup(t)
	hConn, gConn := pair(t)
	h, s := hostFixture(f, hConn)
	done := make(chan error, 1)
	go func() {
		defer gConn.Close()
		done <- serve(context.Background(), gConn, f.profile, fakeRunner(func(_ context.Context, _ Assignment, o, e io.Writer) ([]byte, error) {
			if _, err := o.Write([]byte("synthetic stdout")); err != nil {
				return nil, err
			}
			if _, err := e.Write([]byte("synthetic stderr")); err != nil {
				return nil, err
			}
			return []byte(`{"protocol":"superso.functions/1","output":null}`), nil
		}))
	}()
	result, err := h.Run(context.Background(), f.s)
	if err != nil || !bytes.Contains(result, []byte(`"output":null`)) {
		t.Fatalf("roundtrip %s %v", result, err)
	}
	if err = <-done; err != nil {
		t.Fatal(err)
	}
	if s.n != 1 || h.Logs.(*logs).n != 2 {
		t.Fatal("missing teardown/log proof")
	}
}
func TestHostRejectsUntrustedFramesAndStopsSandbox(t *testing.T) {
	for _, mode := range []string{"wrong-lease", "wrong-nonce", "wrong-sequence", "trailing", "unknown", "both-output-error", "oversized-value", "log-burst"} {
		t.Run(mode, func(t *testing.T) {
			f := setup(t)
			hc, gc := pair(t)
			h, s := hostFixture(f, hc)
			go func() {
				defer gc.Close()
				_, _ = runtime.ReadFrame(gc)
				frame := Frame{Type: "result", LeaseID: f.a.Binding.LeaseID, Nonce: f.a.Binding.Nonce, Sequence: 1, Result: json.RawMessage(`{"protocol":"superso.functions/1","output":null}`)}
				switch mode {
				case "wrong-lease":
					frame.LeaseID = uuid.New()
				case "wrong-nonce":
					frame.Nonce = strings.Repeat("2", 64)
				case "wrong-sequence":
					frame.Sequence = 2
				case "unknown":
					frame.Type = "complete-worker-job"
				case "both-output-error":
					frame.Result = json.RawMessage(`{"protocol":"superso.functions/1","output":null,"error":{"code":"USER_ERROR","message":"no"}}`)
				case "oversized-value":
					frame.Result = json.RawMessage(`{"protocol":"superso.functions/1","output":"` + strings.Repeat("x", runtime.MaxValueBytes) + `"}`)
				case "log-burst":
					frame.Type = "log"
					frame.Result = nil
					frame.Stream = "stdout"
					frame.Data = make([]byte, 17<<10)
				}
				_ = writeJSON(gc, frame)
				if mode == "trailing" {
					_, _ = gc.Write([]byte{1})
				}
				_ = gc.CloseWrite()
			}()
			r, e := h.Run(context.Background(), f.s)
			if e == nil || r != nil || s.n != 1 {
				t.Fatalf("accepted forged guest frame %v", e)
			}
		})
	}
}
func TestCancellationAndRevocationNeverReturnResult(t *testing.T) {
	for _, mode := range []string{"cancel", "revoked", "stop-failed"} {
		t.Run(mode, func(t *testing.T) {
			f := setup(t)
			hc, gc := pair(t)
			h, s := hostFixture(f, hc)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if mode == "revoked" {
				h.Guard = &guard{denyAt: 2}
			}
			if mode == "stop-failed" {
				s.fail = true
			}
			go func() {
				defer gc.Close()
				_, _ = runtime.ReadFrame(gc)
				if mode == "cancel" {
					cancel()
					var x [1]byte
					_, _ = gc.Read(x[:])
					return
				}
				_ = writeJSON(gc, Frame{Type: "result", LeaseID: f.a.Binding.LeaseID, Nonce: f.a.Binding.Nonce, Sequence: 1, Result: json.RawMessage(`{"protocol":"superso.functions/1","output":true}`)})
				_ = gc.CloseWrite()
			}()
			r, e := h.Run(ctx, f.s)
			if e == nil || r != nil || s.n != 1 {
				t.Fatalf("unsafe success %v", e)
			}
			if mode == "stop-failed" && !errors.Is(e, ErrStopped) {
				t.Fatal(e)
			}
		})
	}
}
func TestAssignmentAndResultStrictSchema(t *testing.T) {
	for _, mode := range []string{"signature", "expired", "readiness-no-fake-execution", "cross-context", "case-alias", "credential", "duplicate"} {
		t.Run(mode, func(t *testing.T) {
			f := setup(t)
			switch mode {
			case "signature":
				f.s.Signature = nil
			case "expired":
				f.a.Binding.Deadline = time.Now().Add(-time.Second)
				f.sign()
			case "readiness-no-fake-execution":
				f.a.Binding.Kind = "readiness"
				f.a.Binding.ExecutionID = nil
				f.a.Binding.ExecutionAttemptID = nil
				f.sign()
			case "cross-context":
				var r AdapterRequest
				_ = json.Unmarshal(f.a.Request, &r)
				r.Context.ProjectID = uuid.New()
				f.a.Request, _ = json.Marshal(r)
				f.sign()
			case "case-alias":
				f.s.Payload = bytes.Replace(f.s.Payload, []byte(`"generation":1`), []byte(`"Generation":1`), 1)
				f.s.Signature = ed25519.Sign(f.key, append([]byte(assignmentDomain), f.s.Payload...))
			case "credential":
				f.a.Request = bytes.Replace(f.a.Request, []byte(`"context":{`), []byte(`"context":{"token":"forbidden",`), 1)
				f.sign()
			case "duplicate":
				f.s.Payload = bytes.Replace(f.s.Payload, []byte(`"generation":1`), []byte(`"generation":1,"generation":1`), 1)
				f.s.Signature = ed25519.Sign(f.key, append([]byte(assignmentDomain), f.s.Payload...))
			}
			if _, e := verifyAssignment(f.s, map[string]ed25519.PublicKey{"fixture": f.pub}, time.Now()); e == nil {
				t.Fatal("accepted bad assignment")
			}
		})
	}
	for _, raw := range []string{`{"protocol":"superso.functions/1","output":NaN}`, `{"protocol":"superso.functions/1","Output":null}`, `{"protocol":"superso.functions/1","error":{"code":"PLATFORM_ADMIN","message":"no"}}`} {
		if validateResult([]byte(raw)) == nil {
			t.Fatal("bad result accepted")
		}
	}
}
func TestBootSignatureAndMandatoryHostDependencies(t *testing.T) {
	f := setup(t)
	p := f.profile
	p.Schema = "superso.functions.guest-boot-profile/1"
	p.KeyID = "boot"
	p.NotBefore = time.Now().Add(-time.Hour)
	raw, _ := json.Marshal(p)
	s := SignedBootProfile{raw, ed25519.Sign(f.key, append([]byte(bootDomain), raw...))}
	if _, e := VerifyBootProfile(s, f.pub, time.Now()); e != nil {
		t.Fatal(e)
	}
	if _, e := VerifyBootProfile(s, f.pub, time.Now().Add(2*time.Hour)); e == nil {
		t.Fatal("expired boot trusted")
	}
	s.Signature = nil
	if _, e := VerifyBootProfile(s, f.pub, time.Now()); e == nil {
		t.Fatal("unsigned boot trusted")
	}
	if _, e := (&Host{}).Run(context.Background(), f.s); !errors.Is(e, ErrUnavailable) {
		t.Fatal(e)
	}
}

func TestFirecrackerAllocatedHostPortAcknowledgment(t *testing.T) {
	for _, line := range []string{"OK 1073741824\n", "OK 5000\n"} {
		r := strings.NewReader(line + "guest-frame")
		if readConnectAck(r) != nil {
			t.Fatal("valid allocated host port rejected")
		}
		tail, _ := io.ReadAll(r)
		if string(tail) != "guest-frame" {
			t.Fatal("ack consumed guest frame")
		}
	}
	for _, line := range []string{"OK 0\n", "OK 4294967295\n", "OK 05000\n", "OK 99999999999\n", "NO 5000\n", "OK 2\r\n"} {
		if readConnectAck(strings.NewReader(line)) == nil {
			t.Fatal("bad ack accepted", line)
		}
	}
}

func TestBadSignedAssignmentStillStopsTrustedLaunchedSandbox(t *testing.T) {
	f := setup(t)
	h, s := hostFixture(f, nil)
	f.s.Signature = nil
	if r, e := h.Run(context.Background(), f.s); e == nil || r != nil || s.n != 1 {
		t.Fatal("invalid signature left launched sandbox without teardown")
	}
	f = setup(t)
	h, s = hostFixture(f, nil)
	h.Binding.LeaseID = uuid.New()
	if _, e := h.Run(context.Background(), f.s); e == nil || s.n != 1 {
		t.Fatal("signed other assignment was accepted")
	}
}
