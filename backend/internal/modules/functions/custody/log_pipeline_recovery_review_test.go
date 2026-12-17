package custody

import (
	"context"
	"github.com/google/uuid"
	"testing"
)

func TestRecoveryCipherPipelineDeniedAuthorityPreservesLedger(t *testing.T) {
	for _, mode := range []string{"foreign-peer", "wrong-token", "epoch-revoked"} {
		t.Run(mode, func(t *testing.T) {
			f := setupPipeline(t)
			a := pipelineChunk(f, "reviewer authenticated cipher bytes", 0)
			if _, e := f.writer.Append(context.Background(), f.peer, f.lease.JobID, a); e != nil {
				t.Fatal(e)
			}
			switch mode {
			case "foreign-peer":
				f.peer.ID = uuid.New()
			case "wrong-token":
				a.LeaseToken = "wrong-token-that-is-long-enough-32"
			case "epoch-revoked":
				if _, e := f.f.s.DB.Exec(`UPDATE functions_functions SET policy_epoch=policy_epoch+1 WHERE id=$1`, f.f.scope.FunctionID); e != nil {
					t.Fatal(e)
				}
			}
			if _, e := f.writer.Append(context.Background(), f.peer, f.lease.JobID, a); e == nil {
				t.Fatal("revoked replay accepted")
			}
			f.checkLedger(t, int64(len(a.Content)), 1)
		})
	}
}
