package logcapture

import (
	"context"
	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/workerengine"
	"superso.io/core/internal/modules/functions/workerlogs"
	"testing"
)

type recoveryRevokingAppender struct{ revoke func() }

func (a recoveryRevokingAppender) Append(context.Context, workerengine.Peer, uuid.UUID, workerlogs.Append) (workerlogs.Ack, error) {
	a.revoke()
	return workerlogs.Ack{Accepted: true}, nil
}

// A durable acknowledgement racing current-policy revocation cannot be promoted
// into a successful final drain or permit further capture.
func TestRecoveryPostAckRevocationCannotFinalizeCapture(t *testing.T) {
	f, c, _ := captureFixture(t)
	c.Appender = recoveryRevokingAppender{revoke: func() {
		if _, e := f.db.Exec(`UPDATE functions_functions SET policy_epoch=policy_epoch+1 WHERE id=$1`, f.function); e != nil {
			t.Fatal(e)
		}
	}}
	s, e := New(context.Background(), c)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.Append(context.Background(), c.Binding, "stdout", []byte("safe durable log data")); e == nil {
		t.Fatal("revoked capture continued")
	}
	summary, e := s.FinishInput(context.Background())
	if e == nil {
		t.Fatal("revoked capture finalized")
	}
	if summary.AcknowledgedBytes == 0 || summary.AcknowledgedChunks != 1 {
		t.Fatal("durably acknowledged bytes lost from failed summary")
	}
	if len(s.stream.pending) != 0 || len(s.stream.output) != 0 || s.policy.Fingerprint() != "" {
		t.Fatal("failed capture retained buffers")
	}
}
