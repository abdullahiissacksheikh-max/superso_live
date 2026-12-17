package guestbridge

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	runtime "superso.io/core/internal/modules/functions/runtime"
)

// The signing key and launch/authentication/stop fixtures are explicitly trusted
// simulations. No adapter, process, VM, provider or tenant function runs here.
func TestReviewSignedRequestCannotChangeTrustedLaunchInputSubjectOrAttempt(t *testing.T) {
	for _, change := range []string{"input", "subject", "attempt"} {
		t.Run(change, func(t *testing.T) {
			f := setup(t)
			hConn, gConn := pair(t)
			h, stopped := hostFixture(f, hConn)
			// Capture trusted actual launch binding BEFORE issuing a different, otherwise
			// valid signature. A signature alone must not substitute original admission.
			var request AdapterRequest
			if e := json.Unmarshal(f.a.Request, &request); e != nil {
				t.Fatal(e)
			}
			switch change {
			case "input":
				request.Input = json.RawMessage(`{"other":"request"}`)
			case "subject":
				id := uuid.New()
				request.Context.SubjectID = &id
			case "attempt":
				request.Attempt = 3
			}
			f.a.Request, _ = json.Marshal(request)
			f.a.Binding.RequestSHA256 = sha(f.a.Request) // attacker also obtains a new valid signed digest
			f.sign()
			peer := make(chan struct{})
			go func() {
				defer close(peer)
				defer gConn.Close()
				gConn.SetDeadline(time.Now().Add(time.Second))
				if _, e := runtime.ReadFrame(gConn); e != nil {
					return
				}
				_ = writeJSON(gConn, Frame{Type: "result", LeaseID: f.a.Binding.LeaseID, Nonce: f.a.Binding.Nonce, Sequence: 1, Result: json.RawMessage(`{"protocol":"superso.functions/1","output":null}`)})
				gConn.CloseWrite()
			}()
			result, e := h.Run(context.Background(), f.s)
			hConn.Close()
			<-peer
			if e == nil || result != nil {
				t.Fatal("changed signed request accepted under original trusted launch binding")
			}
			if stopped.n != 1 {
				t.Fatal("trusted launched sandbox was not stopped")
			}
		})
	}
}
func TestReviewAdapterErrorsRequireTypedMessage(t *testing.T) {
	for _, raw := range []string{`{"protocol":"superso.functions/1","error":{"code":"USER_ERROR"}}`, `{"protocol":"superso.functions/1","error":{"code":"USER_ERROR","message":null}}`} {
		if validateResult([]byte(raw)) == nil {
			t.Fatal("missing/non-string required error message accepted", raw)
		}
	}
	if validateResult([]byte(`{"protocol":"superso.functions/1","error":{"code":"USER_ERROR","message":""}}`)) != nil {
		t.Fatal("valid explicit empty message rejected")
	}
}

func TestReviewAdapterErrorNullMessageRejected(t *testing.T) {
	if validateResult([]byte(`{"protocol":"superso.functions/1","error":{"code":"USER_ERROR","message":null}}`)) == nil {
		t.Fatal("null required error message accepted")
	}
}

func TestReviewAssignmentRequestBytesMatchDigest(t *testing.T) {
	f := setup(t)
	f.a.Request = []byte(strings.Replace(string(f.a.Request), `"attempt":1`, `"attempt":2`, 1))
	f.sign()
	if _, e := verifyAssignment(f.s, map[string]ed25519.PublicKey{"fixture": f.pub}, time.Now()); e == nil {
		t.Fatal("changed request accepted under old digest")
	}
}
