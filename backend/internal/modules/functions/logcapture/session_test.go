package logcapture

import (
	"bytes"
	"context"
	"database/sql"
	"strings"
	"testing"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/guestbridge"
	"superso.io/core/internal/modules/functions/logpolicy"
	"superso.io/core/internal/modules/functions/workerengine"
	"superso.io/core/internal/modules/functions/workerlogs"
)

// Real native SQL/claim/policy, SIMULATED qualification/retained key provider and
// append acknowledgements. This does not prove durable custody or native EOF.
type retainedKeys struct{}

func (retainedKeys) Retained(context.Context, string) ([]byte, error) {
	return bytes.Repeat([]byte{17}, 32), nil
}

type captureQualification struct{}

func (captureQualification) Validate(context.Context, *sql.Tx, workerlogs.Scope) (string, error) {
	return strings.Repeat("f", 64), nil
}

type captureAppender struct {
	chunks []string
	reject bool
}

func (a *captureAppender) Append(_ context.Context, _ workerengine.Peer, _ uuid.UUID, r workerlogs.Append) (workerlogs.Ack, error) {
	a.chunks = append(a.chunks, r.Content)
	return workerlogs.Ack{Accepted: !a.reject}, nil
}
func captureFixture(t *testing.T) (fixture, Config, *captureAppender) {
	t.Helper()
	f := setup(t)
	l, e := f.store.Claim(context.Background(), f.peer, request())
	if e != nil || l == nil {
		t.Fatal(e)
	}
	var scope workerlogs.Scope
	e = f.store.WithLogAuthority(context.Background(), f.peer, l.JobID, proof(l), func(_ context.Context, _ *sql.Tx, j workerengine.Job, l workerengine.Lease) error {
		scope = logpolicy.DetachedScope(workerlogs.Scope{Job: j, Lease: l})
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	j := scope.Job
	b := guestbridge.Binding{JobID: j.ID, LeaseID: l.LeaseID, Generation: l.Generation, ProjectID: j.ProjectID, Environment: j.Environment, FunctionID: j.FunctionID, Kind: j.Kind, RuntimeKey: j.RuntimeKey, Deadline: j.DeadlineAt, BuildID: *j.BuildID, SourceID: *j.SourceID, Nonce: strings.Repeat("n", 32)}
	appender := &captureAppender{}
	return f, Config{Binding: b, Scope: scope, Peer: f.peer, Policies: &logpolicy.Store{DB: f.db.DB, Keys: retainedKeys{}, Authority: captureQualification{}}, Appender: appender}, appender
}
func TestNativeCurrentPolicyCaptureAccountsOnlyAcknowledgedBytes(t *testing.T) {
	_, c, appender := captureFixture(t)
	s, e := New(context.Background(), c)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.Append(context.Background(), c.Binding, "stdout", []byte("safe🙂 data\n")); e != nil {
		t.Fatal(e)
	}
	summary, e := s.FinishInput(context.Background())
	if e != nil {
		t.Fatal(e)
	}
	if strings.Join(appender.chunks, "") != "safe🙂 data\n" || summary.InputBytes != int64(len("safe🙂 data\n")) || summary.AcknowledgedBytes != summary.InputBytes || summary.RemovedBytes != 0 {
		t.Fatal("capture summary/bytes")
	}
	if e = s.Append(context.Background(), c.Binding, "stderr", []byte("later")); e == nil {
		t.Fatal("ended capture accepted more input")
	}
}
func TestCaptureRevocationBindingAndAckFailuresStayIncomplete(t *testing.T) {
	for _, mode := range []string{"epoch", "binding", "ack", "missing-authority"} {
		t.Run(mode, func(t *testing.T) {
			f, c, appender := captureFixture(t)
			if mode == "missing-authority" {
				c.Policies.(*logpolicy.Store).Authority = nil
				if s, e := New(context.Background(), c); e == nil {
					s.Abort()
					t.Fatal("missing qualified policy accepted")
				}
				return
			}
			s, e := New(context.Background(), c)
			if e != nil {
				t.Fatal(e)
			}
			b := c.Binding
			switch mode {
			case "epoch":
				if _, e = f.db.Exec(`UPDATE functions_functions SET policy_epoch=policy_epoch+1 WHERE id=$1`, f.function); e != nil {
					t.Fatal(e)
				}
			case "binding":
				b.Nonce = "other"
			case "ack":
				appender.reject = true
			}
			if e = s.Append(context.Background(), b, "stdout", []byte("safe data\n")); e == nil {
				t.Fatal("denied capture succeeded")
			}
			if _, e = s.FinishInput(context.Background()); e == nil {
				t.Fatal("failed capture fabricated successful end")
			}
			if len(s.stream.pending) != 0 || len(s.stream.output) != 0 || s.policy.Fingerprint() != "" {
				t.Fatal("failed capture retained sensitive state")
			}
		})
	}
}
