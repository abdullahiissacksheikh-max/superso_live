package guestbridge

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
	"testing"
	"time"

	fnruntime "superso.io/core/internal/modules/functions/runtime"
)

// Byte-pipe/memory fixtures only. No native guest filesystem, fixed runner,
// adapter, builder, handler or VMM is invoked by reviewer tests.
type reviewDeadlineSourceStage struct{ *quarantine }

func (s reviewDeadlineSourceStage) Seal(ctx context.Context) error { <-ctx.Done(); return nil }

type reviewSourceStager struct{ stage sourceStage }

func (s reviewSourceStager) Begin(context.Context, fnruntime.BuildRequest) (sourceStage, error) {
	return s.stage, nil
}
func TestReviewBuildSourceCannotSucceedAfterSealPassesDeadline(t *testing.T) {
	f, data := buildFixture(t)
	f.a.Binding.Deadline = time.Now().UTC().Add(400 * time.Millisecond)
	var request fnruntime.BuildRequest
	if err := json.Unmarshal(f.a.Request, &request); err != nil {
		t.Fatal(err)
	}
	request.DeadlineAt = f.a.Binding.Deadline
	f.a.Request, _ = json.Marshal(request)
	f.a.Binding.RequestSHA256 = sha(f.a.Request)
	f.sign()
	host, guest := pair(t)
	q := &quarantine{}
	go func() {
		defer guest.Close()
		_ = writeJSON(guest, f.s)
		_, _ = guest.Write(data)
		_ = guest.CloseWrite()
	}()
	err := receiveBuildSource(context.Background(), host, f.a, map[string]ed25519.PublicKey{"fixture": f.pub}, reviewSourceStager{reviewDeadlineSourceStage{q}})
	if err == nil {
		t.Fatal("source stage reported success after absolute assignment deadline")
	}
	if !q.aborted {
		t.Fatal("late source stage skipped bounded abort")
	}
}
