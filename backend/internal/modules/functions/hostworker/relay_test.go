package hostworker

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"superso.io/core/internal/modules/functions/artifact"
	g "superso.io/core/internal/modules/functions/guestbridge"
	fn "superso.io/core/internal/modules/functions/runtime"
)

// Native socketpairs carry synthetic frames. This tests launcher-side EOF
// independently of worker reports, without launching any guest process.
func TestObservedControlRelay(t *testing.T) {
	for _, mode := range []string{"ready", "ready-error", "ready-log", "ready-trailing", "empty", "nonempty", "configured", "redacted", "wrong-witness", "secret-bearing", "wrong-assignment", "wrong-sequence", "nonce", "trailing", "missing-result", "invalid-output", "invalid-utf8", "disconnect"} {
		t.Run(mode, func(t *testing.T) {
			ctx := context.Background()
			origin, guest := localPair(t)
			settings := g.Settings{Variables: map[string]string{}, Versions: map[string]uuid.UUID{}}
			var witness map[string]string
			if mode == "redacted" || mode == "wrong-witness" || mode == "secret-bearing" {
				witness = map[string]string{"LABEL": "fixture"}
				settings.Variables["LABEL"] = "fixture"
				if mode == "wrong-witness" {
					witness["LABEL"] = "wrong"
				}
				if mode == "secret-bearing" {
					settings.Versions["VERSION"] = uuid.New()
				}
			}
			if mode == "configured" {
				settings.Variables["LABEL"] = "fixture"
			}
			pin, _ := settings.Digest()
			b := g.Binding{LeaseID: uuid.New(), Kind: "execution", SettingsSHA256: pin, Nonce: strings.Repeat("a", 64), Deadline: time.Now().Add(2 * time.Second)}
			readiness := strings.HasPrefix(mode, "ready")
			if readiness {
				b.Kind = "readiness"
			}
			signed := g.SignedAssignment{Payload: json.RawMessage("{}"), Signature: []byte("fixture")}
			relay, worker, e := observeControl(ctx, origin, signed, b, witness)
			if e != nil {
				t.Fatal(e)
			}
			defer worker.Close()
			defer relay.finish()
			if mode == "disconnect" {
				if relay.finish() != nil {
					t.Fatal("interruption")
				}
				return
			}
			if mode == "wrong-assignment" {
				signed.KeyID = "replaced"
			}
			expected, _ := json.Marshal(signed)
			if fn.WriteFrame(worker, expected) != nil || worker.CloseWrite() != nil {
				t.Fatal("worker write")
			}
			input, e := fn.ReadFrame(guest)
			if mode == "wrong-assignment" {
				if e == nil || relay.finish() != nil {
					t.Fatal("assignment substitution")
				}
				return
			}
			if e != nil || !bytes.Equal(expected, input) {
				t.Fatal("forwarded input")
			}
			frame := g.Frame{LeaseID: b.LeaseID, Nonce: b.Nonce, Sequence: 1, Type: "log", Data: []byte("hello"), Stream: "stdout"}
			if mode == "redacted" {
				frame.Data = []byte("hello fix")
			}
			if mode == "wrong-sequence" {
				frame.Sequence++
			}
			if mode == "nonce" {
				frame.Nonce = "wrong"
			}
			if mode == "invalid-utf8" {
				frame.Data = []byte{0xff}
			}
			var want bytes.Buffer
			send := func() {
				data, _ := json.Marshal(frame)
				if err := fn.WriteFrame(&want, data); err != nil {
					t.Fatal(err)
				}
			}
			if mode != "empty" && (!readiness || mode == "ready-log") {
				send()
				frame.Sequence++
			}
			if mode == "redacted" {
				frame.Data = []byte("ture!")
				frame.Stream = "stderr"
				send()
				frame.Sequence++
			}
			if mode != "missing-result" {
				frame.Data = nil
				frame.Stream = ""
				frame.Type = "result"
				frame.Result = json.RawMessage(`{"protocol":"superso.functions/1","output":true}`)
				if readiness {
					frame.Result = fn.ReadinessResult()
				}
				if mode == "ready-error" {
					frame.Result = json.RawMessage(`{"protocol":"superso.functions/1","error":{"code":"PROTOCOL_ERROR","message":"Import probe failed."}}`)
				}
				if mode == "invalid-output" {
					frame.Result = json.RawMessage("{}")
				}
				send()
			}
			if mode == "trailing" || mode == "ready-trailing" {
				want.WriteByte(1)
			}
			if _, e := guest.Write(want.Bytes()); e != nil || guest.CloseWrite() != nil {
				t.Fatal("guest write")
			}
			got, e := io.ReadAll(worker)
			if e != nil {
				t.Fatal(e)
			}
			proof := relay.finish()
			if relay.ready != (mode == "ready") {
				t.Fatal("readiness acknowledgement")
			}
			if relay.needsRedaction != (mode == "configured" || mode == "wrong-witness" || mode == "secret-bearing") {
				t.Fatal("incorrect redaction routing")
			}
			if mode == "ready" || mode == "ready-error" || mode == "empty" || mode == "nonempty" || mode == "configured" {
				if !bytes.Equal(got, want.Bytes()) {
					t.Fatal("forwarded frames")
				}
			}
			switch mode {
			case "redacted":
				if !bytes.Equal(got, want.Bytes()) || proof == nil || len(*proof) != 1 || (*proof)[0].Bytes != 7 || (*proof)[0].SHA256 != artifact.Digest([]byte("hello !")) {
					t.Fatal("redacted chunk mismatch")
				}
			case "nonempty":
				if proof == nil || len(*proof) != 1 || (*proof)[0].Bytes != 5 || (*proof)[0].SHA256 != artifact.Digest([]byte("hello")) {
					t.Fatal("chunk mismatch")
				}
			case "empty":
				if proof == nil || *proof == nil || len(*proof) != 0 {
					t.Fatal("empty stream not witnessed")
				}
			default:
				if proof != nil {
					t.Fatal("invalid receipt")
				}
			}
		})
	}
}
