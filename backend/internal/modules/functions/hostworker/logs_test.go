package hostworker

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"superso.io/core/internal/modules/functions/artifact"
	"superso.io/core/internal/modules/functions/workerlogs"
	"testing"
)

func TestOrderedCapture(t *testing.T) {
	for _, test := range []string{"split", "abort", "denied", "missing", "utf8"} {
		t.Run(test, func(t *testing.T) {
			var out strings.Builder
			var seq int64
			a := newAttempt(t, func(w http.ResponseWriter, r *http.Request) {
				if strings.HasSuffix(r.URL.Path, "/heartbeat") {
					t.Error("unexpected heartbeat")
					return
				}
				var req workerlogs.Append
				if !strings.HasSuffix(r.URL.Path, "/logs") || json.NewDecoder(r.Body).Decode(&req) != nil || req.Sequence != seq || req.SHA256 != artifact.Digest([]byte(req.Content)) || req.LeaseToken == "" {
					t.Error("append proof")
				}
				out.WriteString(req.Content)
				seq++
				send(w, workerlogs.Ack{Accepted: test != "denied"})
			})
			ctx := context.Background()
			b := a.binding
			if test == "missing" {
				if a.Append(ctx, b, "stdout", []byte("fixture")) == nil {
					t.Fatal("unconfigured capture")
				}
				return
			}
			if a.enableCapture([][]byte{[]byte("fixture"), []byte("setting")}) != nil {
				t.Fatal("enable")
			}
			if test == "abort" {
				a.Abort()
				if a.Append(ctx, b, "stderr", []byte("public")) == nil {
					t.Fatal("closed")
				}
				return
			}
			if test == "utf8" {
				if a.Append(ctx, b, "stdout", []byte{0xf0}) == nil && a.FinishGuestInput(ctx, b) == nil {
					t.Fatal("invalid encoding")
				}
				return
			}
			err := a.Append(ctx, b, "stdout", []byte("hello fix"))
			if err == nil {
				err = a.Append(ctx, b, "stderr", []byte("ture setting world!"))
			}
			if err == nil {
				err = a.FinishGuestInput(ctx, b)
			}
			if test == "denied" {
				if err == nil {
					t.Fatal("missing acknowledgement")
				}
				return
			}
			if err != nil || out.String() != "hello   world!" || a.sequence != seq || seq < 1 {
				t.Fatal("capture mismatch")
			}
			if a.FinishGuestInput(ctx, b) == nil {
				t.Fatal("second EOF")
			}
		})
	}
}
